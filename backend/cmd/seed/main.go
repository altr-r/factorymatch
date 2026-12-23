// Command seed creates idempotent local demo data for FactoryMatch.
// It refuses to run unless DEMO_SEED=true and DEMO_SEED_PASSWORD is set.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"factorymatch/internal/config"
	"factorymatch/internal/db"
	"factorymatch/internal/models"
)

type workshopSeed struct {
	OwnerName, OwnerEmail, Name, Address, Contact, Areas, Description string
	// District/Division/Latitude/Longitude are pre-set demo coordinates
	// matching Address (seed bypasses the 1.2 handler, so no Nominatim
	// call happens here). Live geocoding proof is editing an address.
	District, Division string
	Latitude, Longitude float64
	Capabilities []models.Capability
}

func main() {
	cfg := config.Load()
	if strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_SEED"))) != "true" {
		log.Fatal("refusing to seed: set DEMO_SEED=true for local demo data")
	}
	password := os.Getenv("DEMO_SEED_PASSWORD")
	if len(password) < 8 {
		log.Fatal("refusing to seed: DEMO_SEED_PASSWORD must be at least 8 characters")
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	database, err := db.Open(cfg.DatabaseURL)
	if err != nil { log.Fatal(err) }
	if err := db.Migrate(database); err != nil { log.Fatal(err) }
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil { log.Fatal(err) }
	now := time.Now().UTC()
	err = database.Transaction(func(tx *gorm.DB) error {
		admin, err := upsertUser(tx, "FactoryMatch Demo Admin", "admin@factorymatch.local", string(hash), models.RoleAdmin)
		if err != nil { return err }
		buyer, err := upsertUser(tx, "Demo Buyer", "buyer@factorymatch.local", string(hash), models.RoleBuyer)
		if err != nil { return err }
		if err := upsertOrganization(tx, buyer.ID); err != nil { return err }
		seeds := []workshopSeed{
			{"Demo Manufacturer", "manufacturer@factorymatch.local", "Precision Works Ltd.", "Gazipur, Dhaka", "01700000001 · orders@precisionworks.local", "Dhaka, Gazipur, Narayanganj", "CNC machining and sheet-metal fabrication for enclosures, brackets, and production fixtures.", "Gazipur District", "Dhaka Division", 23.9999, 90.4203, []models.Capability{
				{Process: "CNC machining", Material: "Aluminium", MachineType: "3-axis CNC mill", MinDimension: "10 x 10 x 10 mm", MaxDimension: "600 x 400 x 200 mm", MOQ: 10, LeadTimeDays: 7},
				{Process: "Sheet metal fabrication", Material: "Stainless steel", MachineType: "CNC press brake", MinDimension: "50 x 50 x 1 mm", MaxDimension: "1500 x 1000 x 6 mm", MOQ: 25, LeadTimeDays: 10},
			}},
			{"Demo Manufacturer Two", "manufacturer2@factorymatch.local", "Dhaka Metalcraft", "Tongi, Gazipur", "01700000002 · hello@dhakametalcraft.local", "Dhaka, Gazipur", "Precision aluminium and mild-steel components for machinery and electronics assemblies.", "Gazipur District", "Dhaka Division", 23.8914, 90.4016, []models.Capability{
				{Process: "CNC machining", Material: "Aluminium", MachineType: "4-axis CNC mill", MinDimension: "5 x 5 x 5 mm", MaxDimension: "800 x 500 x 300 mm", MOQ: 5, LeadTimeDays: 5},
				{Process: "Laser cutting", Material: "Mild steel", MachineType: "Fiber laser cutter", MinDimension: "20 x 20 x 1 mm", MaxDimension: "3000 x 1500 x 12 mm", MOQ: 20, LeadTimeDays: 6},
			}},
			{"Demo Manufacturer Three", "manufacturer3@factorymatch.local", "Chattogram Plastics", "Patenga, Chattogram", "01700000003 · sales@chattogramplastics.local", "Chattogram, Dhaka", "Injection-moulded ABS and polypropylene parts for consumer and industrial products.", "Chattogram District", "Chattogram Division", 22.2386, 91.8032, []models.Capability{
				{Process: "Injection moulding", Material: "ABS", MachineType: "180-ton injection moulding machine", MinDimension: "10 x 10 x 2 mm", MaxDimension: "400 x 300 x 150 mm", MOQ: 500, LeadTimeDays: 14},
			}},
		}
		for _, seed := range seeds {
			owner, err := upsertUser(tx, seed.OwnerName, seed.OwnerEmail, string(hash), models.RoleManufacturer)
			if err != nil { return err }
			workshop, err := upsertWorkshop(tx, owner.ID, admin.ID, now, seed)
			if err != nil { return err }
			for _, capability := range seed.Capabilities {
				capability.WorkshopID = workshop.ID
				if err := upsertCapability(tx, capability); err != nil { return err }
			}
		}
		return upsertRFQ(tx, buyer.ID, now.Add(14*24*time.Hour))
	})
	if err != nil { log.Fatal(err) }
	fmt.Println("Demo data ready")
	fmt.Println("Admin: admin@factorymatch.local")
	fmt.Println("Buyer: buyer@factorymatch.local")
	fmt.Println("Manufacturers: manufacturer@factorymatch.local, manufacturer2@factorymatch.local, manufacturer3@factorymatch.local")
	fmt.Println("Password: value of DEMO_SEED_PASSWORD")
}

func upsertUser(tx *gorm.DB, name, email, hash string, role models.Role) (models.User, error) {
	var user models.User
	err := tx.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user = models.User{Name: name, Email: email, PasswordHash: hash, Role: role, Status: models.StatusActive}
		return user, tx.Create(&user).Error
	}
	if err != nil { return user, err }
	return user, tx.Model(&user).Updates(map[string]any{"name": name, "password_hash": hash, "role": role, "status": models.StatusActive}).Error
}

func upsertOrganization(tx *gorm.DB, buyerID uint) error {
	profile := models.OrganizationProfile{UserID: buyerID, BusinessName: "Demo Manufacturing Buyer", ContactPerson: "Demo Buyer", ContactDetails: "01700000000 · buyer@factorymatch.local", District: "Dhaka", Description: "Demo buyer organization for FactoryMatch sourcing workflows."}
	var existing models.OrganizationProfile
	err := tx.Where("user_id = ?", buyerID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) { return tx.Create(&profile).Error }
	if err != nil { return err }
	profile.ID = existing.ID
	return tx.Save(&profile).Error
}

func upsertWorkshop(tx *gorm.DB, ownerID, adminID uint, now time.Time, seed workshopSeed) (models.Workshop, error) {
	var workshop models.Workshop
	err := tx.Where("user_id = ?", ownerID).Order("id").First(&workshop).Error
	values := map[string]any{"name": seed.Name, "address": seed.Address, "district": seed.District, "division": seed.Division, "latitude": seed.Latitude, "longitude": seed.Longitude, "geocoded_at": now, "contact_details": seed.Contact, "operating_locations": seed.Areas, "description": seed.Description, "verified": true, "verification_status": "approved", "verification_note": "Approved demo workshop.", "verified_by": adminID, "verified_at": now}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		workshop = models.Workshop{UserID: ownerID, Name: seed.Name, Address: seed.Address, District: seed.District, Division: seed.Division, Latitude: &seed.Latitude, Longitude: &seed.Longitude, GeocodedAt: &now, ContactDetails: seed.Contact, OperatingLocations: seed.Areas, Description: seed.Description, Verified: true, VerificationStatus: "approved", VerificationNote: "Approved demo workshop.", VerifiedBy: &adminID, VerifiedAt: &now}
		return workshop, tx.Create(&workshop).Error
	}
	if err != nil { return workshop, err }
	return workshop, tx.Model(&workshop).Updates(values).Error
}

func upsertCapability(tx *gorm.DB, capability models.Capability) error {
	var existing models.Capability
	err := tx.Where("workshop_id = ? AND process = ? AND material = ?", capability.WorkshopID, capability.Process, capability.Material).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) { return tx.Create(&capability).Error }
	if err != nil { return err }
	capability.ID = existing.ID
	capability.CreatedAt = existing.CreatedAt
	return tx.Save(&capability).Error
}

func upsertRFQ(tx *gorm.DB, buyerID uint, deadline time.Time) error {
	title := "Demo RFQ: CNC aluminium enclosure"
	var rfq models.RFQ
	err := tx.Where("buyer_id = ? AND title = ?", buyerID, title).First(&rfq).Error
	values := models.RFQ{BuyerID: buyerID, Title: title, Process: "CNC machining", Material: "Aluminium", Quantity: 50, Dimensions: "120 x 80 x 25 mm", Tolerances: "±0.1 mm on mounting holes", SpecialInstructions: "Bead-blasted finish; deburr all edges.", DeliveryLocation: "Dhaka", Deadline: deadline, Status: models.RFQOpen}
	if errors.Is(err, gorm.ErrRecordNotFound) { return tx.Create(&values).Error }
	if err != nil { return err }
	values.ID = rfq.ID
	values.CreatedAt = rfq.CreatedAt
	return tx.Save(&values).Error
}
