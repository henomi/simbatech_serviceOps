package handler_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestLocationEndpointsLifecycle(t *testing.T) {
	router, superToken := setupTenantTestServer(t)
	registerRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Location Test Tenant",
		FirstName:   "Tenant",
		LastName:    "Owner",
		Email:       "location-owner@example.test",
		Password:    "OwnerPass123!",
	})
	tenant := decodeBody[domain.AuthResponse](t, registerRec)

	customerRec := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		CompanyID: tenant.Company.ID.String(), Name: "Location Customer", Type: "Business",
		PrimaryContact: "Site Contact", Phone: "+251911000000",
	}, superToken)
	if customerRec.Code != http.StatusCreated {
		t.Fatalf("create customer returned %d: %s", customerRec.Code, customerRec.Body.String())
	}
	customer := decodeBody[domain.Customer](t, customerRec)

	createRec := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Addis Ababa HQ", Tag: "Primary",
		City: "Addis Ababa", Address: "Bole Road",
	}, tenant.Tokens.AccessToken)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create location returned %d: %s", createRec.Code, createRec.Body.String())
	}
	location := decodeBody[domain.Location](t, createRec)

	listRec := doJSON(t, router, http.MethodGet, "/api/v1/locations?customer_id="+customer.ID.String(), nil, tenant.Tokens.AccessToken)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list locations returned %d: %s", listRec.Code, listRec.Body.String())
	}
	list := decodeBody[domain.LocationListResponse](t, listRec)
	if list.Total != 1 || len(list.Locations) != 1 || list.Locations[0].ID != location.ID {
		t.Fatalf("unexpected location list: %+v", list)
	}

	getRec := doJSON(t, router, http.MethodGet, "/api/v1/locations/"+location.ID.String(), nil, tenant.Tokens.AccessToken)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get location returned %d: %s", getRec.Code, getRec.Body.String())
	}
	newCity := "Hawassa"
	updateRec := doJSON(t, router, http.MethodPatch, "/api/v1/locations/"+location.ID.String(), map[string]string{
		"city": newCity,
	}, tenant.Tokens.AccessToken)
	if updateRec.Code != http.StatusOK || decodeBody[domain.Location](t, updateRec).City != newCity {
		t.Fatalf("update location returned %d: %s", updateRec.Code, updateRec.Body.String())
	}

	assetsRec := doJSON(t, router, http.MethodGet, "/api/v1/locations/"+location.ID.String()+"/assets", nil, tenant.Tokens.AccessToken)
	if assetsRec.Code != http.StatusOK || assetsRec.Body.String() != "[]\n" {
		t.Fatalf("list location assets returned %d: %s", assetsRec.Code, assetsRec.Body.String())
	}

	deleteRec := doJSON(t, router, http.MethodDelete, "/api/v1/locations/"+location.ID.String(), nil, tenant.Tokens.AccessToken)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("archive location returned %d: %s", deleteRec.Code, deleteRec.Body.String())
	}
	archivedGet := doJSON(t, router, http.MethodGet, "/api/v1/locations/"+location.ID.String(), nil, tenant.Tokens.AccessToken)
	if archivedGet.Code != http.StatusNotFound {
		t.Fatalf("expected archived location to be hidden, got %d", archivedGet.Code)
	}
	if got := doJSON(t, router, http.MethodGet, "/api/v1/locations/"+uuid.NewString(), nil, tenant.Tokens.AccessToken).Code; got != http.StatusNotFound {
		t.Fatalf("unknown location returned %d; want 404", got)
	}
}
