package handlers

import (
	"testing"
	"time"

	"factorymatch/internal/models"
)

func TestValidateRFQForPublish(t *testing.T) {
	now := time.Now()

	validRFQ := models.RFQ{
		Title:            "CNC Metal Parts",
		Process:          "CNC Machining",
		Material:         "Aluminium",
		Quantity:         100,
		Dimensions:       "10 x 5 cm",
		Tolerances:       "0.1 mm",
		DeliveryLocation: "Dhaka",
		Deadline:         now.Add(24 * time.Hour),
		Status:           models.RFQDraft,
	}

	tests := []struct {
		name   string
		modify func(*models.RFQ)
		want   string
	}{
		{
			name:   "Valid RFQ",
			modify: func(r *models.RFQ) {},
			want:   "",
		},
		{
			name:   "Missing title",
			modify: func(r *models.RFQ) { r.Title = "" },
			want:   "title is required",
		},
		{
			name:   "Missing process",
			modify: func(r *models.RFQ) { r.Process = "" },
			want:   "process is required",
		},
		{
			name:   "Missing material",
			modify: func(r *models.RFQ) { r.Material = "" },
			want:   "material is required",
		},
		{
			name:   "Invalid quantity",
			modify: func(r *models.RFQ) { r.Quantity = 0 },
			want:   "quantity must be greater than zero",
		},
		{
			name:   "Missing dimensions",
			modify: func(r *models.RFQ) { r.Dimensions = "" },
			want:   "dimensions are required",
		},
		{
			name: "Missing tolerances and instructions",
			modify: func(r *models.RFQ) {
				r.Tolerances = ""
				r.SpecialInstructions = ""
			},
			want: "tolerances or special instructions are required",
		},
		{
			name: "Valid special instructions",
			modify: func(r *models.RFQ) {
				r.Tolerances = ""
				r.SpecialInstructions = "Smooth surface finish"
			},
			want: "",
		},
		{
			name: "Missing delivery location",
			modify: func(r *models.RFQ) {
				r.DeliveryLocation = ""
			},
			want: "delivery location is required",
		},
		{
			name: "Expired deadline",
			modify: func(r *models.RFQ) {
				r.Deadline = now.Add(-24 * time.Hour)
			},
			want: "quotation deadline must be in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rfq := validRFQ
			tt.modify(&rfq)

			got := validateRFQForPublish(rfq, now)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
