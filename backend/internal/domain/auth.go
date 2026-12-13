package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleManager    = "manager"
	RoleTechnician = "technician"
	RoleMember     = "member"
)

var (
	ErrEmailAlreadyExists         = errors.New("email already exists")
	ErrCompanySlugExists          = errors.New("company slug already exists")
	ErrInvalidCredentials         = errors.New("invalid email or password")
	ErrUserInactive               = errors.New("user account is inactive")
	ErrUserNotFound               = errors.New("user not found")
	ErrInvalidRefreshToken        = errors.New("invalid or expired refresh token")
	ErrRefreshTokenReused         = errors.New("refresh token reuse detected")
	ErrInvalidResetToken          = errors.New("invalid or expired password reset token")
	ErrInvalidCurrentPass         = errors.New("current password is incorrect")
	ErrSamePassword               = errors.New("new password must differ from current password")
	ErrValidation                 = errors.New("validation error")
	ErrInvalidRegistrationOTP     = errors.New("invalid or expired registration code")
	ErrRegistrationOTPRateLimited = errors.New("registration code was recently sent")
)

// ValidationError carries field-level validation issues.
type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

type Company struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Domain        string     `json:"domain"`
	City          string     `json:"city"`
	Industry      string     `json:"industry"`
	Plan          string     `json:"plan"`
	MonthlyFeeEtb int64      `json:"monthly_fee_etb"`
	SeatsUsed     int        `json:"seats_used"`
	SeatsTotal    int        `json:"seats_total"`
	Status        string     `json:"status"`
	BillingStatus string     `json:"billing_status"`
	RenewalDate   *time.Time `json:"renewal_date,omitempty"`
	OwnerName     string     `json:"owner_name"`
	OwnerEmail    string     `json:"owner_email"`
	OwnerPhone    string     `json:"owner_phone"`
	Branches      []string   `json:"branches"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CompanyID    uuid.UUID `json:"company_id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RefreshToken struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	TokenHash    string
	ExpiresAt    time.Time
	RevokedAt    *time.Time
	ReplacedByID *uuid.UUID
	UserAgent    string
	IPAddress    string
	CreatedAt    time.Time
}

type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// Request / Response DTOs

type RegisterRequest struct {
	CompanyName string `json:"company_name"`
	CompanySlug string `json:"company_slug,omitempty"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

type VerifyRegistrationRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type RegistrationOTPResponse struct {
	Message   string `json:"message"`
	Email     string `json:"email"`
	ExpiresIn int64  `json:"expires_in"`
}

type PendingRegistration struct {
	Email     string
	Company   Company
	User      User
	CodeHash  string
	ExpiresAt time.Time
	Attempts  int
	CreatedAt time.Time
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

type AuthResponse struct {
	User    User       `json:"user"`
	Company Company    `json:"company"`
	Tokens  AuthTokens `json:"tokens"`
}

type MeResponse struct {
	User    User    `json:"user"`
	Company Company `json:"company"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type CreateUserRequest struct {
	CompanyID string `json:"company_id,omitempty"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Role      string `json:"role"`
	IsActive  *bool  `json:"is_active,omitempty"`
}

type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Email     *string `json:"email,omitempty"`
	Role      *string `json:"role,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

type UpdateOwnProfileRequest struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Email     *string `json:"email,omitempty"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role"`
}

type UpdateUserStatusRequest struct {
	IsActive *bool  `json:"is_active,omitempty"`
	Status   string `json:"status,omitempty"`
}

type InviteUserRequest struct {
	CompanyID string `json:"company_id,omitempty"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
}

type UserFilter struct {
	CompanyID *uuid.UUID
	Search    string
	Role      string
	Status    string
	Limit     int
	Offset    int
}

type UserListResponse struct {
	Users []User `json:"users"`
	Total int    `json:"total"`
}
