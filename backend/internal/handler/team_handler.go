package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/middleware"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
)

type TeamHandler struct {
	service *service.TeamService
	logger  *slog.Logger
}

func NewTeamHandler(service *service.TeamService, logger *slog.Logger) *TeamHandler {
	return &TeamHandler{service: service, logger: logger}
}

func (h *TeamHandler) claims(w http.ResponseWriter, r *http.Request) (service.AccessClaims, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return service.AccessClaims{}, false
	}
	return claims, true
}

func (h *TeamHandler) teamRoute(w http.ResponseWriter, r *http.Request) (service.AccessClaims, uuid.UUID, bool) {
	claims, ok := h.claims(w, r)
	if !ok {
		return service.AccessClaims{}, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid team id", map[string]string{"id": "id must be a valid UUID"})
		return service.AccessClaims{}, uuid.Nil, false
	}
	return claims, id, true
}

func (h *TeamHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	var req domain.CreateTeamRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}
	team, err := h.service.CreateTeam(r.Context(), claims, req)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusCreated, team)
}

func (h *TeamHandler) ListTeams(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.claims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()

	var search *string
	if value := q.Get("search"); value != "" {
		search = &value
	}
	var city *string
	if value := q.Get("city"); value != "" {
		city = &value
	}

	var limit *int
	if value := q.Get("limit"); value != "" {
		parsed, err := parseOptionalInt(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "limit must be an integer", map[string]string{"limit": "limit must be an integer"})
			return
		}
		limit = &parsed
	}

	var offset *int
	if value := q.Get("offset"); value != "" {
		parsed, err := parseOptionalInt(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "offset must be an integer", map[string]string{"offset": "offset must be an integer"})
			return
		}
		offset = &parsed
	}

	var includeInactive *bool
	if value := q.Get("include_inactive"); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "include_inactive must be a boolean", map[string]string{"include_inactive": "include_inactive must be a boolean"})
			return
		}
		includeInactive = &parsed
	}

	res, err := h.service.ListTeams(r.Context(), claims, domain.TeamFilter{
		Search:          search,
		City:            city,
		IncludeInactive: includeInactive,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := h.teamRoute(w, r)
	if !ok {
		return
	}
	team, err := h.service.GetTeam(r.Context(), claims, id)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, team)
}

func (h *TeamHandler) UpdateTeam(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := h.teamRoute(w, r)
	if !ok {
		return
	}
	var req domain.UpdateTeamRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}
	team, err := h.service.UpdateTeam(r.Context(), claims, id, req)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, team)
}

func (h *TeamHandler) DeleteTeam(w http.ResponseWriter, r *http.Request) {
	claims, id, ok := h.teamRoute(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteTeam(r.Context(), claims, id); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TeamHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	claims, teamID, ok := h.teamRoute(w, r)
	if !ok {
		return
	}
	var req domain.TeamMemberRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}
	team, err := h.service.AddMember(r.Context(), claims, teamID, req)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, team)
}

func (h *TeamHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	claims, teamID, ok := h.teamRoute(w, r)
	if !ok {
		return
	}
	techID, err := uuid.Parse(r.PathValue("technicianId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid technician id", map[string]string{"technicianId": "technicianId must be a valid UUID"})
		return
	}
	team, err := h.service.RemoveMember(r.Context(), claims, teamID, techID)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, team)
}
