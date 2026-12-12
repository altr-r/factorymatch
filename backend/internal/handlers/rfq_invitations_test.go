package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"factorymatch/internal/auth"
	"factorymatch/internal/config"
	"factorymatch/internal/db"
	"factorymatch/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openRFQInvitationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("could not connect to test database: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		t.Fatalf("could not migrate test database: %v", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("could not access SQL database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return database
}

func TestRFQInvitationMatchingAndWorkflow(t *testing.T) {
	database := openRFQInvitationTestDB(t)
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("could not begin transaction: %v", tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback().Error })

	buyer := models.User{Name: "Invitation Buyer", Email: "invite-buyer-test@example.test", Role: models.RoleBuyer, Status: models.StatusActive}
	otherBuyer := models.User{Name: "Other Buyer", Email: "invite-other-buyer-test@example.test", Role: models.RoleBuyer, Status: models.StatusActive}
	manufacturerA := models.User{Name: "Manufacturer A", Email: "invite-manufacturer-a-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	manufacturerB := models.User{Name: "Manufacturer B", Email: "invite-manufacturer-b-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	manufacturerC := models.User{Name: "Manufacturer C", Email: "invite-manufacturer-c-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	suspendedManufacturer := models.User{Name: "Suspended Manufacturer", Email: "invite-suspended-test@example.test", Role: models.RoleManufacturer, Status: models.StatusSuspended}
	for _, user := range []*models.User{&buyer, &otherBuyer, &manufacturerA, &manufacturerB, &manufacturerC, &suspendedManufacturer} {
		if err := tx.Create(user).Error; err != nil {
			t.Fatalf("could not create test user: %v", err)
		}
	}

	workshops := []models.Workshop{
		{UserID: manufacturerA.ID, Name: "Dhaka CNC", Address: "Dhaka", OperatingLocations: "Dhaka, Gazipur", Verified: true, VerificationStatus: "approved", VerificationNote: "internal admin note"},
		{UserID: manufacturerB.ID, Name: "Chattogram CNC", Address: "Chattogram", OperatingLocations: "Chattogram", Verified: true, VerificationStatus: "approved"},
		{UserID: manufacturerB.ID, Name: "Pending CNC", Address: "Dhaka", OperatingLocations: "Dhaka", Verified: false, VerificationStatus: "pending"},
		{UserID: manufacturerA.ID, Name: "Split Capability", Address: "Dhaka", OperatingLocations: "Dhaka", Verified: true, VerificationStatus: "approved"},
		{UserID: manufacturerA.ID, Name: "Wrong Material", Address: "Dhaka", OperatingLocations: "Dhaka", Verified: true, VerificationStatus: "approved"},
		{UserID: manufacturerC.ID, Name: "Approval Loss CNC", Address: "Dhaka", OperatingLocations: "Dhaka", Verified: true, VerificationStatus: "approved"},
		{UserID: suspendedManufacturer.ID, Name: "Suspended CNC", Address: "Dhaka", OperatingLocations: "Dhaka", Verified: true, VerificationStatus: "approved"},
	}
	for i := range workshops {
		if err := tx.Create(&workshops[i]).Error; err != nil {
			t.Fatalf("could not create test workshop: %v", err)
		}
	}

	capabilities := []models.Capability{
		{WorkshopID: workshops[0].ID, Process: "CNC machining", Material: "Aluminium", MachineType: "3-axis mill"},
		{WorkshopID: workshops[1].ID, Process: "CNC machining", Material: "Aluminium", MachineType: "5-axis mill"},
		{WorkshopID: workshops[2].ID, Process: "CNC machining", Material: "Aluminium", MachineType: "Mill"},
		{WorkshopID: workshops[3].ID, Process: "CNC machining", Material: "Steel", MachineType: "Mill"},
		{WorkshopID: workshops[3].ID, Process: "Laser cutting", Material: "Aluminium", MachineType: "Laser"},
		{WorkshopID: workshops[4].ID, Process: "CNC machining", Material: "Steel", MachineType: "Mill"},
		{WorkshopID: workshops[5].ID, Process: "CNC machining", Material: "Aluminium", MachineType: "Mill"},
		{WorkshopID: workshops[6].ID, Process: "CNC machining", Material: "Aluminium", MachineType: "Mill"},
	}
	for i := range capabilities {
		if err := tx.Create(&capabilities[i]).Error; err != nil {
			t.Fatalf("could not create test capability: %v", err)
		}
	}

	rfq := models.RFQ{
		BuyerID: buyer.ID, Title: "CNC aluminium brackets",
		Process: "CNC machining", Material: "Aluminium", Quantity: 50,
		Dimensions: "10 x 10 x 5 cm", Tolerances: "+/- 0.1 mm", SpecialInstructions: "Deburr edges", DeliveryLocation: "Dhaka",
		Deadline: time.Now().Add(24 * time.Hour), Status: models.RFQOpen,
	}
	if err := tx.Create(&rfq).Error; err != nil {
		t.Fatalf("could not create RFQ: %v", err)
	}

	const secret = "rfq-invitation-test-secret"
	tokenFor := func(user models.User) string {
		t.Helper()
		token, err := auth.Issue(user.ID, string(user.Role), secret)
		if err != nil {
			t.Fatalf("could not issue test token: %v", err)
		}
		return token
	}
	buyerToken := tokenFor(buyer)
	otherBuyerToken := tokenFor(otherBuyer)
	manufacturerAToken := tokenFor(manufacturerA)
	manufacturerBToken := tokenFor(manufacturerB)
	manufacturerCToken := tokenFor(manufacturerC)

	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})
	request := func(method, path, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var payload bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&payload).Encode(body); err != nil {
				t.Fatalf("could not encode request: %v", err)
			}
		}
		req := httptest.NewRequest(method, path, &payload)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}

	rfqPath := "/api/buyer/rfqs/" + uintString(rfq.ID)
	matchesPath := rfqPath + "/matches"
	if got := request(http.MethodGet, matchesPath, "", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated matches status = %d, want 401", got)
	}
	if got := request(http.MethodGet, matchesPath, otherBuyerToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("other buyer matches status = %d, want 404", got)
	}

	var dhakaMatches rfqMatchResponse
	dhakaResponse := request(http.MethodGet, matchesPath+"?district=Dhaka", buyerToken, nil)
	if dhakaResponse.Code != http.StatusOK {
		t.Fatalf("Dhaka matches status = %d, body %s", dhakaResponse.Code, dhakaResponse.Body.String())
	}
	if err := json.Unmarshal(dhakaResponse.Body.Bytes(), &dhakaMatches); err != nil {
		t.Fatalf("could not decode Dhaka matches: %v", err)
	}
	if len(dhakaMatches.Workshops) != 2 {
		t.Fatalf("Dhaka matching included unsuitable workshops: %+v", dhakaMatches.Workshops)
	}
	for _, forbidden := range []string{"verification_note", "verified_by", "verified_at", "user_id", "contact_details", "internal admin note"} {
		if strings.Contains(dhakaResponse.Body.String(), forbidden) {
			t.Fatalf("match response exposed %q: %s", forbidden, dhakaResponse.Body.String())
		}
	}
	if !dhakaMatches.CanInvite {
		t.Fatal("open RFQ before its deadline was not marked inviteable")
	}

	var allMatches rfqMatchResponse
	allResponse := request(http.MethodGet, matchesPath, buyerToken, nil)
	if allResponse.Code != http.StatusOK || json.Unmarshal(allResponse.Body.Bytes(), &allMatches) != nil {
		t.Fatalf("all matches failed: %d %s", allResponse.Code, allResponse.Body.String())
	}
	if len(allMatches.Workshops) != 3 {
		t.Fatalf("expected the three approved active-owner workshops matching the same process/material, got %d", len(allMatches.Workshops))
	}

	invitationsPath := rfqPath + "/invitations"
	invalidInvites := invitationCreateRequest{WorkshopIDs: []uint{workshops[2].ID}}
	if got := request(http.MethodPost, invitationsPath, buyerToken, invalidInvites).Code; got != http.StatusBadRequest {
		t.Fatalf("unapproved workshop invite status = %d, want 400", got)
	}
	invalidInvites.WorkshopIDs = []uint{workshops[3].ID}
	if got := request(http.MethodPost, invitationsPath, buyerToken, invalidInvites).Code; got != http.StatusBadRequest {
		t.Fatalf("split process/material invite status = %d, want 400", got)
	}

	invalidInvites.WorkshopIDs = []uint{workshops[6].ID}
	if got := request(http.MethodPost, invitationsPath, buyerToken, invalidInvites).Code; got != http.StatusBadRequest {
		t.Fatalf("suspended owner invite status = %d, want 400", got)
	}

	createRequest := invitationCreateRequest{WorkshopIDs: []uint{workshops[0].ID, workshops[1].ID, workshops[5].ID}}
	createdResponse := request(http.MethodPost, invitationsPath, buyerToken, createRequest)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("create invitations status = %d, body %s", createdResponse.Code, createdResponse.Body.String())
	}
	var created []buyerInvitationResponse
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("could not decode created invitations: %v", err)
	}
	if len(created) != 3 {
		t.Fatalf("created %d invitations, want 3", len(created))
	}
	invitationIDs := make(map[uint]uint, len(created))
	for _, invitation := range created {
		if invitation.Status != models.InvitePending || invitation.WorkshopName == "" {
			t.Fatalf("new invitation has invalid status or missing workshop: %+v", invitation)
		}
		invitationIDs[invitation.WorkshopID] = invitation.ID
	}

	if got := request(http.MethodPost, invitationsPath, buyerToken, createRequest).Code; got != http.StatusConflict {
		t.Fatalf("duplicate invitation status = %d, want 409", got)
	}
	duplicateRequest := invitationCreateRequest{WorkshopIDs: []uint{workshops[0].ID, workshops[0].ID}}
	if got := request(http.MethodPost, invitationsPath, buyerToken, duplicateRequest).Code; got != http.StatusBadRequest {
		t.Fatalf("duplicate IDs in request status = %d, want 400", got)
	}

	if got := request(http.MethodGet, invitationsPath, otherBuyerToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("other buyer invitation list status = %d, want 404", got)
	}
	if got := request(http.MethodGet, invitationsPath, buyerToken, nil).Code; got != http.StatusOK {
		t.Fatalf("buyer invitation list status = %d, want 200", got)
	}

	var manufacturerAInvites []manufacturerInvitationResponse
	inboxA := request(http.MethodGet, "/api/manufacturer/invitations", manufacturerAToken, nil)
	if inboxA.Code != http.StatusOK || json.Unmarshal(inboxA.Body.Bytes(), &manufacturerAInvites) != nil {
		t.Fatalf("manufacturer A inbox failed: %d %s", inboxA.Code, inboxA.Body.String())
	}
	if len(manufacturerAInvites) != 1 || manufacturerAInvites[0].WorkshopID != workshops[0].ID ||
		manufacturerAInvites[0].RFQ.Title != rfq.Title || manufacturerAInvites[0].RFQ.Tolerances != rfq.Tolerances || manufacturerAInvites[0].RFQ.SpecialInstructions != rfq.SpecialInstructions || !manufacturerAInvites[0].CanRespond {
		t.Fatalf("manufacturer A received incorrect invitation data: %+v", manufacturerAInvites)
	}
	var manufacturerBInvites []manufacturerInvitationResponse
	inboxB := request(http.MethodGet, "/api/manufacturer/invitations", manufacturerBToken, nil)
	if inboxB.Code != http.StatusOK || json.Unmarshal(inboxB.Body.Bytes(), &manufacturerBInvites) != nil {
		t.Fatalf("manufacturer B inbox failed: %d %s", inboxB.Code, inboxB.Body.String())
	}
	if len(manufacturerBInvites) != 1 || manufacturerBInvites[0].WorkshopID != workshops[1].ID {
		t.Fatalf("manufacturer B received another workshop's invitations: %+v", manufacturerBInvites)
	}

	firstID := invitationIDs[workshops[0].ID]
	secondID := invitationIDs[workshops[1].ID]
	firstPath := "/api/manufacturer/invitations/" + uintString(firstID)
	secondPath := "/api/manufacturer/invitations/" + uintString(secondID)
	if got := request(http.MethodPatch, firstPath, "", invitationStatusRequest{Status: models.InviteAccepted}).Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated response status = %d, want 401", got)
	}
	if got := request(http.MethodPatch, firstPath, buyerToken, invitationStatusRequest{Status: models.InviteAccepted}).Code; got != http.StatusForbidden {
		t.Fatalf("buyer response status = %d, want 403", got)
	}
	if got := request(http.MethodPatch, firstPath, manufacturerBToken, invitationStatusRequest{Status: models.InviteAccepted}).Code; got != http.StatusNotFound {
		t.Fatalf("non-owner response status = %d, want 404", got)
	}
	accepted := request(http.MethodPatch, firstPath, manufacturerAToken, invitationStatusRequest{Status: models.InviteAccepted})
	if accepted.Code != http.StatusOK {
		t.Fatalf("accept status = %d, body %s", accepted.Code, accepted.Body.String())
	}
	if got := request(http.MethodPatch, firstPath, manufacturerAToken, invitationStatusRequest{Status: models.InviteAccepted}).Code; got != http.StatusOK {
		t.Fatalf("idempotent accept status = %d, want 200", got)
	}
	if got := request(http.MethodPatch, firstPath, manufacturerAToken, invitationStatusRequest{Status: models.InviteDeclined}).Code; got != http.StatusConflict {
		t.Fatalf("accepted-to-declined transition status = %d, want 409", got)
	}
	if got := request(http.MethodPatch, secondPath, manufacturerBToken, invitationStatusRequest{Status: models.InviteDeclined}).Code; got != http.StatusOK {
		t.Fatalf("decline status = %d, want 200", got)
	}
	thirdID := invitationIDs[workshops[5].ID]
	thirdPath := "/api/manufacturer/invitations/" + uintString(thirdID)
	if err := tx.Model(&models.Workshop{}).Where("id = ?", workshops[5].ID).
		Updates(map[string]any{"verified": false, "verification_status": "correction-requested"}).Error; err != nil {
		t.Fatalf("could not revoke workshop approval: %v", err)
	}
	if got := request(http.MethodPatch, thirdPath, manufacturerCToken, invitationStatusRequest{Status: models.InviteAccepted}).Code; got != http.StatusConflict {
		t.Fatalf("accept after approval loss status = %d, want 409", got)
	}
	if got := request(http.MethodPatch, thirdPath, manufacturerCToken, invitationStatusRequest{Status: models.InviteDeclined}).Code; got != http.StatusOK {
		t.Fatalf("decline after approval loss status = %d, want 200", got)
	}
	var answeredInvites []manufacturerInvitationResponse
	answeredInbox := request(http.MethodGet, "/api/manufacturer/invitations", manufacturerAToken, nil)
	if answeredInbox.Code != http.StatusOK || json.Unmarshal(answeredInbox.Body.Bytes(), &answeredInvites) != nil {
		t.Fatalf("answered manufacturer inbox failed: %d %s", answeredInbox.Code, answeredInbox.Body.String())
	}
	if len(answeredInvites) != 1 || answeredInvites[0].CanRespond {
		t.Fatalf("accepted invitation still reports can_respond: %+v", answeredInvites)
	}
	if got := request(http.MethodPatch, secondPath, manufacturerBToken, invitationStatusRequest{Status: "pending"}).Code; got != http.StatusBadRequest {
		t.Fatalf("invalid response status = %d, want 400", got)
	}

	buyerInvitesResponse := request(http.MethodGet, invitationsPath, buyerToken, nil)
	var buyerInvites []buyerInvitationResponse
	if buyerInvitesResponse.Code != http.StatusOK ||
		json.Unmarshal(buyerInvitesResponse.Body.Bytes(), &buyerInvites) != nil {
		t.Fatalf("buyer status tracking failed: %d %s", buyerInvitesResponse.Code, buyerInvitesResponse.Body.String())
	}
	statuses := map[uint]models.InvitationStatus{}
	for _, invitation := range buyerInvites {
		statuses[invitation.WorkshopID] = invitation.Status
	}
	if statuses[workshops[0].ID] != models.InviteAccepted || statuses[workshops[1].ID] != models.InviteDeclined {
		t.Fatalf("buyer received incorrect invitation statuses: %+v", statuses)
	}

	for workshopID, wantStatus := range map[uint]models.InvitationStatus{
		workshops[0].ID: models.InviteAccepted,
		workshops[1].ID: models.InviteDeclined,
	} {
		var persisted models.RFQInvitation
		if err := tx.Where("rfq_id = ? AND workshop_id = ?", rfq.ID, workshopID).First(&persisted).Error; err != nil {
			t.Fatalf("could not verify invitation persistence: %v", err)
		}
		if persisted.Status != wantStatus {
			t.Fatalf("persisted status = %q, want %q", persisted.Status, wantStatus)
		}
	}

	closedRFQ := models.RFQ{
		BuyerID: buyer.ID, Title: "Closed RFQ", Process: "CNC machining",
		Material: "Aluminium", Status: models.RFQClosed,
		Deadline: time.Now().Add(24 * time.Hour),
	}
	if err := tx.Create(&closedRFQ).Error; err != nil {
		t.Fatalf("could not create closed RFQ: %v", err)
	}
	if got := request(http.MethodPost, "/api/buyer/rfqs/"+uintString(closedRFQ.ID)+"/invitations", buyerToken,
		invitationCreateRequest{WorkshopIDs: []uint{workshops[0].ID}}).Code; got != http.StatusConflict {
		t.Fatalf("closed RFQ invitation status = %d, want 409", got)
	}
	closedInvitation := models.RFQInvitation{
		RFQID: closedRFQ.ID, WorkshopID: workshops[0].ID, Status: models.InvitePending,
	}
	if err := tx.Create(&closedInvitation).Error; err != nil {
		t.Fatalf("could not create closed-RFQ invitation fixture: %v", err)
	}
	closedResponse := request(http.MethodPatch, "/api/manufacturer/invitations/"+uintString(closedInvitation.ID),
		manufacturerAToken, invitationStatusRequest{Status: models.InviteAccepted})
	if closedResponse.Code != http.StatusConflict {
		t.Fatalf("closed RFQ response status = %d, want 409", closedResponse.Code)
	}
}
