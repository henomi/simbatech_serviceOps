package postgres

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewAuthPostgresRepository(pool *pgxpool.Pool) *AuthPostgresRepository {
	return &AuthPostgresRepository{pool: pool}
}

func (r *AuthPostgresRepository) RegisterCompanyAndAdmin(ctx context.Context, company domain.Company, admin domain.User) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin register tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertCompanyAndAdmin(ctx, tx, company, admin); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit register tx: %w", err)
	}
	return nil
}

func insertCompanyAndAdmin(ctx context.Context, tx pgx.Tx, company domain.Company, admin domain.User) error {
	branches := company.Branches
	if branches == nil {
		branches = []string{}
	}

	const insertCompany = `
		INSERT INTO companies (
			id, name, slug, domain, city, industry, plan, monthly_fee_etb,
			seats_total, status, billing_status, renewal_date,
			owner_name, owner_email, owner_phone, branches, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`
	if _, err := tx.Exec(
		ctx,
		insertCompany,
		company.ID, company.Name, company.Slug, company.Domain, company.City, company.Industry,
		company.Plan, company.MonthlyFeeEtb, company.SeatsTotal, company.Status,
		company.BillingStatus, company.RenewalDate, company.OwnerName, company.OwnerEmail,
		company.OwnerPhone, branches, company.CreatedAt, company.UpdatedAt,
	); err != nil {
		return mapUniqueViolation(err)
	}

	settings := domain.DefaultTenantSettings(company, company.CreatedAt)
	const insertSettings = `
		INSERT INTO company_settings (
			company_id, tax_id, primary_city, default_currency, timezone,
			working_hours_start, working_hours_end, auto_assign_by_skill,
			require_customer_sign_off, notify_on_sla_warning_minutes, two_factor_required, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	if _, err := tx.Exec(
		ctx,
		insertSettings,
		settings.CompanyID, settings.TaxID, settings.PrimaryCity, settings.DefaultCurrency, settings.Timezone,
		settings.WorkingHoursStart, settings.WorkingHoursEnd, settings.AutoAssignBySkill,
		settings.RequireCustomerSignOff, settings.NotifyOnSlaWarningMinutes, settings.TwoFactorRequired, settings.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert default company settings: %w", err)
	}

	const insertUser = `
		INSERT INTO users (id, company_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	if _, err := tx.Exec(
		ctx,
		insertUser,
		admin.ID,
		admin.CompanyID,
		admin.Email,
		admin.PasswordHash,
		admin.FirstName,
		admin.LastName,
		admin.Role,
		admin.IsActive,
		admin.CreatedAt,
		admin.UpdatedAt,
	); err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *AuthPostgresRepository) CreatePendingRegistration(
	ctx context.Context,
	pending domain.PendingRegistration,
	now time.Time,
) error {
	companyData, err := json.Marshal(pending.Company)
	if err != nil {
		return fmt.Errorf("encode pending registration company: %w", err)
	}
	userData, err := json.Marshal(pending.User)
	if err != nil {
		return fmt.Errorf("encode pending registration user: %w", err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin pending registration tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)", pending.Email).Scan(&exists); err != nil {
		return fmt.Errorf("check registered email: %w", err)
	}
	if exists {
		return domain.ErrEmailAlreadyExists
	}
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM companies WHERE slug=$1)", pending.Company.Slug).Scan(&exists); err != nil {
		return fmt.Errorf("check registered company slug: %w", err)
	}
	if exists {
		return domain.ErrCompanySlugExists
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO pending_registrations (email, company_data, user_data, code_hash, expires_at, attempts, created_at)
		VALUES ($1,$2,$3,$4,$5,0,$6)
		ON CONFLICT (email) DO UPDATE SET
			company_data=EXCLUDED.company_data, user_data=EXCLUDED.user_data,
			code_hash=EXCLUDED.code_hash, expires_at=EXCLUDED.expires_at,
			attempts=0, created_at=EXCLUDED.created_at
		WHERE pending_registrations.created_at <= $6 - INTERVAL '1 minute'`,
		pending.Email, companyData, userData, pending.CodeHash, pending.ExpiresAt, now)
	if err != nil {
		return mapUniqueViolation(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrRegistrationOTPRateLimited
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit pending registration: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) CompletePendingRegistration(
	ctx context.Context,
	email, codeHash string,
	now time.Time,
	maxAttempts int,
) (domain.Company, domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("begin registration verification tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var companyData, userData []byte
	var storedHash string
	var expiresAt time.Time
	var attempts int
	err = tx.QueryRow(ctx, `
		SELECT company_data, user_data, code_hash, expires_at, attempts
		FROM pending_registrations WHERE email=$1 FOR UPDATE`, email,
	).Scan(&companyData, &userData, &storedHash, &expiresAt, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Company{}, domain.User{}, domain.ErrInvalidRegistrationOTP
	}
	if err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("load pending registration: %w", err)
	}
	if !expiresAt.After(now) {
		if _, err := tx.Exec(ctx, "DELETE FROM pending_registrations WHERE email=$1", email); err != nil {
			return domain.Company{}, domain.User{}, fmt.Errorf("delete expired registration: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return domain.Company{}, domain.User{}, fmt.Errorf("commit expired registration removal: %w", err)
		}
		return domain.Company{}, domain.User{}, domain.ErrInvalidRegistrationOTP
	}
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(codeHash)) != 1 {
		attempts++
		if attempts >= maxAttempts {
			_, err = tx.Exec(ctx, "DELETE FROM pending_registrations WHERE email=$1", email)
		} else {
			_, err = tx.Exec(ctx, "UPDATE pending_registrations SET attempts=$2 WHERE email=$1", email, attempts)
		}
		if err != nil {
			return domain.Company{}, domain.User{}, fmt.Errorf("record registration verification attempt: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return domain.Company{}, domain.User{}, fmt.Errorf("commit registration verification attempt: %w", err)
		}
		return domain.Company{}, domain.User{}, domain.ErrInvalidRegistrationOTP
	}

	var company domain.Company
	var user domain.User
	if err := json.Unmarshal(companyData, &company); err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("decode pending company: %w", err)
	}
	if err := json.Unmarshal(userData, &user); err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("decode pending user: %w", err)
	}
	if err := insertCompanyAndAdmin(ctx, tx, company, user); err != nil {
		return domain.Company{}, domain.User{}, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM pending_registrations WHERE email=$1", email); err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("consume pending registration: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Company{}, domain.User{}, fmt.Errorf("commit verified registration: %w", err)
	}
	return company, user, nil
}

func (r *AuthPostgresRepository) DeletePendingRegistration(ctx context.Context, email string) error {
	if _, err := r.pool.Exec(ctx, "DELETE FROM pending_registrations WHERE email=$1", email); err != nil {
		return fmt.Errorf("delete pending registration: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `
		SELECT id, company_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return u, nil
}

func (r *AuthPostgresRepository) GetUserWithCompanyByID(ctx context.Context, userID uuid.UUID) (domain.User, domain.Company, error) {
	query := fmt.Sprintf(`
		SELECT
			u.id, u.company_id, u.email, u.password_hash, u.first_name, u.last_name, u.role, u.is_active, u.created_at, u.updated_at,
			%s
		FROM users u
		JOIN companies c ON c.id = u.company_id
		WHERE u.id = $1`, companySelectColumns)
	var u domain.User
	var c domain.Company
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		&c.ID, &c.Name, &c.Slug, &c.Domain, &c.City, &c.Industry, &c.Plan, &c.MonthlyFeeEtb,
		&c.SeatsUsed, &c.SeatsTotal, &c.Status, &c.BillingStatus, &c.RenewalDate,
		&c.OwnerName, &c.OwnerEmail, &c.OwnerPhone, &c.Branches, &c.CreatedAt, &c.UpdatedAt,
	)
	if c.Branches == nil {
		c.Branches = []string{}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.Company{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, domain.Company{}, fmt.Errorf("get user with company: %w", err)
	}
	return u, c, nil
}

func (r *AuthPostgresRepository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, newPasswordHash string, updatedAt time.Time) error {
	const query = `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, userID, newPasswordHash, updatedAt)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *AuthPostgresRepository) CreateUser(ctx context.Context, user domain.User) error {
	const query = `
		INSERT INTO users (id, company_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.CompanyID, user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.Role, user.IsActive, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *AuthPostgresRepository) ListUsers(ctx context.Context, filter domain.UserFilter) ([]domain.User, int, error) {
	conditions := make([]string, 0)
	args := make([]any, 0)
	if filter.CompanyID != nil {
		args = append(args, *filter.CompanyID)
		conditions = append(conditions, fmt.Sprintf("company_id = $%d", len(args)))
	}
	if filter.Role != "" {
		args = append(args, filter.Role)
		conditions = append(conditions, fmt.Sprintf("role = $%d", len(args)))
	}
	if filter.Status == "active" {
		conditions = append(conditions, "is_active = TRUE")
	} else if filter.Status == "inactive" {
		conditions = append(conditions, "is_active = FALSE")
	}
	if filter.Search != "" {
		args = append(args, "%"+strings.ToLower(filter.Search)+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(LOWER(first_name || ' ' || last_name) LIKE $%d OR LOWER(email) LIKE $%d)", idx, idx))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	args = append(args, filter.Limit, filter.Offset)
	query := fmt.Sprintf(`
		SELECT id, company_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users%s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return users, total, nil
}

func (r *AuthPostgresRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	const query = `
		SELECT id, company_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users WHERE id = $1`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

func (r *AuthPostgresRepository) UpdateUser(ctx context.Context, user domain.User) (domain.User, error) {
	const query = `
		UPDATE users SET email=$2, first_name=$3, last_name=$4, role=$5, is_active=$6, updated_at=$7
		WHERE id=$1`
	tag, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.FirstName, user.LastName, user.Role, user.IsActive, user.UpdatedAt)
	if err != nil {
		return domain.User{}, mapUniqueViolation(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.GetUserByID(ctx, user.ID)
}

func (r *AuthPostgresRepository) DeactivateUser(ctx context.Context, userID uuid.UUID, updatedAt time.Time) (domain.User, error) {
	return r.UpdateUserStatus(ctx, userID, false, updatedAt)
}

func (r *AuthPostgresRepository) UpdateUserRole(ctx context.Context, userID uuid.UUID, role string, updatedAt time.Time) (domain.User, error) {
	const query = `UPDATE users SET role=$2, updated_at=$3 WHERE id=$1`
	tag, err := r.pool.Exec(ctx, query, userID, role, updatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.GetUserByID(ctx, userID)
}

func (r *AuthPostgresRepository) UpdateUserStatus(ctx context.Context, userID uuid.UUID, isActive bool, updatedAt time.Time) (domain.User, error) {
	const query = `UPDATE users SET is_active=$2, updated_at=$3 WHERE id=$1`
	tag, err := r.pool.Exec(ctx, query, userID, isActive, updatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.GetUserByID(ctx, userID)
}

func (r *AuthPostgresRepository) CreateRefreshToken(ctx context.Context, token domain.RefreshToken) error {
	const query = `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, revoked_at, replaced_by_id, user_agent, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.pool.Exec(
		ctx,
		query,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt,
		token.RevokedAt, token.ReplacedByID, token.UserAgent, token.IPAddress, token.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, replaced_by_id, user_agent, ip_address, created_at
		FROM refresh_tokens
		WHERE token_hash = $1`
	var rt domain.RefreshToken
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt,
		&rt.RevokedAt, &rt.ReplacedByID, &rt.UserAgent, &rt.IPAddress, &rt.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return domain.RefreshToken{}, fmt.Errorf("get refresh token: %w", err)
	}
	return rt, nil
}

func (r *AuthPostgresRepository) RotateRefreshToken(ctx context.Context, oldTokenID uuid.UUID, newToken domain.RefreshToken, now time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin rotate tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertNew = `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, user_agent, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	if _, err := tx.Exec(
		ctx,
		insertNew,
		newToken.ID, newToken.UserID, newToken.TokenHash, newToken.ExpiresAt,
		newToken.UserAgent, newToken.IPAddress, newToken.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert rotated refresh token: %w", err)
	}

	const revokeOld = `
		UPDATE refresh_tokens
		SET revoked_at = $2, replaced_by_id = $3
		WHERE id = $1 AND revoked_at IS NULL`
	tag, err := tx.Exec(ctx, revokeOld, oldTokenID, now, newToken.ID)
	if err != nil {
		return fmt.Errorf("revoke old refresh token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrRefreshTokenReused
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rotate tx: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string, now time.Time) error {
	const query = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL`
	if _, err := r.pool.Exec(ctx, query, tokenHash, now); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID, now time.Time) error {
	const query = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL`
	if _, err := r.pool.Exec(ctx, query, userID, now); err != nil {
		return fmt.Errorf("revoke user refresh tokens: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) ReplacePasswordResetToken(ctx context.Context, token domain.PasswordResetToken, now time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin reset token tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const invalidatePrior = `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE user_id = $1 AND used_at IS NULL`
	if _, err := tx.Exec(ctx, invalidatePrior, token.UserID, now); err != nil {
		return fmt.Errorf("invalidate prior reset tokens: %w", err)
	}

	const insertReset = `
		INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := tx.Exec(ctx, insertReset, token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt); err != nil {
		return fmt.Errorf("insert password reset token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit reset token tx: %w", err)
	}
	return nil
}

func (r *AuthPostgresRepository) ConsumePasswordResetTokenAndUpdatePassword(ctx context.Context, tokenHash string, newPasswordHash string, now time.Time) (uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("begin consume reset tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const consumeQuery = `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2
		RETURNING user_id`
	var userID uuid.UUID
	err = tx.QueryRow(ctx, consumeQuery, tokenHash, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, domain.ErrInvalidResetToken
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("consume reset token: %w", err)
	}

	const updatePassword = `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	if _, err := tx.Exec(ctx, updatePassword, userID, newPasswordHash, now); err != nil {
		return uuid.Nil, fmt.Errorf("update password on reset: %w", err)
	}

	const revokeSessions = `UPDATE refresh_tokens SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`
	if _, err := tx.Exec(ctx, revokeSessions, userID, now); err != nil {
		return uuid.Nil, fmt.Errorf("revoke sessions on reset: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("commit consume reset tx: %w", err)
	}
	return userID, nil
}

func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if strings.Contains(pgErr.ConstraintName, "email") {
			return domain.ErrEmailAlreadyExists
		}
		if strings.Contains(pgErr.ConstraintName, "slug") {
			return domain.ErrCompanySlugExists
		}
	}
	return fmt.Errorf("database error: %w", err)
}
