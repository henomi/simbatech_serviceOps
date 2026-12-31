package handler_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/handler"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository/memory"
	"github.com/henomi/simbatech-serviceOps.git/internal/server"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
	"golang.org/x/crypto/bcrypt"
)

func setupTenantTestServer(t *testing.T) (http.Handler, string) {
	t.Helper()

	repo := memory.NewAuthMemoryRepository()
	notifier := &testNotifier{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	authSvc := service.NewAuthService(repo, notifier, service.AuthConfig{
		JWTSecret:       "test-secret-key-32-bytes-minimum",
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		ResetTokenTTL:   time.Hour,
		BcryptCost:      bcrypt.MinCost,
	})
	tenantSvc := service.NewTenantService(repo)
	userSvc := service.NewUserService(repo)
	customerRepo := memory.NewCustomerMemoryRepository()
	locationRepo := memory.NewLocationMemoryRepository(customerRepo)
	assetRepo := memory.NewAssetMemoryRepository(customerRepo, locationRepo)
	workOrderRepo := memory.NewWorkOrderMemoryRepository()
	requestRepo := memory.NewServiceRequestMemoryRepository(workOrderRepo)
	technicianRepo := memory.NewTechnicianMemoryRepository()
	teamRepo := memory.NewTeamMemoryRepository()
	scheduleRepo := memory.NewScheduleMemoryRepository(workOrderRepo)
	locationRepo.SetAssetRepository(assetRepo)
	customerSvc := service.NewCustomerService(customerRepo, locationRepo, assetRepo, requestRepo, workOrderRepo)
	locationSvc := service.NewLocationService(locationRepo)
	assetSvc := service.NewAssetService(assetRepo, requestRepo, workOrderRepo)
	workOrderSvc := service.NewWorkOrderService(workOrderRepo, customerRepo, locationRepo, assetRepo)
	serviceRequestSvc := service.NewServiceRequestService(requestRepo, customerRepo, locationRepo, assetRepo)
	technicianSvc := service.NewTechnicianService(technicianRepo, repo, workOrderRepo)
	teamSvc := service.NewTeamService(teamRepo, technicianRepo)
	scheduleSvc := service.NewScheduleService(scheduleRepo, workOrderRepo, technicianRepo)
	fieldOperationSvc := service.NewFieldOperationService(workOrderSvc, workOrderRepo)

	authHandler := handler.NewAuthHandler(authSvc, logger, 24*time.Hour, false)
	tenantHandler := handler.NewTenantHandler(tenantSvc, logger)
	userHandler := handler.NewUserHandler(userSvc, logger)
	customerHandler := handler.NewCustomerHandler(customerSvc, logger)
	locationHandler := handler.NewLocationHandler(locationSvc, logger)
	assetHandler := handler.NewAssetHandler(assetSvc, logger)
	serviceRequestHandler := handler.NewServiceRequestHandler(serviceRequestSvc, logger)
	workOrderHandler := handler.NewWorkOrderHandler(workOrderSvc, logger)
	technicianHandler := handler.NewTechnicianHandler(technicianSvc, logger)
	teamHandler := handler.NewTeamHandler(teamSvc, logger)
	scheduleHandler := handler.NewScheduleHandler(scheduleSvc, logger)
	fieldOperationHandler := handler.NewFieldOperationHandler(fieldOperationSvc, logger)
	healthHandler := handler.NewHealthHandler(nil)
	router := server.NewRouter(authSvc, authHandler, tenantHandler, userHandler, customerHandler, locationHandler, assetHandler, serviceRequestHandler, workOrderHandler, technicianHandler, teamHandler, scheduleHandler, fieldOperationHandler, healthHandler, []string{"http://localhost:5173"}, logger)

	// Seed a platform super_admin account and log in via HTTP to get a valid JWT.
	now := time.Now().UTC()
	hash, err := bcrypt.GenerateFromPassword([]byte("SuperAdmin123!"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash super admin password: %v", err)
	}
	platformCompanyID := uuid.New()
	if err := repo.RegisterCompanyAndAdmin(
		context.Background(),
		domain.Company{
			ID:            platformCompanyID,
			Name:          "ServiceOps Platform",
			Slug:          "serviceops-platform",
			Plan:          domain.PlanEnterprise,
			SeatsTotal:    100,
			Status:        domain.TenantStatusActive,
			BillingStatus: domain.BillingStatusPaid,
			Branches:      []string{},
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		domain.User{
			ID:           uuid.New(),
			CompanyID:    platformCompanyID,
			Email:        "superadmin@serviceops.et",
			PasswordHash: string(hash),
			FirstName:    "Dawit",
			LastName:     "Mekonnen",
			Role:         domain.RoleSuperAdmin,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	); err != nil {
		t.Fatalf("seed super admin: %v", err)
	}

	loginRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "superadmin@serviceops.et",
		Password: "SuperAdmin123!",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("super admin login failed (%d): %s", loginRec.Code, loginRec.Body.String())
	}
	loginRes := decodeBody[domain.AuthResponse](t, loginRec)
	return &testRouter{handler: router, notifier: notifier}, loginRes.Tokens.AccessToken
}

func TestTenantLifecycleAndPermissions(t *testing.T) {
	router, superToken := setupTenantTestServer(t)

	// Register a regular tenant org + admin via /auth/register
	regRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Abyssinia Power PLC",
		FirstName:   "Abebe",
		LastName:    "Tadesse",
		Email:       "abebe@abyssinia.et",
		Password:    "OwnerPass123!",
	})
	regRes := decodeBody[domain.AuthResponse](t, regRec)
	tenantAdminToken := regRes.Tokens.AccessToken
	registeredTenantID := regRes.Company.ID

	// 1. Platform admin creates another company via POST /api/v1/tenants
	createRec := doJSON(t, router, http.MethodPost, "/api/v1/tenants", domain.CreateTenantRequest{
		Name:          "Dashen Engineering PLC",
		Domain:        "dashen.serviceops.et",
		City:          "Addis Ababa",
		Industry:      "Standby Power",
		Plan:          domain.PlanEnterprise,
		MonthlyFeeEtb: 85000,
		SeatsTotal:    50,
		Status:        domain.TenantStatusPending,
		BillingStatus: domain.BillingStatusTrial,
		OwnerName:     "Bereket Teshome",
		OwnerEmail:    "bereket@dasheneng.et",
		OwnerPhone:    "+251911248900",
		Branches:      []string{"Addis Ababa HQ", "Adama Depot"},
	}, superToken)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create tenant, got %d: %s", createRec.Code, createRec.Body.String())
	}
	createdTenant := decodeBody[domain.Company](t, createRec)
	if createdTenant.Slug != "dashen-engineering-plc" || createdTenant.Status != domain.TenantStatusPending {
		t.Fatalf("unexpected created tenant: %+v", createdTenant)
	}

	// Non-super-admin cannot create or list tenants (403)
	forbidCreate := doJSON(t, router, http.MethodPost, "/api/v1/tenants", domain.CreateTenantRequest{Name: "Blocked Co"}, tenantAdminToken)
	if forbidCreate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 creating tenant as non-super-admin, got %d", forbidCreate.Code)
	}
	forbidList := doJSON(t, router, http.MethodGet, "/api/v1/tenants", nil, tenantAdminToken)
	if forbidList.Code != http.StatusForbidden {
		t.Fatalf("expected 403 listing tenants as non-super-admin, got %d", forbidList.Code)
	}

	// 2. Platform admin lists tenants with filter & search
	listRec := doJSON(t, router, http.MethodGet, "/api/v1/tenants?status=pending&search=dashen", nil, superToken)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list tenants, got %d: %s", listRec.Code, listRec.Body.String())
	}
	listRes := decodeBody[domain.TenantListResponse](t, listRec)
	if listRes.Total != 1 || len(listRes.Tenants) != 1 || listRes.Tenants[0].ID != createdTenant.ID {
		t.Fatalf("unexpected filtered tenant list: %+v", listRes)
	}

	// 3. Get company details: tenant admin can view own company, not another company
	ownGet := doJSON(t, router, http.MethodGet, "/api/v1/tenants/"+registeredTenantID.String(), nil, tenantAdminToken)
	if ownGet.Code != http.StatusOK {
		t.Fatalf("expected 200 viewing own tenant, got %d: %s", ownGet.Code, ownGet.Body.String())
	}
	otherGet := doJSON(t, router, http.MethodGet, "/api/v1/tenants/"+createdTenant.ID.String(), nil, tenantAdminToken)
	if otherGet.Code != http.StatusForbidden {
		t.Fatalf("expected 403 viewing other tenant, got %d", otherGet.Code)
	}

	// 4. Update company via PATCH /api/v1/tenants/{tenantId}
	newCity := "Hawassa"
	patchOwn := doJSON(t, router, http.MethodPatch, "/api/v1/tenants/"+registeredTenantID.String(), map[string]any{
		"city":     newCity,
		"industry": "HVAC & Generators",
		"branches": []string{"Hawassa Hub", "Adama"},
	}, tenantAdminToken)
	if patchOwn.Code != http.StatusOK {
		t.Fatalf("expected 200 patching own tenant, got %d: %s", patchOwn.Code, patchOwn.Body.String())
	}
	patchedOwn := decodeBody[domain.Company](t, patchOwn)
	if patchedOwn.City != newCity || len(patchedOwn.Branches) != 2 {
		t.Fatalf("unexpected patched tenant: %+v", patchedOwn)
	}

	// Tenant admin cannot alter subscription plan/billing
	forbidPlanPatch := doJSON(t, router, http.MethodPatch, "/api/v1/tenants/"+registeredTenantID.String(), map[string]any{
		"plan": "Enterprise",
	}, tenantAdminToken)
	if forbidPlanPatch.Code != http.StatusForbidden {
		t.Fatalf("expected 403 changing own plan as tenant admin, got %d", forbidPlanPatch.Code)
	}

	// 5. Get & Update company settings
	getSettingsRec := doJSON(t, router, http.MethodGet, "/api/v1/tenants/"+registeredTenantID.String()+"/settings", nil, tenantAdminToken)
	if getSettingsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 getting tenant settings, got %d: %s", getSettingsRec.Code, getSettingsRec.Body.String())
	}
	initialSettings := decodeBody[domain.TenantSettings](t, getSettingsRec)
	if initialSettings.DefaultCurrency != domain.CurrencyETB {
		t.Fatalf("expected default currency ETB, got %q", initialSettings.DefaultCurrency)
	}

	updatedName := "Abyssinia Power Solutions PLC"
	putSettingsRec := doJSON(t, router, http.MethodPut, "/api/v1/tenants/"+registeredTenantID.String()+"/settings", domain.UpdateTenantSettingsRequest{
		CompanyName:               &updatedName,
		TaxID:                     "TIN-0041982210",
		PrimaryCity:               "Addis Ababa",
		DefaultCurrency:           "USD",
		Timezone:                  "Africa/Addis_Ababa",
		WorkingHoursStart:         "08:00",
		WorkingHoursEnd:           "17:30",
		AutoAssignBySkill:         true,
		RequireCustomerSignOff:    true,
		NotifyOnSlaWarningMinutes: 45,
		TwoFactorRequired:         true,
	}, tenantAdminToken)
	if putSettingsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating tenant settings, got %d: %s", putSettingsRec.Code, putSettingsRec.Body.String())
	}
	updatedSettings := decodeBody[domain.TenantSettings](t, putSettingsRec)
	if updatedSettings.DefaultCurrency != "USD" || updatedSettings.CompanyName != updatedName || !updatedSettings.TwoFactorRequired {
		t.Fatalf("unexpected updated settings: %+v", updatedSettings)
	}

	// 6. Activate / Deactivate company via PATCH /api/v1/tenants/{tenantId}/status
	forbidStatus := doJSON(t, router, http.MethodPatch, "/api/v1/tenants/"+registeredTenantID.String()+"/status", domain.UpdateTenantStatusRequest{
		Status: domain.TenantStatusSuspended,
	}, tenantAdminToken)
	if forbidStatus.Code != http.StatusForbidden {
		t.Fatalf("expected 403 changing tenant status as non-super-admin, got %d", forbidStatus.Code)
	}

	deactivateRec := doJSON(t, router, http.MethodPatch, "/api/v1/tenants/"+registeredTenantID.String()+"/status", domain.UpdateTenantStatusRequest{
		Status: domain.TenantStatusDeactivated,
	}, superToken)
	if deactivateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deactivating tenant, got %d: %s", deactivateRec.Code, deactivateRec.Body.String())
	}
	deactivated := decodeBody[domain.Company](t, deactivateRec)
	if deactivated.Status != domain.TenantStatusDeactivated {
		t.Fatalf("expected status deactivated, got %q", deactivated.Status)
	}

	// Deactivated company blocks login, refresh, and /auth/me
	blockedLogin := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "abebe@abyssinia.et",
		Password: "OwnerPass123!",
	}, "")
	if blockedLogin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 logging into deactivated company, got %d", blockedLogin.Code)
	}
	blockedMe := doJSON(t, router, http.MethodGet, "/api/v1/auth/me", nil, tenantAdminToken)
	if blockedMe.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on /me for deactivated company, got %d", blockedMe.Code)
	}

	// Reactivate company restores access
	isActive := true
	reactivateRec := doJSON(t, router, http.MethodPatch, "/api/v1/tenants/"+registeredTenantID.String()+"/status", domain.UpdateTenantStatusRequest{
		IsActive: &isActive,
	}, superToken)
	if reactivateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 reactivating tenant, got %d: %s", reactivateRec.Code, reactivateRec.Body.String())
	}
	okLogin := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "abebe@abyssinia.et",
		Password: "OwnerPass123!",
	}, "")
	if okLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 logging in after reactivation, got %d: %s", okLogin.Code, okLogin.Body.String())
	}
}
