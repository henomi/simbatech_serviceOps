package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/handler"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository/memory"
	"github.com/henomi/simbatech-serviceOps.git/internal/server"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type capturedReset struct {
	Email string
	Token string
}

type capturedRegistrationCode struct {
	Email string
	Code  string
}

type testNotifier struct {
	sent              []capturedReset
	registrationCodes []capturedRegistrationCode
}

func (n *testNotifier) SendRegistrationOTP(_ context.Context, email, code string, _ time.Time) error {
	n.registrationCodes = append(n.registrationCodes, capturedRegistrationCode{Email: email, Code: code})
	return nil
}

func (n *testNotifier) SendPasswordReset(_ context.Context, user domain.User, rawToken string, _ time.Time) error {
	n.sent = append(n.sent, capturedReset{Email: user.Email, Token: rawToken})
	return nil
}

type testRouter struct {
	handler  http.Handler
	notifier *testNotifier
}

func (r *testRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.handler.ServeHTTP(w, req)
}

func setupTestServer() (http.Handler, *testNotifier) {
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
	locationRepo.SetAssetRepository(assetRepo)
	customerSvc := service.NewCustomerService(customerRepo, locationRepo, assetRepo, requestRepo, workOrderRepo)
	locationSvc := service.NewLocationService(locationRepo)
	assetSvc := service.NewAssetService(assetRepo, requestRepo, workOrderRepo)
	workOrderSvc := service.NewWorkOrderService(workOrderRepo, customerRepo, locationRepo, assetRepo)
	serviceRequestSvc := service.NewServiceRequestService(requestRepo, customerRepo, locationRepo, assetRepo)
	technicianRepo := memory.NewTechnicianMemoryRepository()
	teamRepo := memory.NewTeamMemoryRepository()
	scheduleRepo := memory.NewScheduleMemoryRepository(workOrderRepo)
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
	return &testRouter{handler: router, notifier: notifier}, notifier
}

func registerTestOrganization(t *testing.T, router http.Handler, req domain.RegisterRequest) *httptest.ResponseRecorder {
	t.Helper()
	started := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", req, "")
	if started.Code != http.StatusAccepted {
		t.Fatalf("register organization returned %d: %s", started.Code, started.Body.String())
	}
	testServer, ok := router.(*testRouter)
	if !ok {
		t.Fatal("test router does not expose the registration notifier")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	var code string
	for i := len(testServer.notifier.registrationCodes) - 1; i >= 0; i-- {
		if testServer.notifier.registrationCodes[i].Email == email {
			code = testServer.notifier.registrationCodes[i].Code
			break
		}
	}
	if code == "" {
		t.Fatalf("registration code was not delivered to test notifier for %s", email)
	}
	verified := doJSON(t, router, http.MethodPost, "/api/v1/auth/verify-registration",
		domain.VerifyRegistrationRequest{Email: email, Code: code}, "")
	if verified.Code != http.StatusOK {
		t.Fatalf("verify registration returned %d: %s", verified.Code, verified.Body.String())
	}
	return verified
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, bearer string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal response (%d %s): %v", rec.Code, rec.Body.String(), err)
	}
	return out
}

func TestRegisterLoginMeRefreshLogoutFlow(t *testing.T) {
	router, notifier := setupTestServer()

	// 1. Register company and first admin
	registerReq := domain.RegisterRequest{
		CompanyName: "Simba Tech",
		FirstName:   "Abebe",
		LastName:    "Kebede",
		Email:       "Admin@SimbaTech.io",
		Password:    "StrongPass123!",
	}
	startRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", registerReq, "")
	if startRec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 on register, got %d: %s", startRec.Code, startRec.Body.String())
	}
	if response := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email: "admin@simbatech.io", Password: "StrongPass123!",
	}, ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("unverified account login returned %d; want 401", response.Code)
	}
	if len(notifier.registrationCodes) != 1 {
		t.Fatalf("expected one registration code notification, got %d", len(notifier.registrationCodes))
	}
	wrongCode := "000000"
	if notifier.registrationCodes[0].Code == wrongCode {
		wrongCode = "000001"
	}
	if response := doJSON(t, router, http.MethodPost, "/api/v1/auth/verify-registration",
		domain.VerifyRegistrationRequest{Email: "admin@simbatech.io", Code: wrongCode}, ""); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid verification code returned %d; want 400", response.Code)
	}
	regRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/verify-registration",
		domain.VerifyRegistrationRequest{Email: "admin@simbatech.io", Code: notifier.registrationCodes[0].Code}, "")
	if regRec.Code != http.StatusOK {
		t.Fatalf("expected 200 after verification, got %d: %s", regRec.Code, regRec.Body.String())
	}

	regRes := decodeBody[domain.AuthResponse](t, regRec)
	if regRes.User.Role != domain.RoleAdmin {
		t.Fatalf("expected role %q, got %q", domain.RoleAdmin, regRes.User.Role)
	}
	if regRes.User.Email != "admin@simbatech.io" {
		t.Fatalf("expected lowercased email, got %q", regRes.User.Email)
	}
	if regRes.Company.Slug != "simba-tech" {
		t.Fatalf("expected slug simba-tech, got %q", regRes.Company.Slug)
	}
	if regRes.Tokens.AccessToken == "" || regRes.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}

	// Duplicate email returns 409
	dupRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", domain.RegisterRequest{
		CompanyName: "Other Co",
		FirstName:   "A",
		LastName:    "B",
		Email:       "admin@simbatech.io",
		Password:    "StrongPass123!",
	}, "")
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate email, got %d", dupRec.Code)
	}

	// 2. Get /me with access token
	meRec := doJSON(t, router, http.MethodGet, "/api/v1/auth/me", nil, regRes.Tokens.AccessToken)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /me, got %d: %s", meRec.Code, meRec.Body.String())
	}
	meRes := decodeBody[domain.MeResponse](t, meRec)
	if meRes.User.ID != regRes.User.ID || meRes.Company.ID != regRes.Company.ID {
		t.Fatalf("unexpected /me payload: %+v", meRes)
	}

	// /me without token returns 401
	unauthRec := doJSON(t, router, http.MethodGet, "/api/v1/auth/me", nil, "")
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated /me, got %d", unauthRec.Code)
	}

	// 3. Login with wrong password returns 401
	badLogin := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "admin@simbatech.io",
		Password: "WrongPassword",
	}, "")
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad login, got %d", badLogin.Code)
	}

	// 4. Login with valid credentials
	loginRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "admin@simbatech.io",
		Password: "StrongPass123!",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
	loginRes := decodeBody[domain.AuthResponse](t, loginRec)

	// 5. Refresh rotates refresh token
	refreshRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", domain.RefreshRequest{
		RefreshToken: loginRes.Tokens.RefreshToken,
	}, "")
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on refresh, got %d: %s", refreshRec.Code, refreshRec.Body.String())
	}
	refreshRes := decodeBody[domain.AuthResponse](t, refreshRec)
	if refreshRes.Tokens.RefreshToken == loginRes.Tokens.RefreshToken {
		t.Fatal("expected refresh token rotation to produce a new token")
	}

	// Replaying the old rotated refresh token triggers reuse detection and revokes all user sessions
	replayRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", domain.RefreshRequest{
		RefreshToken: loginRes.Tokens.RefreshToken,
	}, "")
	if replayRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on replayed refresh token, got %d", replayRec.Code)
	}
	afterReplayRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", domain.RefreshRequest{
		RefreshToken: refreshRes.Tokens.RefreshToken,
	}, "")
	if afterReplayRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on rotated token after reuse detection, got %d", afterReplayRec.Code)
	}

	// 6. Logout via cookie revokes the register refresh token
	var refreshCookie *http.Cookie
	for _, c := range regRec.Result().Cookies() {
		if c.Name == "refresh_token" {
			refreshCookie = c
		}
	}
	if refreshCookie == nil {
		t.Fatal("expected refresh_token cookie from register")
	}

	logoutRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/logout", nil, "", refreshCookie)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d: %s", logoutRec.Code, logoutRec.Body.String())
	}

	afterLogoutRefresh := doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", domain.RefreshRequest{
		RefreshToken: regRes.Tokens.RefreshToken,
	}, "")
	if afterLogoutRefresh.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 refreshing logged-out token, got %d", afterLogoutRefresh.Code)
	}
}

func TestForgotResetAndChangePasswordFlow(t *testing.T) {
	router, notifier := setupTestServer()

	regRec := registerTestOrganization(t, router, domain.RegisterRequest{
		CompanyName: "Ops Corp",
		FirstName:   "Sara",
		LastName:    "Tadesse",
		Email:       "sara@opscorp.com",
		Password:    "InitialPass123!",
	})
	regRes := decodeBody[domain.AuthResponse](t, regRec)

	// Unknown email still returns 200 without generating a reset notification
	unknownForgot := doJSON(t, router, http.MethodPost, "/api/v1/auth/forgot-password", domain.ForgotPasswordRequest{
		Email: "nobody@opscorp.com",
	}, "")
	if unknownForgot.Code != http.StatusOK {
		t.Fatalf("expected 200 on unknown forgot-password, got %d", unknownForgot.Code)
	}
	if len(notifier.sent) != 0 {
		t.Fatalf("expected 0 sent reset tokens, got %d", len(notifier.sent))
	}

	// Known email generates reset token
	forgotRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/forgot-password", domain.ForgotPasswordRequest{
		Email: "sara@opscorp.com",
	}, "")
	if forgotRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on forgot-password, got %d", forgotRec.Code)
	}
	if len(notifier.sent) != 1 {
		t.Fatalf("expected 1 sent reset token, got %d", len(notifier.sent))
	}
	resetToken := notifier.sent[0].Token

	// Reset password
	resetRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/reset-password", domain.ResetPasswordRequest{
		Token:       resetToken,
		NewPassword: "ResetPass456!",
	}, "")
	if resetRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on reset-password, got %d: %s", resetRec.Code, resetRec.Body.String())
	}

	// Reusing reset token fails
	reuseReset := doJSON(t, router, http.MethodPost, "/api/v1/auth/reset-password", domain.ResetPasswordRequest{
		Token:       resetToken,
		NewPassword: "AnotherPass789!",
	}, "")
	if reuseReset.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 reusing reset token, got %d", reuseReset.Code)
	}

	// Prior refresh token was revoked on password reset
	oldRefresh := doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", domain.RefreshRequest{
		RefreshToken: regRes.Tokens.RefreshToken,
	}, "")
	if oldRefresh.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for refresh token after password reset, got %d", oldRefresh.Code)
	}

	// Login with reset password works
	loginRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "sara@opscorp.com",
		Password: "ResetPass456!",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 logging in with reset password, got %d", loginRec.Code)
	}
	loginRes := decodeBody[domain.AuthResponse](t, loginRec)

	// Change password: wrong current password rejected
	badChange := doJSON(t, router, http.MethodPost, "/api/v1/auth/change-password", domain.ChangePasswordRequest{
		CurrentPassword: "WrongCurrentPass",
		NewPassword:     "FinalPass789!",
	}, loginRes.Tokens.AccessToken)
	if badChange.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong current password, got %d", badChange.Code)
	}

	// Change password: same password rejected
	sameChange := doJSON(t, router, http.MethodPost, "/api/v1/auth/change-password", domain.ChangePasswordRequest{
		CurrentPassword: "ResetPass456!",
		NewPassword:     "ResetPass456!",
	}, loginRes.Tokens.AccessToken)
	if sameChange.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on same password, got %d", sameChange.Code)
	}

	// Change password: valid
	changeRec := doJSON(t, router, http.MethodPost, "/api/v1/auth/change-password", domain.ChangePasswordRequest{
		CurrentPassword: "ResetPass456!",
		NewPassword:     "FinalPass789!",
	}, loginRes.Tokens.AccessToken)
	if changeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on change-password, got %d: %s", changeRec.Code, changeRec.Body.String())
	}

	// Login with final password succeeds
	finalLogin := doJSON(t, router, http.MethodPost, "/api/v1/auth/login", domain.LoginRequest{
		Email:    "sara@opscorp.com",
		Password: "FinalPass789!",
	}, "")
	if finalLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 logging in with final password, got %d", finalLogin.Code)
	}
}
