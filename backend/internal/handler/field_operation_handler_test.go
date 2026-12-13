package handler_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestFieldOperationEndpoints(t *testing.T) {
	router, _ := setupTenantTestServer(t)
	registration := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Field Operations Tenant",
		FirstName:   "Field",
		LastName:    "Owner",
		Email:       "field-owner@example.test",
		Password:    "OwnerPass123!",
	})
	token := decodeBody[domain.AuthResponse](t, registration).Tokens.AccessToken

	customerResponse := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		Name: "Field Operations Customer", Type: "Business", PrimaryContact: "Service Contact", Phone: "+251911000020",
	}, token)
	customer := decodeBody[domain.Customer](t, customerResponse)
	locationResponse := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Field Operations Site", Tag: "Site",
	}, token)
	location := decodeBody[domain.Location](t, locationResponse)
	workOrderResponse := doJSON(t, router, http.MethodPost, "/api/v1/work-orders", domain.CreateWorkOrderRequest{
		Title: "Field operation lifecycle", Description: "Verify field operation endpoints",
		Type: "Inspection", Category: "Safety", CustomerID: customer.ID.String(), LocationID: location.ID.String(),
		Priority: "High", ScheduledDate: "2026-12-15", ScheduledStart: "09:00", EstimatedDurationHours: 2,
	}, token)
	workOrder := decodeBody[domain.WorkOrder](t, workOrderResponse)
	base := "/api/v1/field-operations/" + workOrder.ID.String()
	if response := doJSON(t, router, http.MethodPost, base+"/start", nil, token); response.Code != http.StatusBadRequest {
		t.Fatalf("start from Open returned %d; want 400: %s", response.Code, response.Body.String())
	}
	statusResponse := doJSON(t, router, http.MethodPatch, "/api/v1/work-orders/"+workOrder.ID.String()+"/status",
		domain.UpdateWorkOrderStatusRequest{Status: "Scheduled"}, token)
	if statusResponse.Code != http.StatusOK {
		t.Fatalf("schedule work order returned %d: %s", statusResponse.Code, statusResponse.Body.String())
	}

	for _, step := range []struct {
		path string
		want string
	}{
		{"/start", "In Progress"},
		{"/pause", "On Hold"},
		{"/resume", "In Progress"},
	} {
		response := doJSON(t, router, http.MethodPost, base+step.path, nil, token)
		if response.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, response).Status != step.want {
			t.Fatalf("%s returned %d: %s", step.path, response.Code, response.Body.String())
		}
	}

	noteResponse := doJSON(t, router, http.MethodPost, base+"/notes", domain.AddFieldNoteRequest{Note: "Pressure reading normal"}, token)
	if noteResponse.Code != http.StatusCreated {
		t.Fatalf("add note returned %d: %s", noteResponse.Code, noteResponse.Body.String())
	}
	checklistResponse := doJSON(t, router, http.MethodPost, base+"/checklists", domain.SubmitFieldChecklistRequest{
		Items: []json.RawMessage{json.RawMessage(`{"id":"check-1","label":"Inspect guard","checked":true}`)},
	}, token)
	if checklistResponse.Code != http.StatusCreated {
		t.Fatalf("submit checklist returned %d: %s", checklistResponse.Code, checklistResponse.Body.String())
	}
	partResponse := doJSON(t, router, http.MethodPost, base+"/parts", domain.RecordFieldPartRequest{
		SKU: "FLT-01", Name: "Air filter", Quantity: 1, UnitCostETB: 500,
	}, token)
	if partResponse.Code != http.StatusCreated {
		t.Fatalf("record part returned %d: %s", partResponse.Code, partResponse.Body.String())
	}
	signatureResponse := doJSON(t, router, http.MethodPost, base+"/signatures", domain.SubmitFieldSignatureRequest{
		CustomerName: "Customer Rep", Signature: "data:image/png;base64,c2lnbmF0dXJl", Acknowledged: true,
	}, token)
	if signatureResponse.Code != http.StatusCreated {
		t.Fatalf("submit signature returned %d: %s", signatureResponse.Code, signatureResponse.Body.String())
	}

	photoResponse := uploadFieldPhoto(t, router, workOrder.ID.String(), token)
	if photoResponse.Code != http.StatusCreated {
		t.Fatalf("upload photo returned %d: %s", photoResponse.Code, photoResponse.Body.String())
	}
	attachmentsResponse := doJSON(t, router, http.MethodGet,
		"/api/v1/work-orders/"+workOrder.ID.String()+"/attachments", nil, token)
	if attachmentsResponse.Code != http.StatusOK ||
		len(decodeBody[[]domain.WorkOrderAttachment](t, attachmentsResponse)) != 1 {
		t.Fatalf("photo was not persisted as an attachment: %d %s", attachmentsResponse.Code, attachmentsResponse.Body.String())
	}
	completeResponse := doJSON(t, router, http.MethodPost, base+"/complete", nil, token)
	if completeResponse.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, completeResponse).Status != "Completed" {
		t.Fatalf("complete work returned %d: %s", completeResponse.Code, completeResponse.Body.String())
	}

	workOrder = decodeBody[domain.WorkOrder](t, doJSON(t, router, http.MethodGet,
		"/api/v1/work-orders/"+workOrder.ID.String(), nil, token))
	if len(workOrder.WorkLogs) != 2 || len(workOrder.Checklist) != 1 || len(workOrder.PartsUsed) != 1 {
		t.Fatalf("field records were not persisted: logs=%d checklist=%d parts=%d",
			len(workOrder.WorkLogs), len(workOrder.Checklist), len(workOrder.PartsUsed))
	}
	foundPhotoEvent := false
	for _, event := range workOrder.Timeline {
		if event.Action == "Uploaded job photo" {
			foundPhotoEvent = true
			break
		}
	}
	if !foundPhotoEvent {
		t.Fatal("photo upload activity was not persisted")
	}
}

func uploadFieldPhoto(t *testing.T, router http.Handler, workOrderID, token string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="site.png"`)
	header.Set("Content-Type", "image/png")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create photo part: %v", err)
	}
	if _, err := part.Write([]byte("\x89PNG\r\n\x1a\nphoto")); err != nil {
		t.Fatalf("write photo: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close photo multipart: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/field-operations/"+workOrderID+"/photos", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}
