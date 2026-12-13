package handler_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestWorkOrderEndpointsLifecycleAndTenantScope(t *testing.T) {
	router, _ := setupTenantTestServer(t)
	registration := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Work Order Tenant",
		FirstName:   "Work",
		LastName:    "Owner",
		Email:       "wo-owner@example.test",
		Password:    "OwnerPass123!",
	})
	token := decodeBody[domain.AuthResponse](t, registration).Tokens.AccessToken

	customerResponse := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		Name: "Work Order Customer", Type: "Business", PrimaryContact: "Service Contact", Phone: "+251911000000",
	}, token)
	if customerResponse.Code != http.StatusCreated {
		t.Fatalf("create customer returned %d: %s", customerResponse.Code, customerResponse.Body.String())
	}
	customer := decodeBody[domain.Customer](t, customerResponse)

	locationResponse := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Work Order Site", Tag: "Site",
	}, token)
	if locationResponse.Code != http.StatusCreated {
		t.Fatalf("create location returned %d: %s", locationResponse.Code, locationResponse.Body.String())
	}
	location := decodeBody[domain.Location](t, locationResponse)

	createResponse := doJSON(t, router, http.MethodPost, "/api/v1/work-orders", domain.CreateWorkOrderRequest{
		Title: "Inspect generator", Description: "Check load performance", Type: "Inspection",
		Category: "Power Generation", CustomerID: customer.ID.String(), LocationID: location.ID.String(),
		Priority: "High", ScheduledDate: "2026-12-15", ScheduledStart: "09:00", EstimatedDurationHours: 2,
	}, token)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create work order returned %d: %s", createResponse.Code, createResponse.Body.String())
	}
	workOrder := decodeBody[domain.WorkOrder](t, createResponse)
	if workOrder.ID == uuid.Nil || workOrder.Status != "Open" {
		t.Fatalf("unexpected created work order: %+v", workOrder)
	}

	listResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders?customer_id="+customer.ID.String(), nil, token)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list work orders returned %d: %s", listResponse.Code, listResponse.Body.String())
	}
	list := decodeBody[domain.WorkOrderListResponse](t, listResponse)
	if list.Total != 1 || len(list.WorkOrders) != 1 || list.WorkOrders[0].ID != workOrder.ID {
		t.Fatalf("unexpected work order list: %+v", list)
	}

	updateResponse := doJSON(t, router, http.MethodPatch, "/api/v1/work-orders/"+workOrder.ID.String(), map[string]string{
		"title": "Inspect generator under load",
	}, token)
	if updateResponse.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, updateResponse).Title != "Inspect generator under load" {
		t.Fatalf("update work order returned %d: %s", updateResponse.Code, updateResponse.Body.String())
	}
	statusResponse := doJSON(t, router, http.MethodPatch, "/api/v1/work-orders/"+workOrder.ID.String()+"/status", domain.UpdateWorkOrderStatusRequest{
		Status: "Scheduled",
	}, token)
	if statusResponse.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, statusResponse).Status != "Scheduled" {
		t.Fatalf("update work order status returned %d: %s", statusResponse.Code, statusResponse.Body.String())
	}
	priorityResponse := doJSON(t, router, http.MethodPatch, "/api/v1/work-orders/"+workOrder.ID.String()+"/priority", domain.UpdateWorkOrderPriorityRequest{
		Priority: "Critical",
	}, token)
	if priorityResponse.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, priorityResponse).Priority != "Critical" {
		t.Fatalf("update work order priority returned %d: %s", priorityResponse.Code, priorityResponse.Body.String())
	}

	assignmentResponse := doJSON(t, router, http.MethodPost, "/api/v1/work-orders/"+workOrder.ID.String()+"/assignments", domain.CreateWorkOrderAssignmentRequest{
		TechnicianID: "technician-1",
	}, token)
	if assignmentResponse.Code != http.StatusCreated {
		t.Fatalf("assign technician returned %d: %s", assignmentResponse.Code, assignmentResponse.Body.String())
	}
	assignment := decodeBody[domain.WorkOrderAssignment](t, assignmentResponse)
	assignmentsResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String()+"/assignments", nil, token)
	if assignmentsResponse.Code != http.StatusOK || len(decodeBody[[]domain.WorkOrderAssignment](t, assignmentsResponse)) != 1 {
		t.Fatalf("list assignments returned %d: %s", assignmentsResponse.Code, assignmentsResponse.Body.String())
	}

	historyResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String()+"/history", nil, token)
	if historyResponse.Code != http.StatusOK || len(decodeBody[[]domain.ServiceRequestEvent](t, historyResponse)) < 4 {
		t.Fatalf("get work order history returned %d: %s", historyResponse.Code, historyResponse.Body.String())
	}

	if response := uploadWorkOrderFile(t, router, workOrder.ID.String(), token, "notes.txt", "plain text"); response.Code != http.StatusBadRequest {
		t.Fatalf("unsupported attachment returned %d; want 400: %s", response.Code, response.Body.String())
	}
	attachmentResponse := uploadWorkOrderFile(t, router, workOrder.ID.String(), token, "inspection.pdf", "%PDF-1.7\ninspection")
	if attachmentResponse.Code != http.StatusCreated {
		t.Fatalf("upload attachment returned %d: %s", attachmentResponse.Code, attachmentResponse.Body.String())
	}
	attachmentsResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String()+"/attachments", nil, token)
	if attachmentsResponse.Code != http.StatusOK || len(decodeBody[[]domain.WorkOrderAttachment](t, attachmentsResponse)) != 1 {
		t.Fatalf("list attachments returned %d: %s", attachmentsResponse.Code, attachmentsResponse.Body.String())
	}

	removeResponse := doJSON(t, router, http.MethodDelete,
		"/api/v1/work-orders/"+workOrder.ID.String()+"/assignments/"+assignment.ID.String(), nil, token)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("remove assignment returned %d: %s", removeResponse.Code, removeResponse.Body.String())
	}
	assignmentsResponse = doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String()+"/assignments", nil, token)
	if assignmentsResponse.Code != http.StatusOK || len(decodeBody[[]domain.WorkOrderAssignment](t, assignmentsResponse)) != 0 {
		t.Fatalf("assignment was not removed: %d %s", assignmentsResponse.Code, assignmentsResponse.Body.String())
	}

	secondTenant := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Other Work Order Tenant",
		FirstName:   "Other",
		LastName:    "Owner",
		Email:       "other-wo-owner@example.test",
		Password:    "OwnerPass123!",
	})
	otherToken := decodeBody[domain.AuthResponse](t, secondTenant).Tokens.AccessToken
	if response := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String(), nil, otherToken); response.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant work order get returned %d; want 404", response.Code)
	}

	archiveResponse := doJSON(t, router, http.MethodDelete, "/api/v1/work-orders/"+workOrder.ID.String(), nil, token)
	if archiveResponse.Code != http.StatusOK || decodeBody[domain.WorkOrder](t, archiveResponse).Status != "Cancelled" {
		t.Fatalf("archive work order returned %d: %s", archiveResponse.Code, archiveResponse.Body.String())
	}
	if response := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+workOrder.ID.String(), nil, token); response.Code != http.StatusNotFound {
		t.Fatalf("archived work order get returned %d; want 404", response.Code)
	}
}

func uploadWorkOrderFile(
	t *testing.T,
	router http.Handler,
	workOrderID, token, fileName, content string,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+fileName+`"`)
	contentType := "text/plain"
	if strings.HasSuffix(fileName, ".pdf") {
		contentType = "application/pdf"
	}
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create multipart file: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/work-orders/"+workOrderID+"/attachments", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestConvertedServiceRequestIsVisibleAsWorkOrder(t *testing.T) {
	router, _ := setupTenantTestServer(t)
	registration := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Converted Work Order Tenant",
		FirstName:   "Convert",
		LastName:    "Owner",
		Email:       "converted-wo-owner@example.test",
		Password:    "OwnerPass123!",
	})
	tenantToken := decodeBody[domain.AuthResponse](t, registration).Tokens.AccessToken
	customerResponse := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		Name: "Conversion Customer", Type: "Business", PrimaryContact: "Service Contact", Phone: "+251911000000",
	}, tenantToken)
	customer := decodeBody[domain.Customer](t, customerResponse)
	locationResponse := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Conversion Site", Tag: "Site",
	}, tenantToken)
	location := decodeBody[domain.Location](t, locationResponse)
	requestResponse := doJSON(t, router, http.MethodPost, "/api/v1/service-requests", domain.CreateServiceRequestRequest{
		CustomerID: customer.ID.String(), LocationID: location.ID.String(), Title: "Convert request",
		Description: "Review generator alarm and report findings",
		Category:    "Power Generation", Priority: "High", PreferredDate: "2026-12-15",
	}, tenantToken)
	if requestResponse.Code != http.StatusCreated {
		t.Fatalf("create service request returned %d: %s", requestResponse.Code, requestResponse.Body.String())
	}
	request := decodeBody[domain.ServiceRequest](t, requestResponse)
	conversionResponse := doJSON(t, router, http.MethodPost, "/api/v1/service-requests/"+request.ID.String()+"/convert", nil, tenantToken)
	if conversionResponse.Code != http.StatusCreated {
		t.Fatalf("convert service request returned %d: %s", conversionResponse.Code, conversionResponse.Body.String())
	}
	conversion := decodeBody[domain.ServiceRequestConversion](t, conversionResponse)
	getResponse := doJSON(t, router, http.MethodGet, "/api/v1/work-orders/"+conversion.WorkOrderID.String(), nil, tenantToken)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get converted work order returned %d: %s", getResponse.Code, getResponse.Body.String())
	}
	convertedWorkOrder := decodeBody[domain.WorkOrder](t, getResponse)
	if convertedWorkOrder.SourceRequestID == nil || *convertedWorkOrder.SourceRequestID != request.ID {
		t.Fatalf("converted work order is not linked to its request: %+v", convertedWorkOrder)
	}
}
