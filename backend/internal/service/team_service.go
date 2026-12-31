package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository"
)

type TeamService struct {
	repo           repository.TeamRepository
	technicianRepo repository.TechnicianRepository
	now            func() time.Time
}

func NewTeamService(repo repository.TeamRepository, technicianRepo repository.TechnicianRepository) *TeamService {
	return &TeamService{
		repo:           repo,
		technicianRepo: technicianRepo,
		now:            time.Now,
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, actor AccessClaims, req domain.CreateTeamRequest) (domain.Team, error) {
	if !canManageTeams(actor) {
		return domain.Team{}, domain.ErrForbidden
	}
	companyID, err := resolveTeamCompany(actor, req.CompanyID)
	if err != nil {
		return domain.Team{}, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return domain.Team{}, invalidTeamField("name", "name is required")
	}

	var leadTechID *uuid.UUID
	leadTechName := ""
	memberSet := make(map[uuid.UUID]struct{})
	memberIDs := make([]uuid.UUID, 0, len(req.MemberIDs)+1)

	addUniqueMember := func(id uuid.UUID) {
		if _, exists := memberSet[id]; !exists {
			memberSet[id] = struct{}{}
			memberIDs = append(memberIDs, id)
		}
	}

	if raw := strings.TrimSpace(req.LeadTechID); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return domain.Team{}, invalidTeamField("lead_tech_id", "lead_tech_id must be a valid UUID")
		}
		tech, err := s.technicianRepo.GetTechnician(ctx, &companyID, parsed)
		if err != nil {
			return domain.Team{}, err
		}
		leadTechID = &parsed
		leadTechName = tech.Name
		addUniqueMember(parsed)
	}

	for _, raw := range req.MemberIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		parsed, err := uuid.Parse(trimmed)
		if err != nil {
			return domain.Team{}, invalidTeamField("member_ids", "all member_ids must be valid UUIDs")
		}
		if _, exists := memberSet[parsed]; exists {
			continue
		}
		if _, err := s.technicianRepo.GetTechnician(ctx, &companyID, parsed); err != nil {
			return domain.Team{}, err
		}
		addUniqueMember(parsed)
	}

	now := s.now().UTC()
	team := domain.Team{
		ID:           uuid.New(),
		CompanyID:    companyID,
		Name:         name,
		Specialty:    strings.TrimSpace(req.Specialty),
		City:         strings.TrimSpace(req.City),
		LeadTechID:   leadTechID,
		LeadTechName: leadTechName,
		MemberIDs:    memberIDs,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateTeam(ctx, team); err != nil {
		return domain.Team{}, err
	}
	created, err := s.repo.GetTeam(ctx, &companyID, team.ID)
	if err != nil {
		return domain.Team{}, err
	}
	applyTeamCapacity(&created)
	return created, nil
}

func (s *TeamService) ListTeams(ctx context.Context, actor AccessClaims, filter domain.TeamFilter) (domain.TeamListResponse, error) {
	if !canReadTeams(actor) {
		return domain.TeamListResponse{}, domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return domain.TeamListResponse{}, err
	}
	filter.CompanyID = companyID
	if filter.Limit == nil || *filter.Limit <= 0 {
		limit := 100
		filter.Limit = &limit
	}
	if filter.Offset == nil || *filter.Offset < 0 {
		offset := 0
		filter.Offset = &offset
	}

	teams, total, err := s.repo.ListTeams(ctx, filter)
	if err != nil {
		return domain.TeamListResponse{}, err
	}
	for i := range teams {
		applyTeamCapacity(&teams[i])
	}
	return domain.TeamListResponse{Teams: teams, Total: total}, nil
}

func (s *TeamService) GetTeam(ctx context.Context, actor AccessClaims, id uuid.UUID) (domain.Team, error) {
	if !canReadTeams(actor) {
		return domain.Team{}, domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return domain.Team{}, err
	}
	team, err := s.repo.GetTeam(ctx, companyID, id)
	if err != nil {
		return domain.Team{}, err
	}
	applyTeamCapacity(&team)
	return team, nil
}

func (s *TeamService) UpdateTeam(ctx context.Context, actor AccessClaims, id uuid.UUID, req domain.UpdateTeamRequest) (domain.Team, error) {
	if !canManageTeams(actor) {
		return domain.Team{}, domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return domain.Team{}, err
	}

	team, err := s.repo.GetTeam(ctx, companyID, id)
	if err != nil {
		return domain.Team{}, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return domain.Team{}, invalidTeamField("name", "name cannot be empty")
		}
		team.Name = name
	}
	if req.Specialty != nil {
		team.Specialty = strings.TrimSpace(*req.Specialty)
	}
	if req.City != nil {
		team.City = strings.TrimSpace(*req.City)
	}
	if req.IsActive != nil {
		team.IsActive = *req.IsActive
	}
	if req.LeadTechID != nil {
		raw := strings.TrimSpace(*req.LeadTechID)
		if raw == "" {
			team.LeadTechID = nil
			team.LeadTechName = ""
		} else {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return domain.Team{}, invalidTeamField("lead_tech_id", "lead_tech_id must be a valid UUID")
			}
			tech, err := s.technicianRepo.GetTechnician(ctx, &team.CompanyID, parsed)
			if err != nil {
				return domain.Team{}, err
			}
			team.LeadTechID = &parsed
			team.LeadTechName = tech.Name
		}
	}

	team.UpdatedAt = s.now().UTC()
	updated, err := s.repo.UpdateTeam(ctx, team)
	if err != nil {
		return domain.Team{}, err
	}
	if updated.LeadTechID != nil {
		updated, err = s.repo.AddMember(ctx, &updated.CompanyID, updated.ID, *updated.LeadTechID, updated.UpdatedAt)
		if err != nil {
			return domain.Team{}, err
		}
	}
	applyTeamCapacity(&updated)
	return updated, nil
}

func (s *TeamService) DeleteTeam(ctx context.Context, actor AccessClaims, id uuid.UUID) error {
	if !canManageTeams(actor) {
		return domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return err
	}
	return s.repo.DeleteTeam(ctx, companyID, id, s.now().UTC())
}

func (s *TeamService) AddMember(ctx context.Context, actor AccessClaims, teamID uuid.UUID, req domain.TeamMemberRequest) (domain.Team, error) {
	if !canManageTeams(actor) {
		return domain.Team{}, domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return domain.Team{}, err
	}
	techID, err := uuid.Parse(strings.TrimSpace(req.TechnicianID))
	if err != nil {
		return domain.Team{}, invalidTeamField("technician_id", "technician_id must be a valid UUID")
	}

	team, err := s.repo.GetTeam(ctx, companyID, teamID)
	if err != nil {
		return domain.Team{}, err
	}
	if _, err := s.technicianRepo.GetTechnician(ctx, &team.CompanyID, techID); err != nil {
		return domain.Team{}, err
	}

	updated, err := s.repo.AddMember(ctx, &team.CompanyID, team.ID, techID, s.now().UTC())
	if err != nil {
		return domain.Team{}, err
	}
	applyTeamCapacity(&updated)
	return updated, nil
}

func (s *TeamService) RemoveMember(ctx context.Context, actor AccessClaims, teamID, techID uuid.UUID) (domain.Team, error) {
	if !canManageTeams(actor) {
		return domain.Team{}, domain.ErrForbidden
	}
	companyID, err := teamReadScope(actor)
	if err != nil {
		return domain.Team{}, err
	}
	updated, err := s.repo.RemoveMember(ctx, companyID, teamID, techID, s.now().UTC())
	if err != nil {
		return domain.Team{}, err
	}
	applyTeamCapacity(&updated)
	return updated, nil
}

func applyTeamCapacity(team *domain.Team) {
	members := len(team.MemberIDs)
	if members == 0 {
		if team.ActiveWorkOrders > 0 {
			team.CapacityPct = 100
		} else {
			team.CapacityPct = 0
		}
		return
	}
	// Baseline: 4 active work orders per technician = 100% capacity.
	pct := (team.ActiveWorkOrders * 100) / (members * 4)
	if pct > 100 {
		pct = 100
	}
	team.CapacityPct = pct
}

func canManageTeams(actor AccessClaims) bool {
	return actor.Role == domain.RoleSuperAdmin || actor.Role == domain.RoleAdmin || actor.Role == domain.RoleManager
}

func canReadTeams(actor AccessClaims) bool {
	return actor.Role == domain.RoleSuperAdmin || actor.Role == domain.RoleAdmin || actor.Role == domain.RoleManager || actor.Role == domain.RoleTechnician
}

func teamReadScope(actor AccessClaims) (*uuid.UUID, error) {
	if actor.Role == domain.RoleSuperAdmin {
		return nil, nil
	}
	if actor.CompanyID == uuid.Nil {
		return nil, domain.ErrForbidden
	}
	return &actor.CompanyID, nil
}

func resolveTeamCompany(actor AccessClaims, raw string) (uuid.UUID, error) {
	if actor.Role == domain.RoleSuperAdmin && strings.TrimSpace(raw) != "" {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return uuid.Nil, invalidTeamField("company_id", "company_id must be a valid UUID")
		}
		return id, nil
	}
	if actor.CompanyID == uuid.Nil {
		return uuid.Nil, domain.ErrForbidden
	}
	return actor.CompanyID, nil
}

func invalidTeamField(field, msg string) error {
	return &domain.ValidationError{
		Message: "invalid team input",
		Fields:  map[string]string{field: msg},
	}
}
