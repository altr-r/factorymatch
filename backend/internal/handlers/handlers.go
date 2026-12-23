package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"gorm.io/gorm"

	"factorymatch/internal/cloudinary"
	"factorymatch/internal/config"
	"factorymatch/internal/geocoding"
	"factorymatch/internal/middleware"
	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"factorymatch/internal/steadfast"
)

// Handler carries the shared dependencies for all endpoints.
type Handler struct {
	DB             *gorm.DB // nil when DATABASE_URL is not set
	JWTSecret      string
	storage        fileStorage
	AwardMailer    services.AwardMailer
	FrontendOrigin string
	// geocoder resolves workshop addresses (1.2). Interface so tests can
	// substitute a fake; nil disables geocoding (fail-soft).
	geocoder              workshopGeocoder
	assistant             *aiAssistant
	steadfast             *steadfast.Client
	SteadfastWebhookToken string
}

// RegisterRoutes mounts every route on mux.
func RegisterRoutes(mux *http.ServeMux, db *gorm.DB, cfg config.Config) {
	h := &Handler{DB: db, JWTSecret: cfg.JWTSecret, FrontendOrigin: cfg.FrontendOrigin}
	if cfg.ResendAPIKey != "" && cfg.ResendFromEmail != "" {
		h.AwardMailer = services.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail, cfg.ResendTestTo)
	}
	if storage, err := cloudinary.New(cloudinary.Config{
		CloudName: cfg.CloudinaryCloudName,
		APIKey:    cfg.CloudinaryAPIKey,
		APISecret: cfg.CloudinaryAPISecret,
	}); err == nil {
		h.storage = storage
	}
	if geocoder, err := geocoding.New(geocoding.Config{
		BaseURL:   cfg.GeocodingBaseURL,
		UserAgent: cfg.GeocodingUserAgent,
	}); err == nil {
		h.geocoder = geocoder
	}
	h.assistant = newAIAssistant(
		cfg.GeminiAPIKey,
		cfg.GeminiModel,
	)
	h.steadfast = steadfast.New(steadfast.Config{
		BaseURL:   cfg.SteadfastBaseURL,
		APIKey:    cfg.SteadfastAPIKey,
		SecretKey: cfg.SteadfastSecretKey,
	})
	h.SteadfastWebhookToken = strings.TrimSpace(cfg.SteadfastWebhookToken)
	h.registerRoutes(mux, cfg)
}

func (h *Handler) registerRoutes(mux *http.ServeMux, cfg config.Config) {
	// Middleware helpers.
	authed := func(roles ...models.Role) func(http.Handler) http.Handler {
		auth := middleware.Auth(h.DB, h.JWTSecret)
		return func(next http.Handler) http.Handler {
			return auth(middleware.RequireRole(roles...)(next))
		}
	}
	chain := func(handler http.HandlerFunc, mws ...func(http.Handler) http.Handler) http.Handler {
		var wrapped http.Handler = handler
		for i := len(mws) - 1; i >= 0; i-- {
			wrapped = mws[i](wrapped)
		}
		return wrapped
	}

	// Health — works without a database.
	mux.Handle("GET /healthz", chain(h.health, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))

	// 1.4 Workshop Search — public buyer-facing endpoint.
	mux.Handle("GET /api/workshops", chain(
		h.searchWorkshops,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
	))

	// C.1 Registration and Login.
	mux.Handle("POST /api/auth/register", chain(h.register, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("POST /api/auth/login", chain(h.login, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("POST /api/auth/logout", chain(h.logout, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))
	mux.Handle("GET /api/auth/me", chain(h.me, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))
	mux.Handle("POST /api/auth/forgot-password", chain(h.forgotPassword, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("POST /api/auth/reset-password", chain(h.resetPassword, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("PATCH /api/auth/me", chain(h.updateMe, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))
	mux.Handle("GET /api/auth/me/status", chain(h.meStatus, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))

	// C.2 Administrator Verification and Access Management (admin only).
	mux.Handle("GET /api/admin/workshops", chain(h.listAdminWorkshops, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleAdmin)))
	mux.Handle("GET /api/admin/workshops/{id}", chain(h.getAdminWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleAdmin)))
	mux.Handle("POST /api/admin/workshops/{id}/verify", chain(h.verifyWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleAdmin)))
	mux.Handle("GET /api/admin/users", chain(h.listAdminUsers, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleAdmin)))
	mux.Handle("PATCH /api/admin/users/{id}/status", chain(h.updateAdminUserStatus, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleAdmin)))

	// 1.2 Manufacturer Workshop Profile.
	mux.Handle("GET /api/manufacturer/workshop", chain(h.getMyWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/workshops", chain(h.createWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("GET /api/workshops/{id}", chain(h.getWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))
	mux.Handle("PUT /api/workshops/{id}", chain(h.updateWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("GET /api/workshops/{id}/public", chain(h.getPublicWorkshop, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	// 1.3 Workshop Capabilities.
	mux.Handle("GET /api/workshops/{id}/capabilities", chain(h.listCapabilities, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/workshops/{id}/capabilities", chain(h.createCapability, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("PUT /api/workshops/{id}/capabilities/{capabilityId}", chain(h.updateCapability, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("DELETE /api/workshops/{id}/capabilities/{capabilityId}", chain(h.deleteCapability, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("GET /api/manufacturer/workshop/photos", chain(h.listMyWorkshopPhotos, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/workshops/{id}/photos", chain(h.uploadWorkshopPhoto, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("GET /api/workshops/{id}/photos", chain(h.listWorkshopPhotos, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("GET /api/workshops/{id}/photos/{photoId}/content", chain(h.workshopPhotoContent, middleware.Logger, middleware.CORS(cfg.FrontendOrigin)))
	mux.Handle("GET /api/workshops/{id}/photos/{photoId}/view-url", chain(h.workshopPhotoViewURL, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed()))
	mux.Handle("DELETE /api/workshops/{id}/photos/{photoId}", chain(h.deleteWorkshopPhoto, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))

	// AI Assistant — buyer procurement guidance.
	mux.Handle("POST /api/buyer/ai-assistant", chain(
		h.generateAIPlan,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))
	// 1.1 Buyer Organization Profile.
	mux.Handle("POST /api/buyer/profile", chain(
		h.createBuyerProfile,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	mux.Handle("GET /api/buyer/profile", chain(
		h.getBuyerProfile,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	mux.Handle("PUT /api/buyer/profile", chain(
		h.updateBuyerProfile,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	// Buyer Manufacturing-Order History (FAC-10).
	mux.Handle("GET /api/buyer/orders", chain(
		h.listBuyerOrderHistory,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	// 1.1.2 Buyer RFQ History (FAC-13).
	mux.Handle("GET /api/buyer/rfqs", chain(
		h.listBuyerRFQHistory,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	// 2.1 Manufacturing RFQ Creation (FAC-27).
	mux.Handle("POST /api/buyer/rfqs", chain(
		h.createRFQDraft,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	mux.Handle("PUT /api/buyer/rfqs/{id}", chain(
		h.updateRFQDraft,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	mux.Handle("POST /api/buyer/rfqs/{id}/publish", chain(
		h.publishRFQ,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	// 2.2 Technical Drawing Upload and Version History (FAC-36).
	mux.Handle("POST /api/buyer/rfqs/{id}/drawings", chain(
		h.uploadRFQDrawing,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))
	mux.Handle("GET /api/rfqs/{id}/drawings", chain(
		h.listRFQDrawings,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(),
	))
	mux.Handle("GET /api/rfqs/{id}/drawings/{drawingId}/download-url", chain(
		h.downloadRFQDrawingURL,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(),
	))

	// 2.3 Capability-based supplier matching and invitations.
	mux.Handle("GET /api/buyer/rfqs/{id}/matches", chain(h.matchWorkshopsForRFQ, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/buyer/rfqs/{id}/invitations", chain(h.listBuyerRFQInvitations, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("POST /api/buyer/rfqs/{id}/invitations", chain(h.createRFQInvitations, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/manufacturer/invitations", chain(h.listManufacturerInvitations, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("PATCH /api/manufacturer/invitations/{id}", chain(h.respondToInvitation, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))

	// 2.4 RFQ clarification conversations, scoped to invitations.
	mux.Handle("GET /api/buyer/rfqs/{id}/clarifications", chain(h.listBuyerClarificationThreads, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("POST /api/buyer/rfqs/{id}/invitations/{invitationID}/clarifications", chain(h.createBuyerClarification, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/manufacturer/invitations/{invitationID}/clarifications", chain(h.getManufacturerClarificationThread, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/manufacturer/invitations/{invitationID}/clarifications", chain(h.createManufacturerClarification, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))

	// 1.5 Workshop Shortlisting (buyer only).
	mux.Handle("GET /api/buyer/shortlist", chain(h.listShortlist, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("POST /api/buyer/shortlist", chain(h.addShortlist, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("DELETE /api/buyer/shortlist/{workshopId}", chain(h.removeShortlist, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/buyer/shortlist/recipients", chain(h.shortlistRecipients, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))

	// Browser preflight must match OPTIONS before route-specific authentication.
	mux.Handle("OPTIONS /api/", middleware.CORS(cfg.FrontendOrigin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	// 2.5 RFQ Status and Deadline Management (buyer owning the RFQ).
	mux.Handle("GET /api/buyer/rfqs/{id}", chain(h.getBuyerRFQ, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/rfqs/{id}/status", chain(h.getRFQStatus, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("PATCH /api/rfqs/{id}/close", chain(h.closeRFQ, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("PATCH /api/rfqs/{id}/cancel", chain(h.cancelRFQ, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))

	// 3.3 Side-by-Side Quotation Comparison (buyer owning the RFQ only).
	mux.Handle("GET /api/rfqs/{id}/quotations/compare", chain(h.compareQuotations, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("GET /api/manufacturer/invitations/{id}/quotation", chain(h.getInvitationQuotation, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/manufacturer/invitations/{id}/quotation", chain(h.submitInvitationQuotation, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))

	// 3.2 Quotation Revision and Withdrawal (FAC-40).
	mux.Handle("PATCH /api/manufacturer/invitations/{id}/quotation/withdraw", chain(
		h.withdrawInvitationQuotation,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleManufacturer),
	))

	mux.Handle("GET /api/manufacturer/invitations/{id}/quotation/history", chain(
		h.listManufacturerQuotationHistory,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleManufacturer),
	))

	mux.Handle("GET /api/rfqs/{id}/quotations/history", chain(
		h.listBuyerQuotationHistory,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer),
	))

	// 3.4 Supplier Award.
	mux.Handle("GET /api/rfqs/{id}/award", chain(h.getSupplierAward, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/rfqs/{id}/award", chain(h.createSupplierAward, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	// 3.5 Manufacturing Order Generation. No POST /api/orders: the award
	// transaction generates the order (see manufacturing_order.go).
	mux.Handle("GET /api/orders/{id}", chain(h.getManufacturingOrder, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("PATCH /api/orders/{id}/confirm", chain(h.confirmManufacturingOrder, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	// 4.1 Sample Approval.
	mux.Handle("GET /api/orders/{id}/samples", chain(h.getLatestOrderSample, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("GET /api/orders/{id}/samples/history", chain(h.listOrderSamples, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("GET /api/orders/{id}/samples/{sampleId}/photos/{photoId}/download-url", chain(h.downloadSamplePhotoURL, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/samples", chain(h.submitOrderSample, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("PATCH /api/orders/{id}/samples/{sampleId}", chain(h.reviewOrderSample, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	// 4.4 Delivery and Acceptance Confirmation.
	mux.Handle("GET /api/orders/{id}/deliveries", chain(h.listOrderDeliveries, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/deliveries", chain(h.createOrderDelivery, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/deliveries/{deliveryId}/refresh", chain(h.refreshOrderDelivery, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/deliveries/{deliveryId}/accept", chain(h.acceptOrderDelivery, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("POST /api/steadfast/webhook", chain(h.steadfastWebhook, middleware.Logger))
	// 4.3 Quality Inspection Record Management.
	mux.Handle("GET /api/orders/{id}/inspections", chain(h.listOrderInspections, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/inspections", chain(h.createOrderInspection, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("GET /api/orders/{id}/inspections/{inspectionId}/photos/{photoId}/view-url", chain(h.inspectionPhotoViewURL, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/flag", chain(h.flagQualityIssue, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	mux.Handle("POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/resolve", chain(h.resolveQualityIssue, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/inspections/{inspectionId}/issues/{issueId}/close", chain(h.closeQualityIssue, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer)))
	// 4.2 Production Milestone Tracking (order participants; manufacturer writes).
	mux.Handle("GET /api/production/orders", chain(h.listProductionOrders, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	// 4.5 Order Dashboard and Performance Reporting (FAC-39).
	mux.Handle("GET /api/dashboard/orders", chain(
		h.getOrderPerformanceDashboard,
		middleware.Logger,
		middleware.CORS(cfg.FrontendOrigin),
		authed(models.RoleBuyer, models.RoleManufacturer),
	))
	mux.Handle("GET /api/orders/{id}/milestones", chain(h.listMilestones, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleBuyer, models.RoleManufacturer)))
	mux.Handle("POST /api/orders/{id}/milestones", chain(h.createMilestone, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))
	mux.Handle("PATCH /api/orders/{id}/milestones/{milestoneId}", chain(h.updateMilestone, middleware.Logger, middleware.CORS(cfg.FrontendOrigin), authed(models.RoleManufacturer)))

}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// requireDB answers 503 when the server runs without DATABASE_URL.
func (h *Handler) requireDB(w http.ResponseWriter) bool {
	if h.DB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "database not configured — set DATABASE_URL",
		})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// currentUser returns the authenticated user or answers 401.
func currentUser(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	user, ok := middleware.UserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return user, false
	}
	return user, true
}
