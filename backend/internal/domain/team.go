package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTeamNotFound = errors.New("team not found")
	ErrTeamExists   = errors.New("team already exists")
)

type Team struct {
	ID               uuid.UUID   `json:"id"`
	CompanyID        uuid.UUID   `json:"company_id"`
	Name             string      `json:"name"`
	Specialty        string      `json:"specialty"`
	City             string      `json:"city"`
	LeadTechID       *uuid.UUID  `json:"lead_tech_id,omitempty"`
	LeadTechName     string      `json:"lead_tech_name"`
	MemberIDs        []uuid.UUID `json:"member_ids"`
	ActiveWorkOrders int         `json:"active_work_orders_count"`
	CapacityPct      int         `json:"capacity_pct"`
	IsActive         bool        `json:"is_active"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type CreateTeamRequest struct {
	CompanyID  string   `json:"company_id,omitempty"`
	Name       string   `json:"name"`
	Specialty  string   `json:"specialty,omitempty"`
	City       string   `json:"city,omitempty"`
	LeadTechID string   `json:"lead_tech_id,omitempty"`
	MemberIDs  []string `json:"member_ids,omitempty"`
}

type UpdateTeamRequest struct {
	Name       *string `json:"name,omitempty"`
	Specialty  *string `json:"specialty,omitempty"`
	City       *string `json:"city,omitempty"`
	LeadTechID *string `json:"lead_tech_id,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

type TeamMemberRequest struct {
	TechnicianID string `json:"technician_id"`
}

type TeamFilter struct {
	CompanyID       *uuid.UUID `json:"company_id,omitempty"`
	Search          *string    `json:"search,omitempty"`
	City            *string    `json:"city,omitempty"`
	IncludeInactive *bool      `json:"include_inactive,omitempty"`
	Limit           *int       `json:"limit,omitempty"`
	Offset          *int       `json:"offset,omitempty"`
}

type TeamListResponse struct {
	Teams []Team `json:"teams"`
	Total int    `json:"total"`
}
