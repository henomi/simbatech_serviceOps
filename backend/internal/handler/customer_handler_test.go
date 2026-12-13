package handler_test

import (
	"net/http"
	"testing"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestCustomerEndpointsLifecycle(t *testing.T) {
	router, superToken := setupTenantTestServer(t)

	registerRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Customer Test Tenant",
		FirstName:   "Tenant",
		LastName:    "Owner",
		Email:       "customer-owner@example.test",
		Password:    "OwnerPass123!",
	})
	tenant := decodeBody[domain.AuthResponse](t, registerRec)

	createRec := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		CompanyID: tenant.Company.ID.String(), Name: "Aster Bank", Type: "Business",
		Industry: "Finance", PrimaryContact: "Selam Bekele", Phone: "+251911000000",
		Email: "service@aster.example", City: "Addis Ababa",
	}, superToken)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create customer returned %d: %s", createRec.Code, createRec.Body.String())
	}
	customer := decodeBody[domain.Customer](t, createRec)

	listRec := doJSON(t, router, http.MethodGet, "/api/v1/customers?search=aster", nil, tenant.Tokens.AccessToken)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list customers returned %d: %s", listRec.Code, listRec.Body.String())
	}
	list := decodeBody[domain.CustomerListResponse](t, listRec)
	if list.Total != 1 || len(list.Customers) != 1 || list.Customers[0].ID != customer.ID {
		t.Fatalf("unexpected customer list: %+v", list)
	}

	getRec := doJSON(t, router, http.MethodGet, "/api/v1/customers/"+customer.ID.String(), nil, tenant.Tokens.AccessToken)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get customer returned %d: %s", getRec.Code, getRec.Body.String())
	}
	newCity := "Hawassa"
	updateRec := doJSON(t, router, http.MethodPatch, "/api/v1/customers/"+customer.ID.String(), map[string]string{
		"city": newCity,
	}, tenant.Tokens.AccessToken)
	if updateRec.Code != http.StatusOK || decodeBody[domain.Customer](t, updateRec).City != newCity {
		t.Fatalf("update customer returned %d: %s", updateRec.Code, updateRec.Body.String())
	}

	locationRec := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Aster HQ", Tag: "Primary",
		City: "Addis Ababa", Address: "Bole Road",
	}, tenant.Tokens.AccessToken)
	if locationRec.Code != http.StatusCreated {
		t.Fatalf("create customer location returned %d: %s", locationRec.Code, locationRec.Body.String())
	}
	location := decodeBody[domain.Location](t, locationRec)

	assetRec := doJSON(t, router, http.MethodPost, "/api/v1/assets", domain.CreateAssetRequest{
		CustomerID: customer.ID.String(), LocationID: location.ID.String(), Name: "Aster Generator",
		Category: "Power Generation", Manufacturer: "Acme", Model: "AG-100", SerialNumber: "ASTER-100",
	}, tenant.Tokens.AccessToken)
	if assetRec.Code != http.StatusCreated {
		t.Fatalf("create customer asset returned %d: %s", assetRec.Code, assetRec.Body.String())
	}
	asset := decodeBody[domain.Asset](t, assetRec)

	for _, relation := range []string{"locations", "assets", "service-requests", "work-orders"} {
		rec := doJSON(t, router, http.MethodGet, "/api/v1/customers/"+customer.ID.String()+"/"+relation, nil, tenant.Tokens.AccessToken)
		if rec.Code != http.StatusOK {
			t.Errorf("list customer %s returned %d: %s", relation, rec.Code, rec.Body.String())
		}
		if relation == "locations" {
			locations := decodeBody[[]domain.Location](t, rec)
			if len(locations) != 1 || locations[0].ID != location.ID {
				t.Errorf("customer location relation = %+v; want persisted location %s", locations, location.ID)
			}
		}
		if relation == "assets" {
			assets := decodeBody[[]domain.Asset](t, rec)
			if len(assets) != 1 || assets[0].ID != asset.ID {
				t.Errorf("customer asset relation = %+v; want persisted asset %s", assets, asset.ID)
			}
		}
	}

	deleteRec := doJSON(t, router, http.MethodDelete, "/api/v1/customers/"+customer.ID.String(), nil, tenant.Tokens.AccessToken)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("archive customer returned %d: %s", deleteRec.Code, deleteRec.Body.String())
	}
	archivedGet := doJSON(t, router, http.MethodGet, "/api/v1/customers/"+customer.ID.String(), nil, tenant.Tokens.AccessToken)
	if archivedGet.Code != http.StatusNotFound {
		t.Fatalf("expected archived customer to be hidden, got %d", archivedGet.Code)
	}
}
