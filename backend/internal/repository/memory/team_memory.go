package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

type TeamMemoryRepository struct {
	mu    sync.RWMutex
	teams map[uuid.UUID]domain.Team
}

func NewTeamMemoryRepository() *TeamMemoryRepository {
	return &TeamMemoryRepository{
		teams: make(map[uuid.UUID]domain.Team),
	}
}

func cloneUUIDs(values []uuid.UUID) []uuid.UUID {
	if values == nil {
		return []uuid.UUID{}
	}
	result := make([]uuid.UUID, len(values))
	copy(result, values)
	return result
}

func cloneTeam(team domain.Team) domain.Team {
	team.MemberIDs = cloneUUIDs(team.MemberIDs)
	return team
}

var ErrTeamNameExists = domain.ErrTeamExists

func (r *TeamMemoryRepository) CreateTeam(_ context.Context, team domain.Team) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.teams {
		if existing.CompanyID == team.CompanyID && strings.EqualFold(existing.Name, team.Name) {
			return ErrTeamNameExists
		}
	}

	r.teams[team.ID] = cloneTeam(team)
	return nil
}

func (r *TeamMemoryRepository) ListTeams(_ context.Context, filter domain.TeamFilter) ([]domain.Team, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	search := ""
	if filter.Search != nil {
		search = strings.ToLower(strings.TrimSpace(*filter.Search))
	}
	city := ""
	if filter.City != nil {
		city = strings.ToLower(strings.TrimSpace(*filter.City))
	}
	includeInactive := filter.IncludeInactive != nil && *filter.IncludeInactive

	matched := make([]domain.Team, 0)
	for _, team := range r.teams {

		if !includeInactive && !team.IsActive {
			continue
		}

		if filter.CompanyID != nil && team.CompanyID != *filter.CompanyID {
			continue
		}
		if city != "" && !strings.EqualFold(team.City, city) {
			continue
		}
		if search != "" {
			haystack := strings.ToLower(team.Name + " " + team.Specialty + " " + team.City + " " + team.LeadTechName)
			if !strings.Contains(haystack, search) {
				continue
			}
		}
		matched = append(matched, cloneTeam(team))
	}

	sort.Slice(matched, func(i, j int) bool {
		return strings.ToLower(matched[i].Name) < strings.ToLower(matched[j].Name)
	})

	total := len(matched)
	start := 0
	if filter.Offset != nil {
		start = *filter.Offset
	}
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}

	limit := total
	if filter.Limit != nil {
		limit = *filter.Limit
	}
	if limit <= 0 {
		limit = total
	}

	end := start + limit
	if end > total {
		end = total
	}

	return matched[start:end], total, nil
}

func (r *TeamMemoryRepository) GetTeam(_ context.Context, companyID *uuid.UUID, id uuid.UUID) (domain.Team, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	team, exists := r.teams[id]
	if !exists || (companyID != nil && team.CompanyID != *companyID) {
		return domain.Team{}, domain.ErrTeamNotFound
	}
	return cloneTeam(team), nil
}

func (r *TeamMemoryRepository) UpdateTeam(_ context.Context, team domain.Team) (domain.Team, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.teams[team.ID]
	if !exists || existing.CompanyID != team.CompanyID {
		return domain.Team{}, domain.ErrTeamNotFound
	}

	for id, other := range r.teams {
		if id != team.ID && other.CompanyID == team.CompanyID && strings.EqualFold(other.Name, team.Name) {
			return domain.Team{}, ErrTeamNameExists
		}
	}

	r.teams[team.ID] = cloneTeam(team)
	return cloneTeam(team), nil
}

func (r *TeamMemoryRepository) DeleteTeam(_ context.Context, companyID *uuid.UUID, id uuid.UUID, updatedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	team, exists := r.teams[id]
	if !exists || (companyID != nil && team.CompanyID != *companyID) {
		return domain.ErrTeamNotFound
	}
	team.IsActive = false
	team.MemberIDs = []uuid.UUID{}
	team.UpdatedAt = updatedAt
	r.teams[id] = team
	return nil
}

func (r *TeamMemoryRepository) AddMember(_ context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, updatedAt time.Time) (domain.Team, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	team, exists := r.teams[teamID]
	if !exists || (companyID != nil && team.CompanyID != *companyID) {
		return domain.Team{}, domain.ErrTeamNotFound
	}

	for _, id := range team.MemberIDs {
		if id == techID {
			return cloneTeam(team), nil
		}
	}
	team.MemberIDs = append(cloneUUIDs(team.MemberIDs), techID)
	team.UpdatedAt = updatedAt
	r.teams[teamID] = team
	return cloneTeam(team), nil
}

func (r *TeamMemoryRepository) RemoveMember(_ context.Context, companyID *uuid.UUID, teamID, techID uuid.UUID, updatedAt time.Time) (domain.Team, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	team, exists := r.teams[teamID]
	if !exists || (companyID != nil && team.CompanyID != *companyID) {
		return domain.Team{}, domain.ErrTeamNotFound
	}

	members := make([]uuid.UUID, 0, len(team.MemberIDs))
	for _, id := range team.MemberIDs {
		if id != techID {
			members = append(members, id)
		}
	}
	team.MemberIDs = members
	team.UpdatedAt = updatedAt
	r.teams[teamID] = team
	return cloneTeam(team), nil
}
