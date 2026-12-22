package handlers

import (
	"net/http"
	"strconv"

	"factorymatch/internal/models"

	"gorm.io/gorm"
)

// Shared order access for 3.5, 4.1, 4.2 and 4.5: who may see an order and
// how its id is parsed. Names kept from production_milestones.go, where
// these helpers originally lived.

func productionUser(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	user, ok := currentUser(w, r)
	if !ok {
		return user, false
	}
	if user.Status != models.StatusActive || (user.Role != models.RoleBuyer && user.Role != models.RoleManufacturer) {
		writeError(w, http.StatusForbidden, "active order participant required")
		return user, false
	}
	return user, true
}

func productionOrderScope(database *gorm.DB, user models.User) *gorm.DB {
	q := database.Model(&models.ManufacturingOrder{})
	if user.Role == models.RoleBuyer {
		return q.Where("manufacturing_orders.buyer_id = ?", user.ID)
	}
	return q.Where("EXISTS (SELECT 1 FROM workshops WHERE workshops.id = manufacturing_orders.workshop_id AND workshops.user_id = ?)", user.ID)
}

func productionID(w http.ResponseWriter, r *http.Request, key string) (uint, bool) {
	n, err := strconv.ParseUint(r.PathValue(key), 10, strconv.IntSize)
	if err != nil || n == 0 {
		writeError(w, http.StatusBadRequest, "invalid "+key)
		return 0, false
	}
	return uint(n), true
}
