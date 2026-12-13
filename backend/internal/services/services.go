package services

import (
	"errors"
	"strings"
	"time"

	"factorymatch/internal/models"

	"gorm.io/gorm"
)

// WorkshopSearchFilters contains the supported search filters.
type WorkshopSearchFilters struct {
	Process  string `json:"process"`
	Material string `json:"material"`
	District string `json:"district"`
	Keyword  string `json:"keyword"`
}

// WorkshopSearchResult is the public workshop shape returned by search.
type WorkshopSearchResult struct {
	ID                 uint                `json:"id"`
	Name               string              `json:"name"`
	Address            string              `json:"address"`
	ContactDetails     string              `json:"contact_details"`
	OperatingLocations string              `json:"operating_locations"`
	Description        string              `json:"description"`
	Verified           bool                `json:"verified"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	Capabilities       []models.Capability `json:"capabilities"`
}

// SearchWorkshops searches approved workshops using the supplied filters.
func SearchWorkshops(
	db *gorm.DB,
	filters WorkshopSearchFilters,
) ([]WorkshopSearchResult, error) {

	if db == nil {
		return nil, errors.New("database not configured")
	}

	process := strings.ToLower(strings.TrimSpace(filters.Process))
	material := strings.ToLower(strings.TrimSpace(filters.Material))

	query := db.Model(&models.Workshop{}).
		Joins("JOIN users ON users.id = workshops.user_id").
		Where("workshops.verified = ?", true).
		Where("workshops.verification_status = ?", "approved").
		Where("users.role = ?", models.RoleManufacturer).
		Where("users.status = ?", models.StatusActive)

	// Filter by manufacturing process (exact, case-insensitive).
	if process != "" || material != "" {
		conditions := []string{
			"capabilities.workshop_id = workshops.id",
		}
		args := []interface{}{}

		if process != "" {
			conditions = append(conditions,
				"LOWER(capabilities.process) = ?")
			args = append(args, process)
		}

		if material != "" {
			conditions = append(conditions,
				"LOWER(capabilities.material) = ?")
			args = append(args, material)
		}

		query = query.Where(
			"EXISTS (SELECT 1 FROM capabilities WHERE "+
				strings.Join(conditions, " AND ")+")",
			args...,
		)
	}

	// Filter by district using existing location fields.
	if district := strings.TrimSpace(filters.District); district != "" {
		pattern := "%" + escapeLike(strings.ToLower(district)) + "%"

		query = query.Where(`
			(
				LOWER(workshops.address) LIKE ? ESCAPE '\'
				OR LOWER(workshops.operating_locations) LIKE ? ESCAPE '\'
			)
		`, pattern, pattern)
	}

	// Search workshop profiles and manufacturing capabilities.
	if keyword := strings.TrimSpace(filters.Keyword); keyword != "" {
		pattern := "%" + escapeLike(strings.ToLower(keyword)) + "%"

		query = query.Where(`
			(
				LOWER(workshops.name) LIKE ? ESCAPE '\'
				OR LOWER(workshops.description) LIKE ? ESCAPE '\'
				OR LOWER(workshops.address) LIKE ? ESCAPE '\'
				OR LOWER(workshops.operating_locations) LIKE ? ESCAPE '\'
				OR EXISTS (
					SELECT 1
					FROM capabilities
					WHERE capabilities.workshop_id = workshops.id
					AND (
						LOWER(capabilities.process) LIKE ? ESCAPE '\'
						OR LOWER(capabilities.material) LIKE ? ESCAPE '\'
						OR LOWER(capabilities.machine_type) LIKE ? ESCAPE '\'
					)
				)
			)
		`,
			pattern, pattern, pattern, pattern,
			pattern, pattern, pattern,
		)
	}

	// Retrieve matching verified workshops.
	var workshops []models.Workshop

	if err := query.
		Order("workshops.name ASC").
		Find(&workshops).Error; err != nil {
		return nil, err
	}

	results := make([]WorkshopSearchResult, 0, len(workshops))

	if len(workshops) == 0 {
		return results, nil
	}

	// Collect workshop IDs.
	ids := make([]uint, 0, len(workshops))

	for _, workshop := range workshops {
		ids = append(ids, workshop.ID)
	}

	// Retrieve only capabilities matching the applied filters.
	capabilityQuery := db.Where("workshop_id IN ?", ids)

	if process != "" {
		capabilityQuery = capabilityQuery.Where(
			"LOWER(process) = ?", process,
		)
	}

	if material != "" {
		capabilityQuery = capabilityQuery.Where(
			"LOWER(material) = ?", material,
		)
	}

	var capabilities []models.Capability

	if err := capabilityQuery.
		Order("process ASC").
		Find(&capabilities).Error; err != nil {
		return nil, err
	}

	// Group capabilities by workshop.
	capabilityMap := make(map[uint][]models.Capability)

	for _, capability := range capabilities {
		capabilityMap[capability.WorkshopID] = append(
			capabilityMap[capability.WorkshopID],
			capability,
		)
	}

	// Assemble the final search response.
	for _, workshop := range workshops {
		workshopCapabilities := capabilityMap[workshop.ID]

		if workshopCapabilities == nil {
			workshopCapabilities = []models.Capability{}
		}

		results = append(results, WorkshopSearchResult{
			ID:                 workshop.ID,
			Name:               workshop.Name,
			Address:            workshop.Address,
			ContactDetails:     workshop.ContactDetails,
			OperatingLocations: workshop.OperatingLocations,
			Description:        workshop.Description,
			Verified:           workshop.Verified,
			CreatedAt:          workshop.CreatedAt,
			UpdatedAt:          workshop.UpdatedAt,
			Capabilities:       workshopCapabilities,
		})
	}

	return results, nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
