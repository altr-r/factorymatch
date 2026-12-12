package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"factorymatch/internal/models"
)

type capabilityRequest struct {
	Process      string `json:"process"`
	Material     string `json:"material"`
	MachineType  string `json:"machine_type"`
	MinDimension string `json:"min_dimension"`
	MaxDimension string `json:"max_dimension"`
	MOQ          int    `json:"moq"`
	LeadTimeDays int    `json:"lead_time_days"`
}

const (
	maxCapabilityMOQ          = 10_000_000
	maxCapabilityLeadTimeDays = 3_650
)

var errDuplicateCapability = errors.New("capability already exists")

var dimensionPattern = regexp.MustCompile(
	`(?i)^\s*(\d+(?:\.\d+)?)\s*[xX]\s*(\d+(?:\.\d+)?)\s*[xX]\s*(\d+(?:\.\d+)?)\s*(mm|cm|m|in)\s*$`,
)

func parseDimension(value string) ([3]float64, string, error) {
	var dimensions [3]float64
	matches := dimensionPattern.FindStringSubmatch(value)
	if matches == nil {
		return dimensions, "", errors.New("dimensions must use L x W x H followed by mm, cm, m or in")
	}

	unit := strings.ToLower(matches[4])
	multiplier := map[string]float64{"mm": 1, "cm": 10, "m": 1000, "in": 25.4}[unit]
	for i := range dimensions {
		value, err := strconv.ParseFloat(matches[i+1], 64)
		if err != nil || math.IsInf(value, 0) || math.IsNaN(value) || value <= 0 {
			return dimensions, "", errors.New("each dimension must be a positive number")
		}
		dimensions[i] = value * multiplier
		if math.IsInf(dimensions[i], 0) || math.IsNaN(dimensions[i]) {
			return dimensions, "", errors.New("dimension value is too large")
		}
	}
	return dimensions, unit, nil
}

func formatDimension(dimensions [3]float64) string {
	return fmt.Sprintf("%s x %s x %s mm",
		strconv.FormatFloat(dimensions[0], 'f', -1, 64),
		strconv.FormatFloat(dimensions[1], 'f', -1, 64),
		strconv.FormatFloat(dimensions[2], 'f', -1, 64),
	)
}

func validateCapability(req *capabilityRequest) string {
	req.Process = strings.TrimSpace(req.Process)
	req.Material = strings.TrimSpace(req.Material)
	req.MachineType = strings.TrimSpace(req.MachineType)

	for _, field := range []struct {
		name  string
		value string
	}{
		{"process", req.Process},
		{"material", req.Material},
		{"machine type", req.MachineType},
	} {
		if field.value == "" {
			return field.name + " is required"
		}
		if utf8.RuneCountInString(field.value) > 100 {
			return field.name + " must be at most 100 characters"
		}
	}
	if req.MOQ <= 0 {
		return "moq must be greater than zero"
	}
	if req.MOQ > maxCapabilityMOQ {
		return "moq must be at most 10000000"
	}
	if req.LeadTimeDays <= 0 {
		return "lead_time_days must be greater than zero"
	}
	if req.LeadTimeDays > maxCapabilityLeadTimeDays {
		return "lead_time_days must be at most 3650"
	}

	minimum, _, err := parseDimension(req.MinDimension)
	if err != nil {
		return "min_dimension: " + err.Error()
	}
	maximum, _, err := parseDimension(req.MaxDimension)
	if err != nil {
		return "max_dimension: " + err.Error()
	}
	for i := range minimum {
		if minimum[i] > maximum[i] {
			return "min_dimension must not exceed max_dimension on any axis"
		}
	}
	req.MinDimension = formatDimension(minimum)
	req.MaxDimension = formatDimension(maximum)
	return ""
}

func (h *Handler) capabilityWorkshop(w http.ResponseWriter, r *http.Request) (models.Workshop, bool) {
	if !h.requireDB(w) {
		return models.Workshop{}, false
	}
	user, ok := currentUser(w, r)
	if !ok {
		return models.Workshop{}, false
	}
	if user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active manufacturer account required")
		return models.Workshop{}, false
	}
	workshop, ok := h.loadWorkshop(w, r)
	if !ok {
		return models.Workshop{}, false
	}
	if workshop.UserID != user.ID {
		writeError(w, http.StatusForbidden, "not your workshop")
		return models.Workshop{}, false
	}
	return workshop, true
}

func capabilityExists(tx *gorm.DB, workshopID uint, req capabilityRequest, excludeID uint) (bool, error) {
	query := tx.Model(&models.Capability{}).
		Where("workshop_id = ?", workshopID).
		Where("LOWER(process) = LOWER(?)", req.Process).
		Where("LOWER(material) = LOWER(?)", req.Material).
		Where("LOWER(machine_type) = LOWER(?)", req.MachineType).
		Where("min_dimension = ? AND max_dimension = ?", req.MinDimension, req.MaxDimension).
		Where("moq = ? AND lead_time_days = ?", req.MOQ, req.LeadTimeDays)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func lockCapabilityWorkshop(tx *gorm.DB, workshopID uint) error {
	var workshop models.Workshop
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&workshop, workshopID).Error
}

func (h *Handler) listCapabilities(w http.ResponseWriter, r *http.Request) {
	workshop, ok := h.capabilityWorkshop(w, r)
	if !ok {
		return
	}
	capabilities := []models.Capability{}
	if err := h.DB.Where("workshop_id = ?", workshop.ID).
		Order("id ASC").Find(&capabilities).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load capabilities")
		return
	}
	writeJSON(w, http.StatusOK, capabilities)
}

func (h *Handler) createCapability(w http.ResponseWriter, r *http.Request) {
	workshop, ok := h.capabilityWorkshop(w, r)
	if !ok {
		return
	}
	var req capabilityRequest
	if !readJSON(w, r, &req) {
		return
	}
	if message := validateCapability(&req); message != "" {
		writeError(w, http.StatusBadRequest, message)
		return
	}
	capability := models.Capability{
		WorkshopID:   workshop.ID,
		Process:      req.Process,
		Material:     req.Material,
		MachineType:  req.MachineType,
		MinDimension: req.MinDimension,
		MaxDimension: req.MaxDimension,
		MOQ:          req.MOQ,
		LeadTimeDays: req.LeadTimeDays,
	}
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := lockCapabilityWorkshop(tx, workshop.ID); err != nil {
			return err
		}
		exists, err := capabilityExists(tx, workshop.ID, req, 0)
		if err != nil {
			return err
		}
		if exists {
			return errDuplicateCapability
		}
		return tx.Create(&capability).Error
	})
	if errors.Is(err, errDuplicateCapability) {
		writeError(w, http.StatusConflict, "an identical capability already exists for this workshop")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create capability")
		return
	}
	writeJSON(w, http.StatusCreated, capability)
}

func (h *Handler) loadCapabilityID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue("capabilityId"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid capability id")
		return 0, false
	}
	return uint(id), true
}

func (h *Handler) updateCapability(w http.ResponseWriter, r *http.Request) {
	workshop, ok := h.capabilityWorkshop(w, r)
	if !ok {
		return
	}
	id, ok := h.loadCapabilityID(w, r)
	if !ok {
		return
	}
	var req capabilityRequest
	if !readJSON(w, r, &req) {
		return
	}
	if message := validateCapability(&req); message != "" {
		writeError(w, http.StatusBadRequest, message)
		return
	}
	var capability models.Capability
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := lockCapabilityWorkshop(tx, workshop.ID); err != nil {
			return err
		}
		if err := tx.Where("id = ? AND workshop_id = ?", id, workshop.ID).
			First(&capability).Error; err != nil {
			return err
		}
		exists, err := capabilityExists(tx, workshop.ID, req, capability.ID)
		if err != nil {
			return err
		}
		if exists {
			return errDuplicateCapability
		}
		capability.Process = req.Process
		capability.Material = req.Material
		capability.MachineType = req.MachineType
		capability.MinDimension = req.MinDimension
		capability.MaxDimension = req.MaxDimension
		capability.MOQ = req.MOQ
		capability.LeadTimeDays = req.LeadTimeDays
		return tx.Save(&capability).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "capability not found")
		return
	}
	if errors.Is(err, errDuplicateCapability) {
		writeError(w, http.StatusConflict, "an identical capability already exists for this workshop")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update capability")
		return
	}
	writeJSON(w, http.StatusOK, capability)
}

func (h *Handler) deleteCapability(w http.ResponseWriter, r *http.Request) {
	workshop, ok := h.capabilityWorkshop(w, r)
	if !ok {
		return
	}
	id, ok := h.loadCapabilityID(w, r)
	if !ok {
		return
	}
	result := h.DB.Where("id = ? AND workshop_id = ?", id, workshop.ID).
		Delete(&models.Capability{})
	if result.Error != nil {
		writeError(w, http.StatusInternalServerError, "could not delete capability")
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "capability not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
