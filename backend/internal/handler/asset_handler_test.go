package handler_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

func TestAssetEndpointsLifecycle(t *testing.T) {
	router, superToken := setupTenantTestServer(t)
	registerRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Asset Test Tenant",
		FirstName:   "Tenant",
		LastName:    "Owner",
		Email:       "asset-owner@example.test",
		Password:    "OwnerPass123!",
	})
	tenant := decodeBody[domain.AuthResponse](t, registerRec)
	token := tenant.Tokens.AccessToken

	customerRec := doJSON(t, router, http.MethodPost, "/api/v1/customers", domain.CreateCustomerRequest{
		CompanyID: tenant.Company.ID.String(), Name: "Asset Customer", Type: "Business",
		PrimaryContact: "Site Contact", Phone: "+251911000000",
	}, superToken)
	if customerRec.Code != http.StatusCreated {
		t.Fatalf("create customer returned %d: %s", customerRec.Code, customerRec.Body.String())
	}
	customer := decodeBody[domain.Customer](t, customerRec)

	locationRec := doJSON(t, router, http.MethodPost, "/api/v1/locations", domain.CreateLocationRequest{
		CustomerID: customer.ID.String(), Name: "Asset Site", Tag: "Site",
	}, token)
	if locationRec.Code != http.StatusCreated {
		t.Fatalf("create location returned %d: %s", locationRec.Code, locationRec.Body.String())
	}
	location := decodeBody[domain.Location](t, locationRec)

	createRec := doJSON(t, router, http.MethodPost, "/api/v1/assets", domain.CreateAssetRequest{
		CustomerID: customer.ID.String(), LocationID: location.ID.String(), Name: "Backup Generator",
		Category: "Power Generation", Manufacturer: "Acme", Model: "G100", SerialNumber: "ASSET-100",
		InstallationDate: "04 Dec 2026",
	}, token)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create asset returned %d: %s", createRec.Code, createRec.Body.String())
	}
	asset := decodeBody[domain.Asset](t, createRec)

	locationAssetsRec := doJSON(t, router, http.MethodGet, "/api/v1/locations/"+location.ID.String()+"/assets", nil, token)
	if locationAssetsRec.Code != http.StatusOK {
		t.Fatalf("list location assets returned %d: %s", locationAssetsRec.Code, locationAssetsRec.Body.String())
	}
	var locationAssets []domain.Asset
	if err := json.Unmarshal(locationAssetsRec.Body.Bytes(), &locationAssets); err != nil {
		t.Fatalf("decode location assets: %v", err)
	}
	if len(locationAssets) != 1 || locationAssets[0].ID != asset.ID {
		t.Fatalf("unexpected location assets: %+v", locationAssets)
	}

	listRec := doJSON(t, router, http.MethodGet, "/api/v1/assets?search=asset-100", nil, token)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list assets returned %d: %s", listRec.Code, listRec.Body.String())
	}
	list := decodeBody[domain.AssetListResponse](t, listRec)
	if list.Total != 1 || len(list.Assets) != 1 || list.Assets[0].ID != asset.ID {
		t.Fatalf("unexpected asset list: %+v", list)
	}

	getRec := doJSON(t, router, http.MethodGet, "/api/v1/assets/"+asset.ID.String(), nil, token)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get asset returned %d: %s", getRec.Code, getRec.Body.String())
	}
	updatedName := "Backup Generator 2"
	updateRec := doJSON(t, router, http.MethodPatch, "/api/v1/assets/"+asset.ID.String(), map[string]string{
		"name": updatedName,
	}, token)
	if updateRec.Code != http.StatusOK || decodeBody[domain.Asset](t, updateRec).Name != updatedName {
		t.Fatalf("update asset returned %d: %s", updateRec.Code, updateRec.Body.String())
	}

	statusRec := doJSON(t, router, http.MethodPatch, "/api/v1/assets/"+asset.ID.String()+"/status", map[string]string{
		"status": "Decommissioned",
	}, token)
	if statusRec.Code != http.StatusOK || decodeBody[domain.Asset](t, statusRec).Status != "Decommissioned" {
		t.Fatalf("update asset status returned %d: %s", statusRec.Code, statusRec.Body.String())
	}

	for _, relation := range []string{"history", "work-orders", "service-requests"} {
		rec := doJSON(t, router, http.MethodGet, "/api/v1/assets/"+asset.ID.String()+"/"+relation, nil, token)
		if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
			t.Errorf("list asset %s returned %d: %s", relation, rec.Code, rec.Body.String())
		}
	}

	deleteRec := doJSON(t, router, http.MethodDelete, "/api/v1/assets/"+asset.ID.String(), nil, token)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("archive asset returned %d: %s", deleteRec.Code, deleteRec.Body.String())
	}
	archivedGet := doJSON(t, router, http.MethodGet, "/api/v1/assets/"+asset.ID.String(), nil, token)
	if archivedGet.Code != http.StatusNotFound {
		t.Fatalf("expected archived asset to be hidden, got %d", archivedGet.Code)
	}
	if got := doJSON(t, router, http.MethodGet, "/api/v1/assets/"+uuid.NewString(), nil, token).Code; got != http.StatusNotFound {
		t.Fatalf("unknown asset returned %d; want 404", got)
	}
}
