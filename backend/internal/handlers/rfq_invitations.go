package handlers

import (
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errRFQNotAvailableForInvitations = errors.New("RFQ is not accepting invitations")
	errWorkshopNotMatched            = errors.New("all workshops must be approved and match the RFQ")
	errWorkshopNotShortlisted        = errors.New("selected shortlist recipients must still be on your shortlist")
	errInvitationAlreadyExists       = errors.New("workshop already invited to this RFQ")
	errInvitationAlreadyResponded    = errors.New("invitation has already been answered")
	errWorkshopNotEligible           = errors.New("workshop is no longer eligible")
)

type matchCapabilityResponse struct {
	ID           uint   `json:"id"`
	Process      string `json:"process"`
	Material     string `json:"material"`
	MachineType  string `json:"machine_type"`
	MinDimension string `json:"min_dimension"`
	MaxDimension string `json:"max_dimension"`
	MOQ          int    `json:"moq"`
	LeadTimeDays int    `json:"lead_time_days"`
}

type matchWorkshopResponse struct {
	ID                 uint                      `json:"id"`
	Name               string                    `json:"name"`
	Address            string                    `json:"address"`
	OperatingLocations string                    `json:"operating_locations"`
	Description        string                    `json:"description"`
	Capabilities       []matchCapabilityResponse `json:"capabilities"`
}

type rfqMatchResponse struct {
	RFQID     uint                           `json:"rfq_id"`
	RFQStatus models.RFQStatus               `json:"rfq_status"`
	Deadline  time.Time                      `json:"deadline"`
	CanInvite bool                           `json:"can_invite"`
	Filters   services.WorkshopSearchFilters `json:"filters"`
	Workshops []matchWorkshopResponse        `json:"workshops"`
}

func matchWorkshopResponses(matches []services.WorkshopSearchResult) []matchWorkshopResponse {
	responses := make([]matchWorkshopResponse, 0, len(matches))
	for _, match := range matches {
		capabilities := make([]matchCapabilityResponse, 0, len(match.Capabilities))
		for _, capability := range match.Capabilities {
			capabilities = append(capabilities, matchCapabilityResponse{
				ID: capability.ID, Process: capability.Process, Material: capability.Material,
				MachineType: capability.MachineType, MinDimension: capability.MinDimension,
				MaxDimension: capability.MaxDimension, MOQ: capability.MOQ,
				LeadTimeDays: capability.LeadTimeDays,
			})
		}
		responses = append(responses, matchWorkshopResponse{
			ID: match.ID, Name: match.Name, Address: match.Address,
			OperatingLocations: match.OperatingLocations, Description: match.Description,
			Capabilities: capabilities,
		})
	}
	return responses
}

func workshopEligible(workshop models.Workshop, owner models.User) bool {
	return workshop.Verified && workshop.VerificationStatus == "approved" &&
		owner.Role == models.RoleManufacturer && owner.Status == models.StatusActive
}

type invitationCreateRequest struct {
	WorkshopIDs            []uint `json:"workshop_ids"`
	ShortlistedWorkshopIDs []uint `json:"shortlisted_workshop_ids"`
	District               string `json:"district"`
}

type invitationStatusRequest struct {
	Status models.InvitationStatus `json:"status"`
}

type buyerInvitationResponse struct {
	ID           uint                    `json:"id"`
	RFQID        uint                    `json:"rfq_id"`
	WorkshopID   uint                    `json:"workshop_id"`
	WorkshopName string                  `json:"workshop_name"`
	Status       models.InvitationStatus `json:"status"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}

type invitationRFQSummary struct {
	ID                  uint             `json:"id"`
	Title               string           `json:"title"`
	Process             string           `json:"process"`
	Material            string           `json:"material"`
	Quantity            int              `json:"quantity"`
	Dimensions          string           `json:"dimensions"`
	Tolerances          string           `json:"tolerances"`
	SpecialInstructions string           `json:"special_instructions"`
	DeliveryLocation    string           `json:"delivery_location"`
	Deadline            time.Time        `json:"deadline"`
	Status              models.RFQStatus `json:"status"`
}

type manufacturerInvitationResponse struct {
	ID           uint                    `json:"id"`
	RFQID        uint                    `json:"rfq_id"`
	WorkshopID   uint                    `json:"workshop_id"`
	WorkshopName string                  `json:"workshop_name"`
	Status       models.InvitationStatus `json:"status"`
	CanRespond   bool                    `json:"can_respond"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
	RFQ          invitationRFQSummary    `json:"rfq"`
}

func (h *Handler) activeInvitationUser(w http.ResponseWriter, r *http.Request, role models.Role) (models.User, bool) {
	if !h.requireDB(w) {
		return models.User{}, false
	}
	user, ok := currentUser(w, r)
	if !ok {
		return models.User{}, false
	}
	if user.Role != role || user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active account with the required role is required")
		return models.User{}, false
	}
	return user, true
}

func rfqIDFromPath(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid RFQ id")
		return 0, false
	}
	return uint(id), true
}

func loadBuyerRFQ(db *gorm.DB, id, buyerID uint) (models.RFQ, error) {
	var rfq models.RFQ
	err := db.Where("id = ? AND buyer_id = ?", id, buyerID).First(&rfq).Error
	return rfq, err
}

func (h *Handler) matchWorkshopsForRFQ(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	rfq, ok := h.loadOwnedRFQ(w, r, user)
	if !ok {
		return
	}
	if strings.TrimSpace(rfq.Process) == "" || strings.TrimSpace(rfq.Material) == "" {
		writeError(w, http.StatusConflict, "RFQ must specify a process and material before matching")
		return
	}
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	if len(district) > 100 {
		writeError(w, http.StatusBadRequest, "district must be at most 100 characters")
		return
	}
	filters := services.WorkshopSearchFilters{
		Process:  rfq.Process,
		Material: rfq.Material,
		District: district,
	}
	matches, err := services.SearchWorkshops(h.DB.WithContext(r.Context()), filters)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not match workshops")
		return
	}
	writeJSON(w, http.StatusOK, rfqMatchResponse{
		RFQID:     rfq.ID,
		RFQStatus: rfq.Status,
		Deadline:  rfq.Deadline,
		CanInvite: services.ValidateQuotationWindow(rfq, time.Now()) == nil,
		Filters:   filters,
		Workshops: matchWorkshopResponses(matches),
	})
}

func (h *Handler) loadOwnedRFQ(w http.ResponseWriter, r *http.Request, user models.User) (models.RFQ, bool) {
	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return models.RFQ{}, false
	}
	rfq, err := loadBuyerRFQ(h.DB.WithContext(r.Context()), id, user.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "RFQ not found")
		} else {
			writeError(w, http.StatusInternalServerError, "could not load RFQ")
		}
		return models.RFQ{}, false
	}
	return rfq, true
}

func validateMatchedRecipients(tx *gorm.DB, rfq models.RFQ, district string, ids []uint) error {
	var capabilities []models.Capability
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("workshop_id IN ?", ids).
		Where("LOWER(process) = LOWER(?) AND LOWER(material) = LOWER(?)", rfq.Process, rfq.Material).
		Order("id ASC").Find(&capabilities).Error; err != nil {
		return err
	}
	matches, err := services.SearchWorkshops(tx, services.WorkshopSearchFilters{
		Process: rfq.Process, Material: rfq.Material, District: district,
	})
	if err != nil {
		return err
	}
	matched := make(map[uint]bool, len(matches))
	for _, match := range matches {
		matched[match.ID] = true
	}
	for _, id := range ids {
		if !matched[id] {
			return errWorkshopNotMatched
		}
	}
	return nil
}

func (h *Handler) createRFQInvitations(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	rfqID, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}
	var req invitationCreateRequest
	if !readJSON(w, r, &req) {
		return
	}
	req.District = strings.TrimSpace(req.District)
	if len(req.District) > 100 {
		writeError(w, http.StatusBadRequest, "district must be at most 100 characters")
		return
	}
	ids := slices.Concat(req.WorkshopIDs, req.ShortlistedWorkshopIDs)
	if len(ids) == 0 || len(ids) > 100 {
		writeError(w, http.StatusBadRequest, "select between 1 and 100 workshops")
		return
	}
	workshopSet := make(map[uint]struct{}, len(ids))
	for _, workshopID := range ids {
		if workshopID == 0 {
			writeError(w, http.StatusBadRequest, "invalid workshop id")
			return
		}
		if _, exists := workshopSet[workshopID]; exists {
			writeError(w, http.StatusBadRequest, "duplicate workshop id in request")
			return
		}
		workshopSet[workshopID] = struct{}{}
	}

	var created []models.RFQInvitation
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var rfq models.RFQ
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND buyer_id = ?", rfqID, user.ID).First(&rfq).Error
		if err != nil {
			return err
		}
		if strings.TrimSpace(rfq.Process) == "" || strings.TrimSpace(rfq.Material) == "" {
			return errRFQNotAvailableForInvitations
		}
		if err := services.ValidateQuotationWindow(rfq, time.Now()); err != nil {
			return errRFQNotAvailableForInvitations
		}

		sortedWorkshopIDs := slices.Clone(ids)
		slices.Sort(sortedWorkshopIDs)
		var selectedWorkshops []models.Workshop
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", sortedWorkshopIDs).Order("id ASC").
			Find(&selectedWorkshops).Error; err != nil {
			return err
		}
		if len(selectedWorkshops) != len(sortedWorkshopIDs) {
			return errWorkshopNotMatched
		}
		ownerIDs := make([]uint, 0, len(selectedWorkshops))
		seenOwners := make(map[uint]struct{}, len(selectedWorkshops))
		for _, workshop := range selectedWorkshops {
			if _, seen := seenOwners[workshop.UserID]; !seen {
				seenOwners[workshop.UserID] = struct{}{}
				ownerIDs = append(ownerIDs, workshop.UserID)
			}
		}
		sort.Slice(ownerIDs, func(i, j int) bool { return ownerIDs[i] < ownerIDs[j] })
		var owners []models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", ownerIDs).Order("id ASC").Find(&owners).Error; err != nil {
			return err
		}
		ownersByID := make(map[uint]models.User, len(owners))
		for _, owner := range owners {
			ownersByID[owner.ID] = owner
		}
		for _, workshop := range selectedWorkshops {
			owner, ok := ownersByID[workshop.UserID]
			if !ok || !workshopEligible(workshop, owner) {
				return errWorkshopNotMatched
			}
		}
		if len(req.ShortlistedWorkshopIDs) > 0 {
			var saved []models.Shortlist
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("buyer_id = ? AND workshop_id IN ?", user.ID, req.ShortlistedWorkshopIDs).
				Order("id ASC").Find(&saved).Error; err != nil {
				return err
			}
			if len(saved) != len(req.ShortlistedWorkshopIDs) {
				return errWorkshopNotShortlisted
			}
		}
		if len(req.WorkshopIDs) > 0 {
			if err := validateMatchedRecipients(tx, rfq, req.District, req.WorkshopIDs); err != nil {
				return err
			}
		}

		var existing int64
		if err := tx.Model(&models.RFQInvitation{}).
			Where("rfq_id = ? AND workshop_id IN ?", rfq.ID, ids).
			Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return errInvitationAlreadyExists
		}

		created = make([]models.RFQInvitation, 0, len(ids))
		for _, workshopID := range ids {
			created = append(created, models.RFQInvitation{
				RFQID: rfq.ID, WorkshopID: workshopID, Status: models.InvitePending,
			})
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		createdIDs := make([]uint, 0, len(created))
		for _, invitation := range created {
			createdIDs = append(createdIDs, invitation.ID)
		}
		return tx.Preload("Workshop").Where("id IN ?", createdIDs).
			Order("id ASC").Find(&created).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			writeError(w, http.StatusNotFound, "RFQ not found")
		case errors.Is(err, errRFQNotAvailableForInvitations):
			writeError(w, http.StatusConflict, "RFQ is not accepting invitations")
		case errors.Is(err, errWorkshopNotMatched):
			writeError(w, http.StatusBadRequest, "all workshops must be approved and match the RFQ")
		case errors.Is(err, errWorkshopNotShortlisted):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, errInvitationAlreadyExists):
			writeError(w, http.StatusConflict, "one or more workshops have already been invited")
		default:
			writeError(w, http.StatusInternalServerError, "could not create invitations")
		}
		return
	}

	writeJSON(w, http.StatusCreated, buyerInvitationResponses(created))
}

func buyerInvitationResponses(invitations []models.RFQInvitation) []buyerInvitationResponse {
	if len(invitations) == 0 {
		return []buyerInvitationResponse{}
	}
	responses := make([]buyerInvitationResponse, 0, len(invitations))
	for _, invitation := range invitations {
		responses = append(responses, buyerInvitationResponse{
			ID: invitation.ID, RFQID: invitation.RFQID,
			WorkshopID: invitation.WorkshopID, WorkshopName: invitation.Workshop.Name,
			Status: invitation.Status, CreatedAt: invitation.CreatedAt, UpdatedAt: invitation.UpdatedAt,
		})
	}
	sort.Slice(responses, func(i, j int) bool { return responses[i].WorkshopID < responses[j].WorkshopID })
	return responses
}

func (h *Handler) listBuyerRFQInvitations(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	rfq, ok := h.loadOwnedRFQ(w, r, user)
	if !ok {
		return
	}
	var invitations []models.RFQInvitation
	if err := h.DB.WithContext(r.Context()).Preload("Workshop").
		Where("rfq_id = ?", rfq.ID).Order("created_at ASC, id ASC").
		Find(&invitations).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load invitations")
		return
	}
	responses := make([]buyerInvitationResponse, 0, len(invitations))
	for _, invitation := range invitations {
		responses = append(responses, buyerInvitationResponse{
			ID: invitation.ID, RFQID: invitation.RFQID,
			WorkshopID: invitation.WorkshopID, WorkshopName: invitation.Workshop.Name,
			Status: invitation.Status, CreatedAt: invitation.CreatedAt, UpdatedAt: invitation.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *Handler) listManufacturerInvitations(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	var workshopIDs []uint
	if err := h.DB.WithContext(r.Context()).Model(&models.Workshop{}).
		Where("user_id = ?", user.ID).Pluck("id", &workshopIDs).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load manufacturer workshops")
		return
	}
	if len(workshopIDs) == 0 {
		writeJSON(w, http.StatusOK, []manufacturerInvitationResponse{})
		return
	}
	var invitations []models.RFQInvitation
	if err := h.DB.WithContext(r.Context()).Preload("RFQ").Preload("Workshop").
		Where("workshop_id IN ?", workshopIDs).
		Order("created_at DESC, id DESC").Find(&invitations).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load invitations")
		return
	}
	responses := make([]manufacturerInvitationResponse, 0, len(invitations))
	for _, invitation := range invitations {
		rfq := invitation.RFQ
		responses = append(responses, manufacturerInvitationResponse{
			ID: invitation.ID, RFQID: invitation.RFQID,
			WorkshopID: invitation.WorkshopID, WorkshopName: invitation.Workshop.Name,
			Status: invitation.Status, CreatedAt: invitation.CreatedAt, UpdatedAt: invitation.UpdatedAt,
			CanRespond: invitation.Status == models.InvitePending && services.ValidateQuotationWindow(rfq, time.Now()) == nil,
			RFQ: invitationRFQSummary{
				ID: rfq.ID, Title: rfq.Title, Process: rfq.Process, Material: rfq.Material,
				Quantity: rfq.Quantity, Dimensions: rfq.Dimensions,
				Tolerances: rfq.Tolerances, SpecialInstructions: rfq.SpecialInstructions,
				DeliveryLocation: rfq.DeliveryLocation, Deadline: rfq.Deadline, Status: rfq.Status,
			},
		})
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *Handler) respondToInvitation(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid invitation id")
		return
	}
	var req invitationStatusRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.Status != models.InviteAccepted && req.Status != models.InviteDeclined {
		writeError(w, http.StatusBadRequest, "status must be accepted or declined")
		return
	}

	var invitation models.RFQInvitation
	err = h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var workshopIDs []uint
		if err := tx.Model(&models.Workshop{}).Where("user_id = ?", user.ID).
			Pluck("id", &workshopIDs).Error; err != nil {
			return err
		}
		if len(workshopIDs) == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND workshop_id IN ?", uint(id), workshopIDs).
			First(&invitation).Error; err != nil {
			return err
		}

		var rfq models.RFQ
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&rfq, invitation.RFQID).Error; err != nil {
			return err
		}
		if err := services.ValidateQuotationWindow(rfq, time.Now()); err != nil {
			return errRFQNotAvailableForInvitations
		}
		if invitation.Status != req.Status && invitation.Status != models.InvitePending {
			return errInvitationAlreadyResponded
		}
		if req.Status == models.InviteAccepted && invitation.Status == models.InvitePending {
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
			if owner.ID != user.ID || !workshopEligible(workshop, owner) {
				return errWorkshopNotEligible
			}
		}
		if invitation.Status != req.Status {
			invitation.Status = req.Status
			if err := tx.Save(&invitation).Error; err != nil {
				return err
			}
		}
		return tx.Preload("Workshop").First(&invitation, invitation.ID).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			writeError(w, http.StatusNotFound, "invitation not found")
		case errors.Is(err, errRFQNotAvailableForInvitations):
			writeError(w, http.StatusConflict, "RFQ is not accepting invitation responses")
		case errors.Is(err, errInvitationAlreadyResponded):
			writeError(w, http.StatusConflict, "invitation has already been answered")
		case errors.Is(err, errWorkshopNotEligible):
			writeError(w, http.StatusConflict, "workshop is no longer eligible to accept this invitation")
		default:
			writeError(w, http.StatusInternalServerError, "could not update invitation")
		}
		return
	}
	writeJSON(w, http.StatusOK, buyerInvitationResponse{
		ID: invitation.ID, RFQID: invitation.RFQID,
		WorkshopID: invitation.WorkshopID, WorkshopName: invitation.Workshop.Name,
		Status: invitation.Status, CreatedAt: invitation.CreatedAt, UpdatedAt: invitation.UpdatedAt,
	})
}
