package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxClarificationMessageLength = 4000
	maxClarificationMessages      = 200
)

var (
	errClarificationWindowClosed = errors.New("clarifications are not open")
	errClarificationDeclined     = errors.New("declined invitations are read-only")
	errClarificationNotStarted   = errors.New("manufacturer must ask a question before the buyer can respond")
	errClarificationIneligible   = errors.New("workshop is no longer eligible")
)

type clarificationCreateRequest struct {
	Message string `json:"message"`
}

type clarificationMessageResponse struct {
	ID         uint        `json:"id"`
	SenderID   uint        `json:"sender_id"`
	SenderName string      `json:"sender_name"`
	SenderRole models.Role `json:"sender_role"`
	Message    string      `json:"message"`
	CreatedAt  time.Time   `json:"created_at"`
}

type clarificationThreadResponse struct {
	InvitationID      uint                           `json:"invitation_id"`
	RFQID             uint                           `json:"rfq_id"`
	WorkshopID        uint                           `json:"workshop_id"`
	WorkshopName      string                         `json:"workshop_name"`
	InvitationStatus  models.InvitationStatus        `json:"invitation_status"`
	CanSend           bool                           `json:"can_send"`
	Messages          []clarificationMessageResponse `json:"messages"`
	TotalMessages     int64                          `json:"total_messages"`
	MessageLimit      int                            `json:"message_limit"`
	MessagesTruncated bool                           `json:"messages_truncated"`
}

func clarificationPathID(w http.ResponseWriter, r *http.Request, key string) (uint, bool) {
	value, err := strconv.ParseUint(r.PathValue(key), 10, strconv.IntSize)
	if err != nil || value == 0 {
		writeError(w, http.StatusBadRequest, "invalid clarification resource id")
		return 0, false
	}
	return uint(value), true
}

func readClarificationMessage(w http.ResponseWriter, r *http.Request) (string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	var req clarificationCreateRequest
	if !readJSON(w, r, &req) {
		return "", false
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return "", false
	}
	if utf8.RuneCountInString(req.Message) > maxClarificationMessageLength {
		writeError(w, http.StatusBadRequest, "message must be at most 4000 characters")
		return "", false
	}
	return req.Message, true
}

func invitationCanSend(rfq models.RFQ, invitation models.RFQInvitation, eligible bool, now time.Time) bool {
	if !eligible {
		return false
	}
	if invitation.Status != models.InvitePending && invitation.Status != models.InviteAccepted {
		return false
	}
	return services.ValidateQuotationWindow(rfq, now) == nil
}

func clarificationMessageResponses(messages []models.Clarification) []clarificationMessageResponse {
	responses := make([]clarificationMessageResponse, 0, len(messages))
	for _, message := range messages {
		responses = append(responses, clarificationMessageResponse{
			ID: message.ID, SenderID: message.SenderID,
			SenderName: message.Sender.Name, SenderRole: message.Sender.Role,
			Message: message.Message, CreatedAt: message.CreatedAt,
		})
	}
	return responses
}

type clarificationHistory struct {
	Messages  []models.Clarification
	Total     int64
	Truncated bool
}

func loadClarificationMessages(db *gorm.DB, invitation models.RFQInvitation) (clarificationHistory, error) {
	var total int64
	if err := db.Model(&models.Clarification{}).
		Where("rfq_id = ? AND invitation_id = ?", invitation.RFQID, invitation.ID).
		Count(&total).Error; err != nil {
		return clarificationHistory{}, err
	}
	var messages []models.Clarification
	err := db.Preload("Sender").
		Where("rfq_id = ? AND invitation_id = ?", invitation.RFQID, invitation.ID).
		Order("created_at DESC, id DESC").
		Limit(maxClarificationMessages).Find(&messages).Error
	if err != nil {
		return clarificationHistory{}, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return clarificationHistory{
		Messages: messages, Total: total,
		Truncated: total > int64(len(messages)),
	}, nil
}

func clarificationEligibility(db *gorm.DB, invitations []models.RFQInvitation) (map[uint]bool, error) {
	ownerIDs := make([]uint, 0, len(invitations))
	seen := make(map[uint]struct{}, len(invitations))
	for _, invitation := range invitations {
		if _, ok := seen[invitation.Workshop.UserID]; !ok {
			seen[invitation.Workshop.UserID] = struct{}{}
			ownerIDs = append(ownerIDs, invitation.Workshop.UserID)
		}
	}
	var owners []models.User
	if len(ownerIDs) > 0 {
		if err := db.Where("id IN ?", ownerIDs).Find(&owners).Error; err != nil {
			return nil, err
		}
	}
	ownersByID := make(map[uint]models.User, len(owners))
	for _, owner := range owners {
		ownersByID[owner.ID] = owner
	}
	eligible := make(map[uint]bool, len(invitations))
	for _, invitation := range invitations {
		owner, ok := ownersByID[invitation.Workshop.UserID]
		eligible[invitation.ID] = ok && workshopEligible(invitation.Workshop, owner)
	}
	return eligible, nil
}

func makeClarificationThreadResponse(
	invitation models.RFQInvitation,
	history clarificationHistory,
	rfq models.RFQ,
	userRole models.Role,
	eligible bool,
	manufacturerStarted bool,
	now time.Time,
) clarificationThreadResponse {
	canSend := invitationCanSend(rfq, invitation, eligible, now)
	if userRole == models.RoleBuyer && !manufacturerStarted {
		canSend = false
	}
	return clarificationThreadResponse{
		InvitationID: invitation.ID, RFQID: invitation.RFQID,
		WorkshopID: invitation.WorkshopID, WorkshopName: invitation.Workshop.Name,
		InvitationStatus: invitation.Status, CanSend: canSend,
		Messages:      clarificationMessageResponses(history.Messages),
		TotalMessages: history.Total, MessageLimit: maxClarificationMessages,
		MessagesTruncated: history.Truncated,
	}
}

func manufacturerWorkshopIDs(db *gorm.DB, userID uint) ([]uint, error) {
	var workshopIDs []uint
	err := db.Model(&models.Workshop{}).Where("user_id = ?", userID).Pluck("id", &workshopIDs).Error
	return workshopIDs, err
}

func loadManufacturerClarificationInvitation(
	db *gorm.DB,
	invitationID uint,
	userID uint,
) (models.RFQInvitation, error) {
	workshopIDs, err := manufacturerWorkshopIDs(db, userID)
	if err != nil {
		return models.RFQInvitation{}, err
	}
	if len(workshopIDs) == 0 {
		return models.RFQInvitation{}, gorm.ErrRecordNotFound
	}
	var invitation models.RFQInvitation
	err = db.Preload("Workshop").
		Where("id = ? AND workshop_id IN ?", invitationID, workshopIDs).
		First(&invitation).Error
	return invitation, err
}

func writeClarificationReadError(w http.ResponseWriter, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "clarification thread not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "could not load clarification thread")
}

func (h *Handler) getManufacturerClarificationThread(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	invitationID, ok := clarificationPathID(w, r, "invitationID")
	if !ok {
		return
	}
	db := h.DB.WithContext(r.Context())
	invitation, err := loadManufacturerClarificationInvitation(db, invitationID, user.ID)
	if err != nil {
		writeClarificationReadError(w, err)
		return
	}
	var rfq models.RFQ
	if err := db.First(&rfq, invitation.RFQID).Error; err != nil {
		writeClarificationReadError(w, err)
		return
	}
	history, err := loadClarificationMessages(db, invitation)
	if err != nil {
		writeClarificationReadError(w, err)
		return
	}
	eligible, err := clarificationEligibility(db, []models.RFQInvitation{invitation})
	if err != nil {
		writeClarificationReadError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeClarificationThreadResponse(
		invitation, history, rfq, models.RoleManufacturer, eligible[invitation.ID], true, time.Now(),
	))
}

func (h *Handler) listBuyerClarificationThreads(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	rfq, ok := h.loadOwnedRFQ(w, r, user)
	if !ok {
		return
	}
	db := h.DB.WithContext(r.Context())
	var invitations []models.RFQInvitation
	if err := db.Preload("Workshop").Where("rfq_id = ?", rfq.ID).
		Order("created_at ASC, id ASC").Find(&invitations).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load clarification threads")
		return
	}
	if len(invitations) == 0 {
		writeJSON(w, http.StatusOK, []clarificationThreadResponse{})
		return
	}

	eligible, err := clarificationEligibility(db, invitations)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not verify clarification access")
		return
	}
	responses := make([]clarificationThreadResponse, 0, len(invitations))
	now := time.Now()
	for _, invitation := range invitations {
		history, err := loadClarificationMessages(db, invitation)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load clarification messages")
			return
		}
		var manufacturerMessages int64
		if err := db.Model(&models.Clarification{}).
			Where("rfq_id = ? AND invitation_id = ? AND sender_id <> ?",
				rfq.ID, invitation.ID, rfq.BuyerID).
			Count(&manufacturerMessages).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "could not load clarification messages")
			return
		}
		responses = append(responses, makeClarificationThreadResponse(
			invitation, history, rfq, models.RoleBuyer,
			eligible[invitation.ID], manufacturerMessages > 0, now,
		))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *Handler) createManufacturerClarification(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	invitationID, ok := clarificationPathID(w, r, "invitationID")
	if !ok {
		return
	}
	message, ok := readClarificationMessage(w, r)
	if !ok {
		return
	}
	h.createClarificationMessage(w, r, user, models.RoleManufacturer, 0, invitationID, message)
}

func (h *Handler) createBuyerClarification(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	rfqID, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}
	invitationID, ok := clarificationPathID(w, r, "invitationID")
	if !ok {
		return
	}
	message, ok := readClarificationMessage(w, r)
	if !ok {
		return
	}
	h.createClarificationMessage(w, r, user, models.RoleBuyer, rfqID, invitationID, message)
}

func (h *Handler) createClarificationMessage(
	w http.ResponseWriter,
	r *http.Request,
	user models.User,
	role models.Role,
	rfqID uint,
	invitationID uint,
	message string,
) {
	db := h.DB.WithContext(r.Context())
	var created models.Clarification
	err := db.Transaction(func(tx *gorm.DB) error {
		var invitation models.RFQInvitation
		invitationQuery := tx.Clauses(clause.Locking{Strength: "UPDATE"})
		var err error
		if role == models.RoleManufacturer {
			var workshopIDs []uint
			workshopIDs, err = manufacturerWorkshopIDs(tx, user.ID)
			if err != nil {
				return err
			}
			if len(workshopIDs) == 0 {
				return gorm.ErrRecordNotFound
			}
			err = invitationQuery.Preload("Workshop").
				Where("id = ? AND workshop_id IN ?", invitationID, workshopIDs).
				First(&invitation).Error
		} else {
			err = invitationQuery.Preload("Workshop").
				Where("id = ? AND rfq_id = ? AND rfq_id IN (SELECT id FROM rfqs WHERE buyer_id = ?)",
					invitationID, rfqID, user.ID).
				First(&invitation).Error
		}
		if err != nil {
			return err
		}

		var rfq models.RFQ
		rfqQuery := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", invitation.RFQID)
		if role == models.RoleBuyer {
			rfqQuery = rfqQuery.Where("buyer_id = ?", user.ID)
		}
		if err := rfqQuery.First(&rfq).Error; err != nil {
			return err
		}
		var workshop models.Workshop
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&workshop, invitation.WorkshopID).Error; err != nil {
			return err
		}
		var owner models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&owner, workshop.UserID).Error; err != nil {
			return err
		}
		if !workshopEligible(workshop, owner) {
			return errClarificationIneligible
		}
		if !invitationCanSend(rfq, invitation, true, time.Now()) {
			if invitation.Status == models.InviteDeclined {
				return errClarificationDeclined
			}
			return errClarificationWindowClosed
		}
		if role == models.RoleBuyer {
			var manufacturerMessages int64
			if err := tx.Model(&models.Clarification{}).
				Where("rfq_id = ? AND invitation_id = ? AND sender_id <> ?",
					rfq.ID, invitation.ID, rfq.BuyerID).
				Count(&manufacturerMessages).Error; err != nil {
				return err
			}
			if manufacturerMessages == 0 {
				return errClarificationNotStarted
			}
		}

		created = models.Clarification{
			RFQID: rfq.ID, InvitationID: &invitation.ID,
			SenderID: user.ID, Message: message,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		return tx.Preload("Sender").First(&created, created.ID).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			writeError(w, http.StatusNotFound, "clarification thread not found")
		case errors.Is(err, errClarificationWindowClosed):
			writeError(w, http.StatusConflict, "clarifications are closed for this RFQ")
		case errors.Is(err, errClarificationDeclined):
			writeError(w, http.StatusConflict, "declined invitations are read-only")
		case errors.Is(err, errClarificationIneligible):
			writeError(w, http.StatusConflict, "workshop is no longer eligible to participate in this RFQ")
		case errors.Is(err, errClarificationNotStarted):
			writeError(w, http.StatusConflict, "manufacturer must ask a question before the buyer can respond")
		default:
			writeError(w, http.StatusInternalServerError, "could not create clarification message")
		}
		return
	}
	writeJSON(w, http.StatusCreated, clarificationMessageResponses([]models.Clarification{created})[0])
}
