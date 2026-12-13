package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	jwtIssuer         = "simbatech-serviceops"
	minPasswordLength = 8
	maxPasswordLength = 72 // bcrypt hard limit
)

var slugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// SessionMetadata captures request metadata for refresh tokens.
type SessionMetadata struct {
	UserAgent string
	IPAddress string
}

// AccessClaims holds authenticated identity fields extracted from a JWT access token.
type AccessClaims struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID
	Email     string
	Role      string
}

type jwtCustomClaims struct {
	CompanyID string `json:"cid"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	jwt.RegisteredClaims
}

// PasswordResetNotifier delivers password reset tokens (e.g., email sender or dev logger).
type PasswordResetNotifier interface {
	SendPasswordReset(ctx context.Context, user domain.User, rawToken string, expiresAt time.Time) error
}

// LogResetNotifier logs password reset tokens for local development when no SMTP provider is configured.
type LogResetNotifier struct {
	Logger *slog.Logger
}

func (n LogResetNotifier) SendPasswordReset(_ context.Context, user domain.User, rawToken string, expiresAt time.Time) error {
	logger := n.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Info("password reset token generated",
		"user_id", user.ID,
		"email", user.Email,
		"expires_at", expiresAt.UTC().Format(time.RFC3339),
		"reset_token", rawToken,
	)
	return nil
}

func (n LogResetNotifier) SendRegistrationOTP(_ context.Context, email, code string, expiresAt time.Time) error {
	logger := n.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Warn("registration verification code generated; log delivery is for development only",
		"email", email, "code", code, "expires_at", expiresAt.UTC().Format(time.RFC3339))
	return nil
}

// AuthConfig configures token lifetimes, signing secret, and password hashing cost.
type AuthConfig struct {
	JWTSecret                  string
	AccessTokenTTL             time.Duration
	RefreshTokenTTL            time.Duration
	ResetTokenTTL              time.Duration
	RegistrationOTPTTL         time.Duration
	RegistrationOTPMaxAttempts int
	BcryptCost                 int
}

type AuthService struct {
	repo             repository.AuthRepository
	registrationRepo repository.RegistrationRepository
	notifier         PasswordResetNotifier
	cfg              AuthConfig
	now              func() time.Time
}

func NewAuthService(repo repository.AuthRepository, notifier PasswordResetNotifier, cfg AuthConfig) *AuthService {
	if notifier == nil {
		notifier = LogResetNotifier{Logger: slog.Default()}
	}
	if cfg.BcryptCost == 0 {
		cfg.BcryptCost = bcrypt.DefaultCost
	}
	if cfg.AccessTokenTTL <= 0 {
		cfg.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.RefreshTokenTTL <= 0 {
		cfg.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if cfg.ResetTokenTTL <= 0 {
		cfg.ResetTokenTTL = time.Hour
	}
	if cfg.RegistrationOTPTTL <= 0 {
		cfg.RegistrationOTPTTL = 10 * time.Minute
	}
	if cfg.RegistrationOTPMaxAttempts <= 0 {
		cfg.RegistrationOTPMaxAttempts = 5
	}
	registrationRepo, _ := repo.(repository.RegistrationRepository)
	return &AuthService{
		repo: repo, registrationRepo: registrationRepo, notifier: notifier, cfg: cfg, now: time.Now,
	}
}

func (s *AuthService) Register(ctx context.Context, req domain.RegisterRequest) (domain.RegistrationOTPResponse, error) {
	fields := make(map[string]string)

	companyName := strings.TrimSpace(req.CompanyName)
	if companyName == "" {
		fields["company_name"] = "company_name is required"
	}

	firstName := strings.TrimSpace(req.FirstName)
	if firstName == "" {
		fields["first_name"] = "first_name is required"
	}

	lastName := strings.TrimSpace(req.LastName)
	if lastName == "" {
		fields["last_name"] = "last_name is required"
	}

	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		fields["email"] = "valid email is required"
	}

	if msg := validatePassword(req.Password); msg != "" {
		fields["password"] = msg
	}

	slugSource := req.CompanySlug
	if strings.TrimSpace(slugSource) == "" {
		slugSource = companyName
	}
	slug := slugify(slugSource)
	if slug == "" {
		fields["company_slug"] = "valid company_slug is required"
	}

	if len(fields) > 0 {
		return domain.RegistrationOTPResponse{}, &domain.ValidationError{
			Message: "invalid registration input",
			Fields:  fields,
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.cfg.BcryptCost)
	if err != nil {
		return domain.RegistrationOTPResponse{}, fmt.Errorf("hash password: %w", err)
	}

	now := s.now().UTC()
	company := domain.Company{
		ID:            uuid.New(),
		Name:          companyName,
		Slug:          slug,
		Plan:          domain.PlanStarter,
		SeatsUsed:     1,
		SeatsTotal:    10,
		Status:        domain.TenantStatusActive,
		BillingStatus: domain.BillingStatusTrial,
		OwnerName:     firstName + " " + lastName,
		OwnerEmail:    email,
		Branches:      []string{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	admin := domain.User{
		ID:           uuid.New(),
		CompanyID:    company.ID,
		Email:        email,
		PasswordHash: string(hash),
		FirstName:    firstName,
		LastName:     lastName,
		Role:         domain.RoleAdmin,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if s.registrationRepo == nil {
		return domain.RegistrationOTPResponse{}, errors.New("registration verification repository is not configured")
	}
	notifier, ok := s.notifier.(RegistrationOTPNotifier)
	if !ok {
		return domain.RegistrationOTPResponse{}, errors.New("registration verification email sender is not configured")
	}
	code, err := generateRegistrationCode()
	if err != nil {
		return domain.RegistrationOTPResponse{}, err
	}
	expiresAt := now.Add(s.cfg.RegistrationOTPTTL)
	pending := domain.PendingRegistration{
		Email: email, Company: company, User: admin,
		CodeHash:  s.registrationCodeHash(email, code),
		ExpiresAt: expiresAt, CreatedAt: now,
	}
	if err := s.registrationRepo.CreatePendingRegistration(ctx, pending, now); err != nil {
		return domain.RegistrationOTPResponse{}, err
	}
	if err := notifier.SendRegistrationOTP(ctx, email, code, expiresAt); err != nil {
		if deleteErr := s.registrationRepo.DeletePendingRegistration(ctx, email); deleteErr != nil {
			return domain.RegistrationOTPResponse{}, fmt.Errorf("send registration verification email: %w (also failed to remove pending registration: %v)", err, deleteErr)
		}
		return domain.RegistrationOTPResponse{}, fmt.Errorf("send registration verification email: %w", err)
	}
	return domain.RegistrationOTPResponse{
		Message: "verification code sent to your email", Email: email,
		ExpiresIn: int64(s.cfg.RegistrationOTPTTL.Seconds()),
	}, nil
}

func (s *AuthService) VerifyRegistration(
	ctx context.Context,
	req domain.VerifyRegistrationRequest,
	meta SessionMetadata,
) (domain.AuthResponse, error) {
	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		return domain.AuthResponse{}, &domain.ValidationError{
			Message: "invalid registration verification input",
			Fields:  map[string]string{"email": "valid email is required"},
		}
	}
	code := strings.TrimSpace(req.Code)
	if len(code) != 6 || !isNumeric(code) {
		return domain.AuthResponse{}, &domain.ValidationError{
			Message: "invalid registration verification input",
			Fields:  map[string]string{"code": "code must be a 6-digit number"},
		}
	}
	if s.registrationRepo == nil {
		return domain.AuthResponse{}, errors.New("registration verification repository is not configured")
	}
	now := s.now().UTC()
	company, user, err := s.registrationRepo.CompletePendingRegistration(
		ctx, email, s.registrationCodeHash(email, code), now, s.cfg.RegistrationOTPMaxAttempts,
	)
	if err != nil {
		return domain.AuthResponse{}, err
	}
	tokens, err := s.issueSession(ctx, user, meta, now)
	if err != nil {
		return domain.AuthResponse{}, err
	}
	return domain.AuthResponse{User: user, Company: company, Tokens: tokens}, nil
}

func (s *AuthService) registrationCodeHash(email, code string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.JWTSecret))
	_, _ = mac.Write([]byte(email + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateRegistrationCode() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("generate registration verification code: %w", err)
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func isNumeric(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func (s *AuthService) Login(ctx context.Context, req domain.LoginRequest, meta SessionMetadata) (domain.AuthResponse, error) {
	fields := make(map[string]string)
	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		fields["email"] = "valid email is required"
	}
	if req.Password == "" {
		fields["password"] = "password is required"
	}
	if len(fields) > 0 {
		return domain.AuthResponse{}, &domain.ValidationError{
			Message: "invalid login input",
			Fields:  fields,
		}
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.AuthResponse{}, domain.ErrInvalidCredentials
		}
		return domain.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return domain.AuthResponse{}, domain.ErrInvalidCredentials
	}
	if !user.IsActive {
		return domain.AuthResponse{}, domain.ErrUserInactive
	}

	_, company, err := s.repo.GetUserWithCompanyByID(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}
	if company.Status != "" && company.Status != domain.TenantStatusActive {
		return domain.AuthResponse{}, domain.ErrTenantInactive
	}

	now := s.now().UTC()
	tokens, err := s.issueSession(ctx, user, meta, now)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{
		User:    user,
		Company: company,
		Tokens:  tokens,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return &domain.ValidationError{
			Message: "refresh_token is required",
			Fields:  map[string]string{"refresh_token": "refresh_token is required"},
		}
	}
	return s.repo.RevokeRefreshTokenByHash(ctx, hashToken(trimmed), s.now().UTC())
}

func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string, meta SessionMetadata) (domain.AuthResponse, error) {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return domain.AuthResponse{}, &domain.ValidationError{
			Message: "refresh_token is required",
			Fields:  map[string]string{"refresh_token": "refresh_token is required"},
		}
	}

	now := s.now().UTC()
	stored, err := s.repo.GetRefreshTokenByHash(ctx, hashToken(trimmed))
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInvalidRefreshToken
	}

	if stored.RevokedAt != nil {
		// Reuse of a rotated/revoked token invalidates all sessions for the user.
		_ = s.repo.RevokeAllUserRefreshTokens(ctx, stored.UserID, now)
		return domain.AuthResponse{}, domain.ErrRefreshTokenReused
	}
	if !stored.ExpiresAt.After(now) {
		return domain.AuthResponse{}, domain.ErrInvalidRefreshToken
	}

	user, company, err := s.repo.GetUserWithCompanyByID(ctx, stored.UserID)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInvalidRefreshToken
	}
	if !user.IsActive {
		return domain.AuthResponse{}, domain.ErrUserInactive
	}
	if company.Status != "" && company.Status != domain.TenantStatusActive {
		return domain.AuthResponse{}, domain.ErrTenantInactive
	}

	newRawRefresh, newHash, err := generateOpaqueToken()
	if err != nil {
		return domain.AuthResponse{}, err
	}

	newToken := domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: newHash,
		ExpiresAt: now.Add(s.cfg.RefreshTokenTTL),
		UserAgent: meta.UserAgent,
		IPAddress: meta.IPAddress,
		CreatedAt: now,
	}

	if err := s.repo.RotateRefreshToken(ctx, stored.ID, newToken, now); err != nil {
		if errors.Is(err, domain.ErrRefreshTokenReused) {
			_ = s.repo.RevokeAllUserRefreshTokens(ctx, stored.UserID, now)
		}
		return domain.AuthResponse{}, err
	}

	accessToken, err := s.signAccessToken(user, now)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{
		User:    user,
		Company: company,
		Tokens: domain.AuthTokens{
			AccessToken:  accessToken,
			RefreshToken: newRawRefresh,
			TokenType:    "Bearer",
			ExpiresIn:    int64(s.cfg.AccessTokenTTL.Seconds()),
		},
	}, nil
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (domain.MeResponse, error) {
	user, company, err := s.repo.GetUserWithCompanyByID(ctx, userID)
	if err != nil {
		return domain.MeResponse{}, err
	}
	if !user.IsActive {
		return domain.MeResponse{}, domain.ErrUserInactive
	}
	if company.Status != "" && company.Status != domain.TenantStatusActive {
		return domain.MeResponse{}, domain.ErrTenantInactive
	}
	return domain.MeResponse{
		User:    user,
		Company: company,
	}, nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, req domain.ForgotPasswordRequest) error {
	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		return &domain.ValidationError{
			Message: "valid email is required",
			Fields:  map[string]string{"email": "valid email is required"},
		}
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// Do not reveal whether the email exists.
			return nil
		}
		return err
	}
	if !user.IsActive {
		return nil
	}

	rawToken, tokenHash, err := generateOpaqueToken()
	if err != nil {
		return err
	}

	now := s.now().UTC()
	resetToken := domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: now.Add(s.cfg.ResetTokenTTL),
		CreatedAt: now,
	}

	if err := s.repo.ReplacePasswordResetToken(ctx, resetToken, now); err != nil {
		return err
	}

	return s.notifier.SendPasswordReset(ctx, user, rawToken, resetToken.ExpiresAt)
}

func (s *AuthService) ResetPassword(ctx context.Context, req domain.ResetPasswordRequest) error {
	fields := make(map[string]string)
	token := strings.TrimSpace(req.Token)
	if token == "" {
		fields["token"] = "token is required"
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		fields["new_password"] = msg
	}
	if len(fields) > 0 {
		return &domain.ValidationError{
			Message: "invalid reset password input",
			Fields:  fields,
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), s.cfg.BcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.repo.ConsumePasswordResetTokenAndUpdatePassword(ctx, hashToken(token), string(hash), s.now().UTC())
	return err
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req domain.ChangePasswordRequest) error {
	fields := make(map[string]string)
	if req.CurrentPassword == "" {
		fields["current_password"] = "current_password is required"
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		fields["new_password"] = msg
	}
	if len(fields) > 0 {
		return &domain.ValidationError{
			Message: "invalid change password input",
			Fields:  fields,
		}
	}
	if req.CurrentPassword == req.NewPassword {
		return domain.ErrSamePassword
	}

	user, _, err := s.repo.GetUserWithCompanyByID(ctx, userID)
	if err != nil {
		return err
	}
	if !user.IsActive {
		return domain.ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return domain.ErrInvalidCurrentPass
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), s.cfg.BcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := s.now().UTC()
	if err := s.repo.UpdateUserPassword(ctx, userID, string(hash), now); err != nil {
		return err
	}
	return s.repo.RevokeAllUserRefreshTokens(ctx, userID, now)
}

func (s *AuthService) ParseAccessToken(tokenString string) (AccessClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&jwtCustomClaims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(s.cfg.JWTSecret), nil
		},
		jwt.WithIssuer(jwtIssuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return AccessClaims{}, errors.New("invalid access token")
	}

	claims, ok := token.Claims.(*jwtCustomClaims)
	if !ok {
		return AccessClaims{}, errors.New("invalid access token claims")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return AccessClaims{}, errors.New("invalid subject claim")
	}
	companyID, err := uuid.Parse(claims.CompanyID)
	if err != nil {
		return AccessClaims{}, errors.New("invalid company claim")
	}

	return AccessClaims{
		UserID:    userID,
		CompanyID: companyID,
		Email:     claims.Email,
		Role:      claims.Role,
	}, nil
}

func (s *AuthService) issueSession(ctx context.Context, user domain.User, meta SessionMetadata, now time.Time) (domain.AuthTokens, error) {
	accessToken, err := s.signAccessToken(user, now)
	if err != nil {
		return domain.AuthTokens{}, err
	}

	rawRefresh, refreshHash, err := generateOpaqueToken()
	if err != nil {
		return domain.AuthTokens{}, err
	}

	refreshRecord := domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: now.Add(s.cfg.RefreshTokenTTL),
		UserAgent: meta.UserAgent,
		IPAddress: meta.IPAddress,
		CreatedAt: now,
	}

	if err := s.repo.CreateRefreshToken(ctx, refreshRecord); err != nil {
		return domain.AuthTokens{}, err
	}

	return domain.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.cfg.AccessTokenTTL.Seconds()),
	}, nil
}

func (s *AuthService) signAccessToken(user domain.User, now time.Time) (string, error) {
	claims := jwtCustomClaims{
		CompanyID: user.CompanyID.String(),
		Email:     user.Email,
		Role:      user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			Issuer:    jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

func generateOpaqueToken() (raw string, hashed string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate random token: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeAndValidateEmail(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return "", errors.New("empty email")
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", errors.New("invalid email")
	}
	return trimmed, nil
}

func validatePassword(password string) string {
	if len(password) < minPasswordLength {
		return fmt.Sprintf("password must be at least %d characters", minPasswordLength)
	}
	if len([]byte(password)) > maxPasswordLength {
		return fmt.Sprintf("password must not exceed %d bytes", maxPasswordLength)
	}
	return ""
}

func slugify(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	cleaned := slugNonAlnum.ReplaceAllString(lower, "-")
	return strings.Trim(cleaned, "-")
}
