package postgres

import (
	"context"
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

type TeamPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewTeamPostgresRepository(pool *pgxpool.Pool) *TeamPostgresRepository {
	return &TeamPostgresRepository{pool: pool}
}

const teamSelectSQL = `
	SELECT
		t.id,
		t.company_id,
		t.name,
		t.specialty,
		t.city,
		t.lead_tech_id,
		t.lead_tech_name,
		COALESCE((
			SELECT array_agg(tm.technician_id ORDER BY tm.joined_at)
			FROM team_members tm
			WHERE tm.team_id = t.id
		), '{}') AS member_ids,
		(
			SELECT COUNT(*)::int
			FROM work_orders wo
			WHERE wo.company_id = t.company_id
			  AND wo.assigned_team_id = t.id::text
			  AND wo.archived_at IS NULL
			  AND wo.status NOT IN ('Completed', 'Under Review', 'Approved', 'Closed', 'Cancelled')
		) AS active_work_orders,
		t.is_active,
		t.created_at,
		t.updated_at
	FROM teams t
`

func scanTeam(row pgx.Row) (domain.Team, error) {
	var team domain.Team
	err := row.Scan(
		&team.ID,
		&team.CompanyID,
		&team.Name,
		&team.Specialty,
		&team.City,
		&team.LeadTechID,
		&team.LeadTechName,
		&team.MemberIDs,
		&team.ActiveWorkOrders,
		&team.IsActive,
		&team.CreatedAt,
		&team.UpdatedAt,
	)
	if err != nil {
		return domain.Team{}, err
	}
	if team.MemberIDs == nil {
		team.MemberIDs = []uuid.UUID{}
	}
	return team, nil
}

func mapTeamUniqueErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrTeamExists
	}
	return fmt.Errorf("database error: %w", err)
}

func (r *TeamPostgresRepository) CreateTeam(ctx context.Context, team domain.Team) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin create team tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO teams (
			id, company_id, name, specialty, city, lead_tech_id, lead_tech_name,
			is_active, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		team.ID, team.CompanyID, team.Name, team.Specialty, team.City,
		team.LeadTechID, team.LeadTechName, team.IsActive, team.CreatedAt, team.UpdatedAt,
	)
	if err != nil {
		return mapTeamUniqueErr(err)
	}

	for _, techID := range team.MemberIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO team_members (team_id, company_id, technician_id, joined_at)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (team_id, technician_id) DO NOTHING`,
			team.ID, team.CompanyID, techID, team.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert team member: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE technician_profiles
			SET team_id = $1, team_name = $2, updated_at = $3
			WHERE id = $4 AND company_id = $5`,
			team.ID.String(), team.Name, team.UpdatedAt, techID, team.CompanyID,
		); err != nil {
			return fmt.Errorf("sync technician team: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit create team tx: %w", err)
	}
	return nil
}

func (r *TeamPostgresRepository) ListTeams(ctx context.Context, filter domain.TeamFilter) ([]domain.Team, int, error) {
	conditions := make([]string, 0)
	args := make([]any, 0)

	if filter.IncludeInactive == nil || !*filter.IncludeInactive {
		conditions = append(conditions, "t.is_active = TRUE")
	}
	if filter.CompanyID != nil {
		args = append(args, *filter.CompanyID)
		conditions = append(conditions, fmt.Sprintf("t.company_id = $%d", len(args)))
	}
	if filter.City != nil {
		if city := strings.TrimSpace(*filter.City); city != "" {
			args = append(args, city)
			conditions = append(conditions, fmt.Sprintf("LOWER(t.city) = LOWER($%d)", len(args)))
		}
	}
	if filter.Search != nil {
		if search := strings.TrimSpace(*filter.Search); search != "" {
			args = append(args, "%"+strings.ToLower(search)+"%")
		}
	}
	if filter.Search != nil {
		if search := strings.TrimSpace(*filter.Search); search != "" {
			args = append(args, "%"+strings.ToLower(search)+"%")
			i := len(args)
			conditions = append(conditions, fmt.Sprintf(
				"(LOWER(t.name) LIKE $%d OR LOWER(t.specialty) LIKE $%d OR LOWER(t.city) LIKE $%d OR LOWER(t.lead_tech_name) LIKE $%d)",
				i, i, i, i,
			))
		}
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM teams t"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teams: %w", err)
	}

	limit := 100
	if filter.Limit != nil && *filter.Limit > 0 {
		limit = *filter.Limit
	}
	offset := 0
	if filter.Offset != nil {
		offset = *filter.Offset
	}
	args = append(args, limit, offset)
	query := fmt.Sprintf("%s%s ORDER BY LOWER(t.name) ASC LIMIT $%d OFFSET $%d",
		teamSelectSQL, where, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list teams: %w", err)
	}
	defer rows.Close()

	teams := make([]domain.Team, 0)
	for rows.Next() {
		team, err := scanTeam(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan team: %w", err)
		}
		teams = append(teams, team)
	}
	return teams, total, rows.Err()
}

func (r *TeamPostgresRepository) GetTeam(ctx context.Context, companyID *uuid.UUID, id uuid.UUID) (domain.Team, error) {
	return r.getTeam(ctx, r.pool, companyID, id)
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *TeamPostgresRepository) getTeam(ctx context.Context, q queryRower, companyID *uuid.UUID, id uuid.UUID) (domain.Team, error) {
	args := []any{id}
	where := " WHERE t.id = $1"
	if companyID != nil {
		args = append(args, *companyID)
		where += " AND t.company_id = $2"
	}

	team, err := scanTeam(q.QueryRow(ctx, teamSelectSQL+where, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrTeamNotFound
	}
	if err != nil {
		return domain.Team{}, fmt.Errorf("get team: %w", err)
	}
	return team, nil
}

func (r *TeamPostgresRepository) UpdateTeam(ctx context.Context, team domain.Team) (domain.Team, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, fmt.Errorf("begin update team tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE teams
		SET name = $1, specialty = $2, city = $3, lead_tech_id = $4,
		    lead_tech_name = $5, is_active = $6, updated_at = $7
		WHERE id = $8 AND company_id = $9`,
		team.Name, team.Specialty, team.City, team.LeadTechID,
		team.LeadTechName, team.IsActive, team.UpdatedAt, team.ID, team.CompanyID,
	)
	if err != nil {
		return domain.Team{}, mapTeamUniqueErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.Team{}, domain.ErrTeamNotFound
	}

	// Keep technician_profiles.team_name in sync if the team was renamed.
	if _, err := tx.Exec(ctx, `
		UPDATE technician_profiles
		SET team_name = $1, updated_at = $2
		WHERE company_id = $3 AND team_id = $4`,
		team.Name, team.UpdatedAt, team.CompanyID, team.ID.String(),
	); err != nil {
		return domain.Team{}, fmt.Errorf("sync technician team name: %w", err)
	}

	updated, err := r.getTeam(ctx, tx, &team.CompanyID, team.ID)
	if err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, fmt.Errorf("commit update team tx: %w", err)
	}
	return updated, nil
}

func (r *TeamPostgresRepository) DeleteTeam(ctx context.Context, companyID *uuid.UUID, id uuid.UUID, updatedAt time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete team tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	args := []any{updatedAt, id}
	where := "WHERE id = $2"
	if companyID != nil {
		args = append(args, *companyID)
		where += " AND company_id = $3"
	}

	var resolvedCompanyID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE teams SET is_active = FALSE, updated_at = $1 `+where+` RETURNING company_id`,
		args...,
	).Scan(&resolvedCompanyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrTeamNotFound
	}
	if err != nil {
		return fmt.Errorf("deactivate team: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM team_members WHERE team_id = $1 AND company_id = $2`, id, resolvedCompanyID); err != nil {
		return fmt.Errorf("clear team members: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE technician_profiles
		SET team_id = '', team_name = '', updated_at = $1
		WHERE company_id = $2 AND team_id = $3`,
		updatedAt, resolvedCompanyID, id.String(),
	); err != nil {
		return fmt.Errorf("clear technician team fields: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *TeamPostgresRepository) AddMember(ctx context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, updatedAt time.Time) (domain.Team, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, fmt.Errorf("begin add team member tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	team, err := r.getTeam(ctx, tx, companyID, teamID)
	if err != nil {
		return domain.Team{}, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO team_members (team_id, company_id, technician_id, joined_at)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (team_id, technician_id) DO NOTHING`,
		team.ID, team.CompanyID, techID, updatedAt,
	); err != nil {
		return domain.Team{}, fmt.Errorf("add team member: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE technician_profiles
		SET team_id = $1, team_name = $2, updated_at = $3
		WHERE id = $4 AND company_id = $5`,
		team.ID.String(), team.Name, updatedAt, techID, team.CompanyID,
	); err != nil {
		return domain.Team{}, fmt.Errorf("sync technician team: %w", err)
	}

	updated, err := r.getTeam(ctx, tx, &team.CompanyID, team.ID)
	if err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, fmt.Errorf("commit add team member tx: %w", err)
	}
	return updated, nil
}

func (r *TeamPostgresRepository) RemoveMember(ctx context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, updatedAt time.Time) (domain.Team, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, fmt.Errorf("begin remove team member tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	team, err := r.getTeam(ctx, tx, companyID, teamID)
	if err != nil {
		return domain.Team{}, err
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM team_members
		WHERE team_id = $1 AND company_id = $2 AND technician_id = $3`,
		team.ID, team.CompanyID, techID,
	); err != nil {
		return domain.Team{}, fmt.Errorf("remove team member: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE technician_profiles
		SET team_id = '', team_name = '', updated_at = $1
		WHERE id = $2 AND company_id = $3 AND team_id = $4`,
		updatedAt, techID, team.CompanyID, team.ID.String(),
	); err != nil {
		return domain.Team{}, fmt.Errorf("clear technician team: %w", err)
	}

	updated, err := r.getTeam(ctx, tx, &team.CompanyID, team.ID)
	if err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, fmt.Errorf("commit remove team member tx: %w", err)
	}
	return updated, nil
}
