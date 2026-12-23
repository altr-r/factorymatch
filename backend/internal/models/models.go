// Package models defines the database entities for FactoryMatch.
//
// One struct per feature area, following the functional requirements doc:
// C.1/C.2 (users, verification), Module 1 (profiles, capabilities, search,
// shortlist), Module 2 (RFQs), Module 3 (quotations, orders), Module 4
// (samples, milestones, inspections, deliveries).
package models

import "time"

// Role is the account type: buyer, manufacturer or administrator.
type Role string

const (
	RoleBuyer        Role = "buyer"
	RoleManufacturer Role = "manufacturer"
	RoleAdmin        Role = "admin"
)

// AccountStatus is the current status of an account.
type AccountStatus string

const (
	StatusActive    AccountStatus = "active"
	StatusPending   AccountStatus = "pending"
	StatusSuspended AccountStatus = "suspended"
)

// User is a C.1 account: buyers and manufacturers register themselves;
// admin accounts are created by FactoryMatch, never self-registered.
type User struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	Name         string        `json:"name"`
	Email        string        `gorm:"uniqueIndex" json:"email"`
	PasswordHash string        `json:"-"`
	Role         Role          `json:"role"`
	Status       AccountStatus `json:"status"`
	TokenVersion int           `gorm:"default:0" json:"-"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// PasswordResetToken stores only a hash of a one-time reset token.
type PasswordResetToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index" json:"user_id"`
	TokenHash string     `gorm:"uniqueIndex" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// OrganizationProfile is the 1.1 buyer organization profile.
type OrganizationProfile struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"uniqueIndex" json:"user_id"`
	BusinessName   string    `json:"business_name"`
	ContactPerson  string    `json:"contact_person"`
	ContactDetails string    `json:"contact_details"`
	District       string    `json:"district"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Workshop is the 1.2 manufacturer workshop profile. Verified is set by an
// admin (C.2); only verified workshops appear in search (1.4) and are
// eligible for RFQ invitations (2.3).
type Workshop struct {
	ID                 uint   `gorm:"primaryKey" json:"id"`
	UserID             uint   `gorm:"index" json:"user_id"`
	Name               string `json:"name"`
	Address            string `json:"address"`
	ContactDetails     string `json:"contact_details"`
	OperatingLocations string `json:"operating_locations"`
	Description        string `json:"description"`
	// Structured location from Nominatim geocoding of Address at save
	// time (1.2). All nullable: null coordinates mean "not geocoded"
	// (provider down or no match), distinct from a real 0,0.
	District   string     `json:"district"`
	Division   string     `json:"division"`
	Latitude   *float64   `json:"latitude"`
	Longitude  *float64   `json:"longitude"`
	GeocodedAt *time.Time `json:"geocoded_at"`
	Verified   bool       `json:"verified"`
	// VerificationStatus is the C.2 review state: pending, under-review,
	// correction-requested or approved. VerificationNote records the admin's
	// reason (e.g. why a correction was requested).
	VerificationStatus string       `json:"verification_status"`
	VerificationNote   string       `json:"verification_note"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
	VerifiedBy         *uint        `json:"verified_by"`
	VerifiedAt         *time.Time   `json:"verified_at"`
	Capabilities       []Capability `gorm:"foreignKey:WorkshopID;constraint:OnDelete:CASCADE;" json:"capabilities,omitempty"`
}

// WorkshopPhoto is a 1.2 photograph of previous work, stored as a private
// Cloudinary asset like a sample photo. The public ID never ships in JSON;
// handlers authorize each read and mint a short-lived signed URL.
type WorkshopPhoto struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	WorkshopID         uint      `gorm:"index" json:"workshop_id"`
	Caption            string    `json:"caption"`
	OriginalFilename   string    `gorm:"size:255" json:"original_filename"`
	ContentType        string    `gorm:"size:100" json:"content_type"`
	SizeBytes          int64     `json:"size_bytes"`
	UploadedByID       uint      `gorm:"index" json:"uploaded_by_id"`
	CloudinaryPublicID string    `gorm:"size:512;uniqueIndex" json:"-"`
	ResourceType       string    `gorm:"size:20" json:"resource_type"`
	DeliveryType       string    `gorm:"size:20" json:"delivery_type"`
	Format             string    `gorm:"size:10" json:"format"`
	CreatedAt          time.Time `json:"created_at"`
}

// Capability is one 1.3 catalogue entry: a supported process/material/
// machine combination with its dimensions, MOQ and lead time, stored
// structured (not free text) so it can drive search and matching.
type Capability struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	WorkshopID   uint      `gorm:"index" json:"workshop_id"`
	Process      string    `json:"process"`       // e.g. CNC machining, metal fabrication
	Material     string    `json:"material"`      // e.g. stainless steel, aluminium
	MachineType  string    `json:"machine_type"`  // e.g. 3-axis CNC mill
	MinDimension string    `json:"min_dimension"` // feasible dimensions, free-form but structured fields
	MaxDimension string    `json:"max_dimension"`
	MOQ          int       `json:"moq"` // minimum order quantity
	LeadTimeDays int       `json:"lead_time_days"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Shortlist is a 1.5 saved workshop on a buyer's personal shortlist.
type Shortlist struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	BuyerID    uint      `gorm:"uniqueIndex:idx_shortlist_buyer_workshop" json:"buyer_id"`
	WorkshopID uint      `gorm:"uniqueIndex:idx_shortlist_buyer_workshop" json:"workshop_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// RFQStatus tracks a 2.5 RFQ through its lifecycle.
type RFQStatus string

const (
	RFQDraft     RFQStatus = "draft"
	RFQOpen      RFQStatus = "open"
	RFQClosed    RFQStatus = "closed"
	RFQAwarded   RFQStatus = "awarded"
	RFQCancelled RFQStatus = "cancelled"
)

// RFQ is a 2.1 manufacturing request for quotation.
type RFQ struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	BuyerID             uint      `gorm:"index" json:"buyer_id"`
	Title               string    `json:"title"`
	Process             string    `json:"process"`
	Material            string    `json:"material"`
	Quantity            int       `json:"quantity"`
	Dimensions          string    `json:"dimensions"`
	Tolerances          string    `json:"tolerances"`
	SpecialInstructions string    `json:"special_instructions"`
	DeliveryLocation    string    `json:"delivery_location"`
	Deadline            time.Time `json:"deadline"`
	Status              RFQStatus `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// RFQDrawing is one revision of a named 2.2 technical drawing or
// specification file attached to an RFQ. Uploading the same DrawingKey again
// creates the next revision; previous rows and Cloudinary assets are retained.
type RFQDrawing struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	RFQID              uint      `gorm:"index;uniqueIndex:idx_rfq_drawing_revision" json:"rfq_id"`
	DrawingKey         string    `gorm:"size:80;uniqueIndex:idx_rfq_drawing_revision" json:"drawing_key"`
	Name               string    `gorm:"size:120" json:"name"`
	Revision           int       `gorm:"uniqueIndex:idx_rfq_drawing_revision" json:"revision"`
	Note               string    `gorm:"size:1000" json:"note"`
	OriginalFilename   string    `gorm:"size:255" json:"original_filename"`
	ContentType        string    `gorm:"size:100" json:"content_type"`
	SizeBytes          int64     `json:"size_bytes"`
	UploadedByID       uint      `gorm:"index" json:"uploaded_by_id"`
	CloudinaryPublicID string    `gorm:"size:512" json:"-"`
	ResourceType       string    `gorm:"size:20" json:"resource_type"`
	DeliveryType       string    `gorm:"size:20" json:"delivery_type"`
	Format             string    `gorm:"size:10" json:"format"`
	CreatedAt          time.Time `json:"created_at"`
}

// InvitationStatus is the 2.3 state of an RFQ invitation.
type InvitationStatus string

const (
	InvitePending  InvitationStatus = "pending"
	InviteAccepted InvitationStatus = "accepted"
	InviteDeclined InvitationStatus = "declined"
)

// RFQInvitation records a 2.3 invitation of a workshop to an RFQ.
type RFQInvitation struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	RFQID      uint             `gorm:"not null;uniqueIndex:idx_rfq_invitations_rfq_workshop,priority:1;index:idx_rfq_invitations_rfq_status,priority:1" json:"rfq_id"`
	WorkshopID uint             `gorm:"not null;uniqueIndex:idx_rfq_invitations_rfq_workshop,priority:2;index:idx_rfq_invitations_workshop_status,priority:1" json:"workshop_id"`
	Status     InvitationStatus `gorm:"not null;default:pending;check:chk_rfq_invitation_status,status IN ('pending','accepted','declined');index:idx_rfq_invitations_rfq_status,priority:2;index:idx_rfq_invitations_workshop_status,priority:2" json:"status"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	RFQ        RFQ              `gorm:"foreignKey:RFQID;constraint:OnDelete:RESTRICT;" json:"-"`
	Workshop   Workshop         `gorm:"foreignKey:WorkshopID;constraint:OnDelete:RESTRICT;" json:"-"`
}

// Clarification is one 2.4 message in an RFQ clarification thread.
type Clarification struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	RFQID        uint          `gorm:"index:idx_clarifications_rfq_invitation,priority:1" json:"rfq_id"`
	InvitationID *uint         `gorm:"index:idx_clarifications_rfq_invitation,priority:2;index:idx_clarifications_invitation_order,priority:1" json:"invitation_id,omitempty"`
	SenderID     uint          `json:"sender_id"`
	Message      string        `gorm:"type:text;not null" json:"message"`
	CreatedAt    time.Time     `gorm:"index:idx_clarifications_invitation_order,priority:2" json:"created_at"`
	Sender       User          `gorm:"foreignKey:SenderID;constraint:OnDelete:RESTRICT;" json:"-"`
	Invitation   RFQInvitation `gorm:"foreignKey:InvitationID;constraint:OnDelete:RESTRICT;" json:"-"`
}

// Quotation is a 3.1 manufacturer quotation against an open RFQ.
// Revisions (3.2) are new rows with a higher Version.
type Quotation struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RFQID        uint      `gorm:"index" json:"rfq_id"`
	WorkshopID   uint      `gorm:"index" json:"workshop_id"`
	Quantity     int       `json:"quantity"`
	PriceBDT     int64     `json:"price_bdt"` // total price in BDT (poisha? agree as a team; use BDT here)
	LeadTimeDays int       `json:"lead_time_days"`
	ValidUntil   time.Time `json:"valid_until"`
	Conditions   string    `json:"conditions"`
	Version      int       `json:"version"`
	Withdrawn    bool      `json:"withdrawn"`
	CreatedAt    time.Time `json:"created_at"`
}

// SupplierAward is the immutable 3.4 decision. An RFQ can have only one award.
// Order creation belongs to 3.5 and should reference this selected quotation.
type SupplierAward struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	RFQID       uint      `gorm:"not null;uniqueIndex" json:"rfq_id"`
	QuotationID uint      `gorm:"not null;index" json:"quotation_id"`
	WorkshopID  uint      `gorm:"not null;index" json:"workshop_id"`
	BuyerID     uint      `gorm:"not null;index" json:"buyer_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// ManufacturingOrder is a 3.5 order generated from an awarded quotation.
type ManufacturingOrder struct {
	ID                    uint       `gorm:"primaryKey" json:"id"`
	RFQID                 uint       `gorm:"index" json:"rfq_id"`
	QuotationID           uint       `json:"quotation_id"`
	BuyerID               uint       `gorm:"index" json:"buyer_id"`
	WorkshopID            uint       `gorm:"index" json:"workshop_id"`
	PriceBDT              int64      `json:"price_bdt"`
	Quantity              int        `json:"quantity"`
	SpecVersion           int        `json:"spec_version"`
	SpecificationSnapshot string     `gorm:"type:text" json:"specification_snapshot"`
	DeliveryRequirements  string     `json:"delivery_requirements"`
	AgreedDeliveryDate    *time.Time `gorm:"index" json:"agreed_delivery_date"`
	BuyerConfirmed        bool       `json:"buyer_confirmed"`
	WorkshopConfirmed     bool       `json:"workshop_confirmed"`
	SampleRequired        bool       `gorm:"not null;default:false" json:"sample_required"`
	Status                string     `json:"status"` // e.g. awaiting-confirmation, in-production, delivered
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// Sample is a 4.1 prototype/sample submission for buyer approval.
type Sample struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	OrderID       uint      `gorm:"index" json:"order_id"`
	PhotoURLs     string    `json:"photo_urls"` // comma-separated for now; split into a table if needed
	Measurements  string    `json:"measurements"`
	Notes         string    `json:"notes"`
	Status        string    `json:"status"` // submitted, approved, rejected
	ReviewComment string    `json:"review_comment"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SamplePhoto is one private Cloudinary photo attached to a 4.1 sample.
type SamplePhoto struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	SampleID           uint      `gorm:"index;not null" json:"sample_id"`
	OriginalFilename   string    `gorm:"size:255" json:"original_filename"`
	ContentType        string    `gorm:"size:100" json:"content_type"`
	SizeBytes          int64     `json:"size_bytes"`
	UploadedByID       uint      `gorm:"index" json:"uploaded_by_id"`
	CloudinaryPublicID string    `gorm:"size:512;uniqueIndex" json:"-"`
	ResourceType       string    `gorm:"size:20" json:"resource_type"`
	DeliveryType       string    `gorm:"size:20" json:"delivery_type"`
	Format             string    `gorm:"size:10" json:"format"`
	CreatedAt          time.Time `json:"created_at"`
}

// Milestone is a 4.2 planned production stage.
type Milestone struct {
	ID                     uint       `gorm:"primaryKey" json:"id"`
	OrderID                uint       `gorm:"index" json:"order_id"`
	Stage                  string     `json:"stage"` // e.g. material preparation, fabrication, finishing
	TargetDate             time.Time  `json:"target_date"`
	ActualDate             *time.Time `json:"actual_date"`
	Status                 string     `json:"status"` // planned, in-progress, done, overdue
	Evidence               string     `json:"evidence"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	RequiresSampleApproval bool       `gorm:"not null;default:false" json:"requires_sample_approval"`
}

// Inspection is a 4.3 quality inspection record.
type Inspection struct {
	ID          uint               `gorm:"primaryKey" json:"id"`
	OrderID     uint               `gorm:"index;not null" json:"order_id"`
	Order       ManufacturingOrder `gorm:"constraint:OnDelete:RESTRICT;" json:"-"`
	CreatedByID *uint              `gorm:"index" json:"created_by_id,omitempty"`
	Checklist   string             `gorm:"type:text;not null" json:"checklist"`
	Results     string             `gorm:"type:text;not null" json:"results"`
	PhotoURLs   string             `gorm:"type:text" json:"-"`
	IssueNotes  string             `gorm:"type:text" json:"issue_notes"`
	Status      string             `json:"-"`
	Resolution  string             `gorm:"type:text" json:"-"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// InspectionPhoto is a private 4.3 inspection photograph.
type InspectionPhoto struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	InspectionID       uint       `gorm:"index;not null" json:"inspection_id"`
	Inspection         Inspection `gorm:"constraint:OnDelete:RESTRICT;" json:"-"`
	OriginalFilename   string     `gorm:"size:255;not null" json:"original_filename"`
	ContentType        string     `gorm:"size:100;not null" json:"content_type"`
	SizeBytes          int64      `json:"size_bytes"`
	UploadedByID       uint       `gorm:"index;not null" json:"uploaded_by_id"`
	CloudinaryPublicID string     `gorm:"size:512;uniqueIndex;not null" json:"-"`
	ResourceType       string     `gorm:"size:20;not null" json:"-"`
	DeliveryType       string     `gorm:"size:20;not null" json:"-"`
	Format             string     `gorm:"size:10;not null" json:"format"`
	CreatedAt          time.Time  `json:"created_at"`
}

// QualityIssue is one issue recorded during an inspection.
type QualityIssue struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	InspectionID uint       `gorm:"index;not null" json:"inspection_id"`
	Inspection   Inspection `gorm:"constraint:OnDelete:RESTRICT;" json:"-"`
	Description  string     `gorm:"type:text;not null" json:"description"`
	Status       string     `gorm:"size:32;not null;index;check:chk_quality_issue_status,status IN ('open', 'under-review', 'resolved', 'closed')" json:"status"`
	OpenedByID   uint       `gorm:"index;not null" json:"opened_by_id"`
	Resolution   string     `gorm:"type:text" json:"resolution"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// QualityIssueEvent preserves every status transition and its documentation.
type QualityIssueEvent struct {
	ID             uint         `gorm:"primaryKey" json:"id"`
	QualityIssueID uint         `gorm:"index;not null" json:"quality_issue_id"`
	QualityIssue   QualityIssue `gorm:"constraint:OnDelete:RESTRICT;" json:"-"`
	ActorID        uint         `gorm:"index;not null" json:"actor_id"`
	Action         string       `gorm:"size:32;not null" json:"action"`
	FromStatus     string       `gorm:"size:32" json:"from_status,omitempty"`
	ToStatus       string       `gorm:"size:32;not null;check:chk_quality_issue_event_status,to_status IN ('open', 'under-review', 'resolved', 'closed')" json:"to_status"`
	Comment        string       `gorm:"type:text" json:"comment"`
	CreatedAt      time.Time    `json:"created_at"`
}

// Delivery is a 4.4 dispatch / acceptance record.
type Delivery struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	OrderID          uint       `gorm:"index;not null" json:"order_id"`
	CreatedByID      uint       `gorm:"index;not null" json:"created_by_id"`
	DispatchDate     time.Time  `json:"dispatch_date"`
	DeliveredQty     int        `gorm:"not null" json:"delivered_quantity"`
	Reference        string     `gorm:"size:255;not null" json:"delivery_reference"`
	Acceptance       string     `gorm:"size:32" json:"acceptance"` // full, partial, issue
	AcceptedQty      int        `gorm:"not null;default:0" json:"accepted_quantity"`
	OutstandingQty   int        `gorm:"not null;default:0" json:"outstanding_quantity"`
	Invoice          string     `gorm:"size:100;uniqueIndex" json:"invoice"`
	ConsignmentID    *uint64    `gorm:"uniqueIndex" json:"consignment_id"`
	TrackingCode     string     `gorm:"size:100" json:"tracking_code"`
	CourierStatus    string     `gorm:"size:64" json:"courier_status"`
	TrackingMessage  string     `gorm:"type:text" json:"tracking_message"`
	CourierUpdatedAt *time.Time `json:"courier_updated_at"`
	BookingState     string     `gorm:"size:32;not null;default:pending" json:"booking_state"`
	RecipientName    string     `gorm:"size:100" json:"-"`
	RecipientPhone   string     `gorm:"size:40" json:"-"`
	RecipientAddress string     `gorm:"size:490" json:"-"`
	IssueNotes       string     `gorm:"type:text" json:"issue_notes,omitempty"`
	AcceptedAt       *time.Time `json:"accepted_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DeliveryAcceptance preserves every buyer acceptance or issue action.
type DeliveryAcceptance struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	DeliveryID  uint      `gorm:"index;not null" json:"delivery_id"`
	OrderID     uint      `gorm:"index;not null" json:"order_id"`
	BuyerID     uint      `gorm:"index;not null" json:"buyer_id"`
	Acceptance  string    `gorm:"size:32;not null" json:"acceptance"`
	AcceptedQty int       `gorm:"not null;default:0" json:"accepted_quantity"`
	IssueNotes  string    `gorm:"type:text" json:"issue_notes"`
	CreatedAt   time.Time `json:"created_at"`
}

// DeliveryWebhookEvent records an idempotency key for a processed webhook.
type DeliveryWebhookEvent struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	IdempotencyKey string    `gorm:"size:255;uniqueIndex;not null" json:"-"`
	EventType      string    `gorm:"size:64" json:"-"`
	Payload        string    `gorm:"type:text" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}
