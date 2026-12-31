import type {Team} from '../types/domain';

export interface BackendTeam {
  id: string;
  company_id: string;
  name: string;
  specialty: string;
  city: string;
  lead_tech_id?: string | null;
  lead_tech_name: string;
  member_ids: string[];
  active_work_orders: number;
  capacity_pct: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface TeamListResponse {
  teams: BackendTeam[];
  total: number;
}

export interface TeamFilter {
  search?: string;
  city?: string;
  include_inactive?: boolean;
  limit?: number;
  offset?: number;
}

export interface CreateTeamPayload {
  company_id?: string;
  name: string;
  specialty?: string;
  city?: string;
  lead_tech_id?: string;
  member_ids?: string[];
}

export interface UpdateTeamPayload {
  name?: string;
  specialty?: string;
  city?: string;
  lead_tech_id?: string;
  is_active?: boolean;
}

async function request<T>(path: string, accessToken: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set('Authorization', `Bearer ${accessToken}`);
  if (options.body) {
    headers.set('Content-Type', 'application/json');
  }

  const response = await fetch(path, {...options, credentials: 'include', headers});

  if (response.status === 204) {
    return undefined as T;
  }

  const payload: unknown = await response.json();
  if (!response.ok) {
    const error = payload as {error?: {message?: string}};
    throw new Error(error.error?.message ?? `Request failed with HTTP ${response.status}`);
  }
  return payload as T;
}

export function mapBackendTeam(team: BackendTeam): Team {
  return {
    id: team.id,
    orgId: team.company_id,
    name: team.name,
    specialty: team.specialty,
    leadTechId: team.lead_tech_id ?? '',
    leadTechName: team.lead_tech_name || 'Unassigned',
    city: team.city,
    memberIds: team.member_ids ?? [],
    activeWorkOrders: team.active_work_orders,
    capacityPct: team.capacity_pct,
  };
}

export function listTeams(accessToken: string, filter: TeamFilter = {}): Promise<TeamListResponse> {
  const params = new URLSearchParams();
  if (filter.search) params.set('search', filter.search);
  if (filter.city) params.set('city', filter.city);
  if (filter.include_inactive !== undefined) params.set('include_inactive', String(filter.include_inactive));
  if (filter.limit !== undefined) params.set('limit', String(filter.limit));
  if (filter.offset !== undefined) params.set('offset', String(filter.offset));
  const query = params.toString();
  return request<TeamListResponse>(`/api/v1/teams${query ? `?${query}` : ''}`, accessToken);
}

export function getTeam(accessToken: string, id: string): Promise<BackendTeam> {
  return request<BackendTeam>(`/api/v1/teams/${encodeURIComponent(id)}`, accessToken);
}

export function createTeam(accessToken: string, payload: CreateTeamPayload): Promise<BackendTeam> {
  return request<BackendTeam>('/api/v1/teams', accessToken, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function updateTeam(accessToken: string, id: string, payload: UpdateTeamPayload): Promise<BackendTeam> {
  return request<BackendTeam>(`/api/v1/teams/${encodeURIComponent(id)}`, accessToken, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

export function deleteTeam(accessToken: string, id: string): Promise<void> {
  return request<void>(`/api/v1/teams/${encodeURIComponent(id)}`, accessToken, {
    method: 'DELETE',
  });
}

export function addTeamMember(accessToken: string, teamId: string, technicianId: string): Promise<BackendTeam> {
  return request<BackendTeam>(`/api/v1/teams/${encodeURIComponent(teamId)}/members`, accessToken, {
    method: 'POST',
    body: JSON.stringify({technician_id: technicianId}),
  });
}

export function removeTeamMember(accessToken: string, teamId: string, technicianId: string): Promise<BackendTeam> {
  return request<BackendTeam>(
    `/api/v1/teams/${encodeURIComponent(teamId)}/members/${encodeURIComponent(technicianId)}`,
    accessToken,
    {method: 'DELETE'},
  );
}