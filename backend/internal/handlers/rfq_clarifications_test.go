package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"factorymatch/internal/auth"
	"factorymatch/internal/config"
	"factorymatch/internal/models"
)

func TestRFQClarificationThreadsAndAuthorization(t *testing.T) {
	database := openRFQInvitationTestDB(t)
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("could not begin transaction: %v", tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback().Error })

	buyer := models.User{Name: "Clarification Buyer", Email: "clarification-buyer-test@example.test", Role: models.RoleBuyer, Status: models.StatusActive}
	otherBuyer := models.User{Name: "Other Clarification Buyer", Email: "clarification-other-buyer-test@example.test", Role: models.RoleBuyer, Status: models.StatusActive}
	manufacturerA := models.User{Name: "Clarification Manufacturer A", Email: "clarification-manufacturer-a-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	manufacturerB := models.User{Name: "Clarification Manufacturer B", Email: "clarification-manufacturer-b-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	for _, user := range []*models.User{&buyer, &otherBuyer, &manufacturerA, &manufacturerB} {
		if err := tx.Create(user).Error; err != nil {
			t.Fatalf("could not create test user: %v", err)
		}
	}

	workshops := []models.Workshop{
		{UserID: manufacturerA.ID, Name: "Clarification Workshop A1", Address: "Dhaka", Verified: true, VerificationStatus: "approved"},
		{UserID: manufacturerA.ID, Name: "Clarification Workshop A2", Address: "Dhaka", Verified: true, VerificationStatus: "approved"},
		{UserID: manufacturerB.ID, Name: "Clarification Workshop B1", Address: "Gazipur", Verified: true, VerificationStatus: "approved"},
	}
	for i := range workshops {
		if err := tx.Create(&workshops[i]).Error; err != nil {
			t.Fatalf("could not create test workshop: %v", err)
		}
	}

	rfqs := []models.RFQ{
		{
			BuyerID: buyer.ID, Title: "Clarification RFQ",
			Process: "CNC machining", Material: "Aluminium",
			Deadline: time.Now().Add(time.Hour), Status: models.RFQOpen,
		},
		{
			BuyerID: otherBuyer.ID, Title: "Other buyer RFQ",
			Process: "CNC machining", Material: "Steel",
			Deadline: time.Now().Add(time.Hour), Status: models.RFQOpen,
		},
		{
			BuyerID: buyer.ID, Title: "Closed clarification RFQ",
			Process: "CNC machining", Material: "Aluminium",
			Deadline: time.Now().Add(time.Hour), Status: models.RFQClosed,
		},
	}
	for i := range rfqs {
		if err := tx.Create(&rfqs[i]).Error; err != nil {
			t.Fatalf("could not create test RFQ: %v", err)
		}
	}

	invitations := []models.RFQInvitation{
		{RFQID: rfqs[0].ID, WorkshopID: workshops[0].ID, Status: models.InvitePending},
		{RFQID: rfqs[0].ID, WorkshopID: workshops[1].ID, Status: models.InviteAccepted},
		{RFQID: rfqs[0].ID, WorkshopID: workshops[2].ID, Status: models.InviteDeclined},
		{RFQID: rfqs[1].ID, WorkshopID: workshops[0].ID, Status: models.InviteAccepted},
		{RFQID: rfqs[2].ID, WorkshopID: workshops[0].ID, Status: models.InviteAccepted},
	}
	for i := range invitations {
		if err := tx.Create(&invitations[i]).Error; err != nil {
			t.Fatalf("could not create test invitation: %v", err)
		}
	}

	const secret = "rfq-clarification-test-secret"
	tokenFor := func(user models.User) string {
		t.Helper()
		token, err := auth.Issue(user.ID, string(user.Role), user.TokenVersion, secret)
		if err != nil {
			t.Fatalf("could not issue test token: %v", err)
		}
		return token
	}
	buyerToken := tokenFor(buyer)
	otherBuyerToken := tokenFor(otherBuyer)
	manufacturerAToken := tokenFor(manufacturerA)
	manufacturerBToken := tokenFor(manufacturerB)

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

	rfqID := uintString(rfqs[0].ID)
	threadListPath := "/api/buyer/rfqs/" + rfqID + "/clarifications"
	manufacturerThreadPath := "/api/manufacturer/invitations/" + uintString(invitations[0].ID) + "/clarifications"
	buyerThreadPath := "/api/buyer/rfqs/" + rfqID + "/invitations/" + uintString(invitations[0].ID) + "/clarifications"

	if got := request(http.MethodGet, manufacturerThreadPath, "", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated manufacturer thread status = %d, want 401", got)
	}
	if got := request(http.MethodGet, manufacturerThreadPath, buyerToken, nil).Code; got != http.StatusForbidden {
		t.Fatalf("buyer manufacturer-thread read status = %d, want 403", got)
	}
	if got := request(http.MethodGet, manufacturerThreadPath, manufacturerBToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("another manufacturer's thread status = %d, want 404", got)
	}
	if got := request(http.MethodGet, threadListPath, manufacturerAToken, nil).Code; got != http.StatusForbidden {
		t.Fatalf("manufacturer buyer-thread list status = %d, want 403", got)
	}
	if got := request(http.MethodGet, threadListPath, otherBuyerToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("other buyer's RFQ thread list status = %d, want 404", got)
	}
	if got := request(http.MethodPost, buyerThreadPath, buyerToken, clarificationCreateRequest{Message: "  "}).Code; got != http.StatusBadRequest {
		t.Fatalf("empty buyer message status = %d, want 400", got)
	}
	if got := request(http.MethodPost, buyerThreadPath, buyerToken, clarificationCreateRequest{Message: "premature response"}).Code; got != http.StatusConflict {
		t.Fatalf("buyer response before a manufacturer question status = %d, want 409", got)
	}

	manufacturerThread := request(http.MethodGet, manufacturerThreadPath, manufacturerAToken, nil)
	if manufacturerThread.Code != http.StatusOK {
		t.Fatalf("manufacturer thread status = %d, body %s", manufacturerThread.Code, manufacturerThread.Body.String())
	}
	var emptyThread clarificationThreadResponse
	if err := json.Unmarshal(manufacturerThread.Body.Bytes(), &emptyThread); err != nil {
		t.Fatalf("could not decode manufacturer thread: %v", err)
	}
	if emptyThread.InvitationID != invitations[0].ID || emptyThread.RFQID != rfqs[0].ID ||
		emptyThread.WorkshopID != workshops[0].ID || len(emptyThread.Messages) != 0 || !emptyThread.CanSend {
		t.Fatalf("manufacturer received an invalid empty thread: %+v", emptyThread)
	}

	question := clarificationCreateRequest{Message: "  Can you confirm the hole tolerance?  "}
	questionResponse := request(http.MethodPost, manufacturerThreadPath, manufacturerAToken, map[string]any{
		"message":   question.Message,
		"sender_id": buyer.ID,
	})
	if questionResponse.Code != http.StatusCreated {
		t.Fatalf("manufacturer question status = %d, body %s", questionResponse.Code, questionResponse.Body.String())
	}
	var questionMessage clarificationMessageResponse
	if err := json.Unmarshal(questionResponse.Body.Bytes(), &questionMessage); err != nil {
		t.Fatalf("could not decode manufacturer question: %v", err)
	}
	if questionMessage.SenderID != manufacturerA.ID || questionMessage.SenderRole != models.RoleManufacturer ||
		questionMessage.SenderName != manufacturerA.Name ||
		questionMessage.Message != "Can you confirm the hole tolerance?" || questionMessage.CreatedAt.IsZero() {
		t.Fatalf("manufacturer sender or message data is incorrect: %+v", questionMessage)
	}
	if got := request(http.MethodGet, manufacturerThreadPath, manufacturerBToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("another manufacturer read status = %d, want 404", got)
	}

	buyerThreads := request(http.MethodGet, threadListPath, buyerToken, nil)
	if buyerThreads.Code != http.StatusOK {
		t.Fatalf("buyer thread list status = %d, body %s", buyerThreads.Code, buyerThreads.Body.String())
	}
	var threads []clarificationThreadResponse
	if err := json.Unmarshal(buyerThreads.Body.Bytes(), &threads); err != nil {
		t.Fatalf("could not decode buyer thread list: %v", err)
	}
	if len(threads) != 3 {
		t.Fatalf("buyer received %d invitation threads, want 3", len(threads))
	}
	foundQuestion := false
	for _, thread := range threads {
		if thread.InvitationID == invitations[0].ID {
			foundQuestion = len(thread.Messages) == 1 &&
				thread.Messages[0].ID == questionMessage.ID && thread.CanSend
		}
		if thread.RFQID != rfqs[0].ID {
			t.Fatalf("buyer received a thread belonging to another RFQ: %+v", thread)
		}
	}
	if !foundQuestion {
		t.Fatal("buyer did not receive the manufacturer's question in its thread")
	}

	answerPath := buyerThreadPath
	answerResponse := request(http.MethodPost, answerPath, buyerToken, clarificationCreateRequest{
		Message: "The tolerance is +/- 0.1 mm.",
	})
	if answerResponse.Code != http.StatusCreated {
		t.Fatalf("buyer response status = %d, body %s", answerResponse.Code, answerResponse.Body.String())
	}
	var answerMessage clarificationMessageResponse
	if err := json.Unmarshal(answerResponse.Body.Bytes(), &answerMessage); err != nil {
		t.Fatalf("could not decode buyer response: %v", err)
	}
	if answerMessage.SenderID != buyer.ID || answerMessage.SenderRole != models.RoleBuyer ||
		answerMessage.SenderName != buyer.Name || answerMessage.CreatedAt.IsZero() {
		t.Fatalf("buyer sender or timestamp is incorrect: %+v", answerMessage)
	}

	finalThreadResponse := request(http.MethodGet, manufacturerThreadPath, manufacturerAToken, nil)
	if finalThreadResponse.Code != http.StatusOK {
		t.Fatalf("manufacturer history status = %d, body %s", finalThreadResponse.Code, finalThreadResponse.Body.String())
	}
	var finalThread clarificationThreadResponse
	if err := json.Unmarshal(finalThreadResponse.Body.Bytes(), &finalThread); err != nil {
		t.Fatalf("could not decode final conversation: %v", err)
	}
	if len(finalThread.Messages) != 2 || finalThread.Messages[0].ID != questionMessage.ID ||
		finalThread.Messages[1].ID != answerMessage.ID ||
		finalThread.Messages[0].CreatedAt.After(finalThread.Messages[1].CreatedAt) {
		t.Fatalf("messages are not in chronological order or history was lost: %+v", finalThread.Messages)
	}

	crossRFQPath := "/api/buyer/rfqs/" + uintString(rfqs[1].ID) +
		"/invitations/" + uintString(invitations[0].ID) + "/clarifications"
	if got := request(http.MethodPost, crossRFQPath, otherBuyerToken, clarificationCreateRequest{Message: "Unauthorized"}).Code; got != http.StatusNotFound {
		t.Fatalf("cross-RFQ buyer write status = %d, want 404", got)
	}

	declinedPath := "/api/manufacturer/invitations/" + uintString(invitations[2].ID) + "/clarifications"
	declinedHistory := models.Clarification{
		RFQID: rfqs[0].ID, InvitationID: &invitations[2].ID,
		SenderID: manufacturerB.ID, Message: "Earlier clarification before decline",
	}
	if err := tx.Create(&declinedHistory).Error; err != nil {
		t.Fatalf("could not create declined-thread history: %v", err)
	}
	declinedRead := request(http.MethodGet, declinedPath, manufacturerBToken, nil)
	if declinedRead.Code != http.StatusOK {
		t.Fatalf("declined invitation history status = %d, body %s", declinedRead.Code, declinedRead.Body.String())
	}
	var declinedThread clarificationThreadResponse
	if err := json.Unmarshal(declinedRead.Body.Bytes(), &declinedThread); err != nil {
		t.Fatalf("could not decode declined thread: %v", err)
	}
	if declinedThread.CanSend || len(declinedThread.Messages) != 1 ||
		declinedThread.Messages[0].Message != declinedHistory.Message {
		t.Fatalf("declined invitation did not preserve read-only history: %+v", declinedThread)
	}
	if got := request(http.MethodPost, declinedPath, manufacturerBToken, clarificationCreateRequest{Message: "Follow-up"}).Code; got != http.StatusConflict {
		t.Fatalf("declined invitation write status = %d, want 409", got)
	}

	closedPath := "/api/manufacturer/invitations/" + uintString(invitations[4].ID) + "/clarifications"
	if got := request(http.MethodPost, closedPath, manufacturerAToken, clarificationCreateRequest{Message: "Too late"}).Code; got != http.StatusConflict {
		t.Fatalf("closed RFQ write status = %d, want 409", got)
	}

	longMessage := clarificationCreateRequest{Message: strings.Repeat("x", maxClarificationMessageLength+1)}
	if got := request(http.MethodPost, manufacturerThreadPath, manufacturerAToken, longMessage).Code; got != http.StatusBadRequest {
		t.Fatalf("oversized message status = %d, want 400", got)
	}

	bulkMessages := make([]models.Clarification, 0, maxClarificationMessages+5)
	for i := 0; i < maxClarificationMessages+5; i++ {
		bulkMessages = append(bulkMessages, models.Clarification{
			RFQID: rfqs[0].ID, InvitationID: &invitations[1].ID,
			SenderID: manufacturerA.ID, Message: "Bulk clarification message",
		})
	}
	if err := tx.Create(&bulkMessages).Error; err != nil {
		t.Fatalf("could not create bulk clarification history: %v", err)
	}
	bulkResponse := request(http.MethodGet, "/api/manufacturer/invitations/"+uintString(invitations[1].ID)+"/clarifications", manufacturerAToken, nil)
	var bulkThread clarificationThreadResponse
	if bulkResponse.Code != http.StatusOK || json.Unmarshal(bulkResponse.Body.Bytes(), &bulkThread) != nil {
		t.Fatalf("bulk thread failed: %d %s", bulkResponse.Code, bulkResponse.Body.String())
	}
	if len(bulkThread.Messages) != maxClarificationMessages || !bulkThread.MessagesTruncated ||
		bulkThread.TotalMessages != int64(maxClarificationMessages+5) || bulkThread.MessageLimit != maxClarificationMessages {
		t.Fatalf("bulk thread was not explicitly bounded: %+v", bulkThread)
	}

	if err := tx.Model(&models.Workshop{}).Where("id = ?", workshops[0].ID).
		Updates(map[string]any{"verified": false, "verification_status": "correction-requested"}).Error; err != nil {
		t.Fatalf("could not revoke workshop approval: %v", err)
	}
	if got := request(http.MethodPost, manufacturerThreadPath, manufacturerAToken, clarificationCreateRequest{Message: "After approval loss"}).Code; got != http.StatusConflict {
		t.Fatalf("manufacturer send after approval loss status = %d, want 409", got)
	}
	if got := request(http.MethodPost, buyerThreadPath, buyerToken, clarificationCreateRequest{Message: "Reply after approval loss"}).Code; got != http.StatusConflict {
		t.Fatalf("buyer send after approval loss status = %d, want 409", got)
	}
	revokedRead := request(http.MethodGet, manufacturerThreadPath, manufacturerAToken, nil)
	var revokedThread clarificationThreadResponse
	if revokedRead.Code != http.StatusOK || json.Unmarshal(revokedRead.Body.Bytes(), &revokedThread) != nil {
		t.Fatalf("history after approval loss failed: %d %s", revokedRead.Code, revokedRead.Body.String())
	}
	if revokedThread.CanSend || len(revokedThread.Messages) != 2 {
		t.Fatalf("approval loss did not preserve read-only history: %+v", revokedThread)
	}

	var persisted []models.Clarification
	if err := tx.Preload("Sender").
		Where("invitation_id = ?", invitations[0].ID).
		Order("created_at ASC, id ASC").Find(&persisted).Error; err != nil {
		t.Fatalf("could not verify clarification persistence: %v", err)
	}
	if len(persisted) != 2 || persisted[0].SenderID != manufacturerA.ID ||
		persisted[1].SenderID != buyer.ID || persisted[0].Message != questionMessage.Message ||
		persisted[1].Message != answerMessage.Message {
		t.Fatalf("persisted conversation is incorrect: %+v", persisted)
	}

	invalidInvitationID := uint(999999999)
	invalidMessage := models.Clarification{
		RFQID: rfqs[0].ID, InvitationID: &invalidInvitationID,
		SenderID: buyer.ID, Message: "Invalid invitation reference",
	}
	if err := tx.Create(&invalidMessage).Error; err == nil {
		t.Fatal("database accepted clarification without a valid invitation")
	}
}
