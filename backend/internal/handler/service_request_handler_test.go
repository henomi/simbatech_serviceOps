package handler_test

import (
	"net/http"
	"testing"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestServiceRequestEndpointsLifecycleAndRelations(t *testing.T) {
	router, superToken := setupTenantTestServer(t)
	registerRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Service Request Tenant",
		FirstName:   "Tenant",
		LastName:    "Owner",
		Email:       "sr-owner@example.test",
		Password:    "OwnerPass123!",
	})
	tenant := decodeBody[domain.AuthResponse](t, registerRec)
	token := tenant.Tokens.AccessToken

	customerRec := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		CompanyID: tenant.Company.ID.String(), Name: "Request Customer", Type: "Business",
		PrimaryContact: "Service Contact", Phone: "+251911000000",
	}, superToken)
	if customerRec.Code != http.StatusCreated {
		t.Fatalf("create customer returned %d: %s", customerRec.Code, customerRec.Body.String())
	}
	customer := decodeBody[domain.Customer](t, customerRec)

	locationRec := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Request Site", Tag: "Site",
	}, token)
	if locationRec.Code != http.StatusCreated {
		t.Fatalf("create location returned %d: %s", locationRec.Code, locationRec.Body.String())
	}
	location := decodeBody[domain.Location](t, locationRec)

	assetRec := doJSON(t, router, http.MethodPost, "/api/v1/assets", domain.CreateAssetRequest{
		CustomerID: customer.ID.String(), LocationID: location.ID.String(), Name: "Request Generator",
		Category: "Power Generation", Manufacturer: "Acme", Model: "AG-100", SerialNumber: "SR-ASSET-100",
	}, token)
	if assetRec.Code != http.StatusCreated {
		t.Fatalf("create asset returned %d: %s", assetRec.Code, assetRec.Body.String())
	}
	asset := decodeBody[domain.Asset](t, assetRec)

	createRequest := func(title string) domain.ServiceRequest {
		t.Helper()
		rec := doJSON(t, router, http.MethodPost, "/api/v1/service-requests", domain.CreateServiceRequestRequest{
			CustomerID: customer.ID.String(), LocationID: location.ID.String(), AssetID: asset.ID.String(),
			Title: title, Description: "Generator stops under load", Category: "Power Generation",
			Priority: "High", PreferredDate: "2026-12-15",
		}, token)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create service request returned %d: %s", rec.Code, rec.Body.String())
		}
		return decodeBody[domain.ServiceRequest](t, rec)
	}
	request := createRequest("Generator shutdown")
	if request.Status != "New" || request.AssetID == nil || *request.AssetID != asset.ID || len(request.Timeline) != 1 {
		t.Fatalf("unexpected created request: %+v", request)
	}

	listRec := doJSON(t, router, http.MethodGet,
		"/api/v1/service-requests?customer_id="+customer.ID.String()+"&status=New", nil, token)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list service requests returned %d: %s", listRec.Code, listRec.Body.String())
	}
	list := decodeBody[domain.ServiceRequestListResponse](t, listRec)
	if list.Total != 1 || len(list.ServiceRequests) != 1 || list.ServiceRequests[0].ID != request.ID {
		t.Fatalf("unexpected service request list: %+v", list)
	}

	updateRec := doJSON(t, router, http.MethodPatch, "/api/v1/service-requests/"+request.ID.String(), map[string]string{
		"title": "Generator stops under load",
	}, token)
	if updateRec.Code != http.StatusOK || decodeBody[domain.ServiceRequest](t, updateRec).Title != "Generator stops under load" {
		t.Fatalf("update service request returned %d: %s", updateRec.Code, updateRec.Body.String())
	}

	statusRec := doJSON(t, router, http.MethodPatch, "/api/v1/service-requests/"+request.ID.String()+"/status", domain.UpdateServiceRequestStatusRequest{
		Status: "Under Review", Note: "Intake review started", AssignedTeamID: "TEAM-1",
	}, token)
	if statusRec.Code != http.StatusOK || decodeBody[domain.ServiceRequest](t, statusRec).AssignedTeamID != "TEAM-1" {
		t.Fatalf("update service request status returned %d: %s", statusRec.Code, statusRec.Body.String())
	}
	approveRec := doJSON(t, router, http.MethodPost, "/api/v1/service-requests/"+request.ID.String()+"/approve", nil, token)
	if approveRec.Code != http.StatusOK || decodeBody[domain.ServiceRequest](t, approveRec).Status != "Accepted" {
		t.Fatalf("approve service request returned %d: %s", approveRec.Code, approveRec.Body.String())
	}

	conversionRec := doJSON(t, router, http.MethodPost, "/api/v1/service-requests/"+request.ID.String()+"/convert", domain.ConvertServiceRequestRequest{
		WorkOrderType: "Corrective", ScheduledDate: "2026-12-15", ScheduledStart: "09:30",
	}, token)
	if conversionRec.Code != http.StatusCreated {
		t.Fatalf("convert service request returned %d: %s", conversionRec.Code, conversionRec.Body.String())
	}
	conversion := decodeBody[domain.ServiceRequestConversion](t, conversionRec)
	if conversion.ServiceRequest.Status != "Converted to WO" || conversion.ServiceRequest.LinkedWorkOrderID == nil ||
		*conversion.ServiceRequest.LinkedWorkOrderID != conversion.WorkOrderID {
		t.Fatalf("unexpected conversion response: %+v", conversion)
	}
	getWorkOrderRec := doJSON(t, router, http.MethodGet,
		"/api/v1/work-orders/"+conversion.WorkOrderID.String(), nil, token)
	if getWorkOrderRec.Code != http.StatusOK {
		t.Fatalf("get converted work order returned %d: %s", getWorkOrderRec.Code, getWorkOrderRec.Body.String())
	}
	convertedWorkOrder := decodeBody[domain.WorkOrder](t, getWorkOrderRec)
	if convertedWorkOrder.SourceRequestID == nil || *convertedWorkOrder.SourceRequestID != request.ID {
		t.Fatalf("converted work order is not linked to its request: %+v", convertedWorkOrder)
	}
	for _, path := range []string{
		"/api/v1/customers/" + customer.ID.String() + "/work-orders",
		"/api/v1/assets/" + asset.ID.String() + "/work-orders",
	} {
		relatedResponse := doJSON(t, router, http.MethodGet, path, nil, token)
		if relatedResponse.Code != http.StatusOK {
			t.Fatalf("list related work orders at %s returned %d: %s", path, relatedResponse.Code, relatedResponse.Body.String())
		}
		relatedOrders := decodeBody[[]domain.WorkOrder](t, relatedResponse)
		if len(relatedOrders) != 1 || relatedOrders[0].ID != conversion.WorkOrderID {
			t.Fatalf("related work orders at %s = %+v; want converted work order %s", path, relatedOrders, conversion.WorkOrderID)
		}
	}
	if duplicate := doJSON(t, router, http.MethodPost, "/api/v1/service-requests/"+request.ID.String()+"/convert", nil, token); duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate conversion returned %d; want 409", duplicate.Code)
	}

	for _, path := range []string{
		"/api/v1/customers/" + customer.ID.String() + "/service-requests",
		"/api/v1/assets/" + asset.ID.String() + "/service-requests",
	} {
		relatedRec := doJSON(t, router, http.MethodGet, path, nil, token)
		if relatedRec.Code != http.StatusOK {
			t.Errorf("list related requests at %s returned %d: %s", path, relatedRec.Code, relatedRec.Body.String())
			continue
		}
		related := decodeBody[[]domain.ServiceRequest](t, relatedRec)
		if len(related) != 1 || related[0].ID != request.ID {
			t.Errorf("related requests at %s = %+v; want %s", path, related, request.ID)
		}
	}

	historyRec := doJSON(t, router, http.MethodGet, "/api/v1/service-requests/"+request.ID.String()+"/history", nil, token)
	if historyRec.Code != http.StatusOK {
		t.Fatalf("get service request history returned %d: %s", historyRec.Code, historyRec.Body.String())
	}
	history := decodeBody[[]domain.ServiceRequestEvent](t, historyRec)
	if len(history) < 4 {
		t.Fatalf("expected request history to include mutations, got %d events", len(history))
	}

	cancelled := createRequest("Duplicate issue")
	deleteRec := doJSON(t, router, http.MethodDelete, "/api/v1/service-requests/"+cancelled.ID.String(), nil, token)
	if deleteRec.Code != http.StatusOK || decodeBody[domain.ServiceRequest](t, deleteRec).ArchivedAt == nil {
		t.Fatalf("archive service request returned %d: %s", deleteRec.Code, deleteRec.Body.String())
	}
	if getRec := doJSON(t, router, http.MethodGet, "/api/v1/service-requests/"+cancelled.ID.String(), nil, token); getRec.Code != http.StatusNotFound {
		t.Fatalf("archived request get returned %d; want 404", getRec.Code)
	}

	rejected := createRequest("Out of scope issue")
	rejectRec := doJSON(t, router, http.MethodPost, "/api/v1/service-requests/"+rejected.ID.String()+"/reject", domain.RejectServiceRequestRequest{
		Reason: "Outside contract coverage",
	}, token)
	if rejectRec.Code != http.StatusOK {
		t.Fatalf("reject service request returned %d: %s", rejectRec.Code, rejectRec.Body.String())
	}
	rejectedRequest := decodeBody[domain.ServiceRequest](t, rejectRec)
	if rejectedRequest.Status != "Rejected" || rejectedRequest.RejectionReason != "Outside contract coverage" {
		t.Fatalf("unexpected rejection result: %+v", rejectedRequest)
	}
}
