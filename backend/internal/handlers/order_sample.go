package handlers

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"gorm.io/gorm"
)

var errSampleChanged = errors.New("only the latest submitted sample can be reviewed")

func latestOrderSample(tx *gorm.DB, orderID uint) (models.Sample, error) {
	var sample models.Sample
	err := tx.Where("order_id = ?", orderID).Order("created_at DESC, id DESC").First(&sample).Error
	return sample, err
}

func (h *Handler) getLatestOrderSample(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	tx := h.DB.WithContext(r.Context())
	var order models.ManufacturingOrder
	if err := productionOrderScope(tx, user).First(&order, id).Error; err != nil {
		writeSampleError(w, err)
		return
	}
	sample, err := latestOrderSample(tx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sample)
}

func (h *Handler) submitOrderSample(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	var input struct {
		Measurements string `json:"measurements"`
		Notes        string `json:"notes"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	input.Measurements = strings.TrimSpace(input.Measurements)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.Measurements == "" || utf8.RuneCountInString(input.Measurements) > 2000 || utf8.RuneCountInString(input.Notes) > 2000 {
		writeError(w, http.StatusBadRequest, "enter sample measurements and optional notes of up to 2000 characters each")
		return
	}
	sample := models.Sample{OrderID: id, Measurements: input.Measurements, Notes: input.Notes, Status: "submitted"}
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := lockProductionOrder(tx, user, id); err != nil {
			return err
		}
		return tx.Create(&sample).Error
	})
	if err != nil {
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sample)
}

func (h *Handler) reviewOrderSample(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	sampleID, ok := productionID(w, r, "sampleId")
	if !ok {
		return
	}
	var input struct {
		Status  string `json:"status"`
		Comment string `json:"review_comment"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	input.Comment = strings.TrimSpace(input.Comment)
	if (input.Status != "approved" && input.Status != "rejected") || utf8.RuneCountInString(input.Comment) > 2000 {
		writeError(w, http.StatusBadRequest, "choose approved or rejected with a review comment up to 2000 characters")
		return
	}
	var sample models.Sample
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := lockProductionOrder(tx, user, id); err != nil {
			return err
		}
		latest, err := latestOrderSample(tx, id)
		if err != nil {
			return err
		}
		if latest.ID != sampleID || latest.Status != "submitted" {
			return errSampleChanged
		}
		sample = latest
		return tx.Model(&sample).Updates(map[string]any{"status": input.Status, "review_comment": input.Comment}).Error
	})
	if err != nil {
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sample)
}

func writeSampleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "order or sample not found")
	case errors.Is(err, services.ErrProductionOrder), errors.Is(err, errSampleChanged):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage sample")
	}
}
