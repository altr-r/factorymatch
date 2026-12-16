package db

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"factorymatch/internal/models"
)

func Open(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, nil
	}
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.PasswordResetToken{},
		&models.OrganizationProfile{},
		&models.Workshop{},
		&models.WorkshopPhoto{},
		&models.Capability{},
		&models.Shortlist{},
		&models.RFQ{},
		&models.RFQDrawing{},
		&models.RFQInvitation{},
		&models.Clarification{},
		&models.Quotation{},
		&models.SupplierAward{},
		&models.ManufacturingOrder{},
		&models.Sample{},
		&models.SamplePhoto{},
		&models.Milestone{},
		&models.Inspection{},
		&models.Delivery{},
	)
}

// BootstrapInitialAdmin promotes the configured user only when no admin exists.
// It is safe to run on every startup: once an admin exists, it does nothing.
func BootstrapInitialAdmin(database *gorm.DB, email string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false, nil
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return false, fmt.Errorf("invalid INITIAL_ADMIN_EMAIL")
	}

	promoted := false
	err = database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", 471001).Error; err != nil {
			return err
		}

		var adminCount int64
		if err := tx.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&adminCount).Error; err != nil {
			return err
		}
		if adminCount > 0 {
			return nil
		}

		var user models.User
		if err := tx.Where("email = ?", email).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		if err := tx.Model(&user).Updates(map[string]any{
			"role":   models.RoleAdmin,
			"status": models.StatusActive,
		}).Error; err != nil {
			return err
		}
		promoted = true
		return nil
	})
	return promoted, err
}
