package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

type TeamRepository interface {
	CreateTeam(ctx context.Context, team domain.Team) error
	ListTeams(ctx context.Context, filter domain.TeamFilter) ([]domain.Team, int, error)
	GetTeam(ctx context.Context, companyID *uuid.UUID, id uuid.UUID) (domain.Team, error)
	UpdateTeam(ctx context.Context, team domain.Team) (domain.Team, error)
	DeleteTeam(ctx context.Context, companyID *uuid.UUID, id uuid.UUID, now time.Time) error
	AddMember(ctx context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, now time.Time) (domain.Team, error)
	RemoveMember(ctx context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, now time.Time) (domain.Team, error)
}
