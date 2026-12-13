import {AuthApiError} from './auth';

export type BackendUserRole = 'admin' | 'manager' | 'technician' | 'member';

export interface BackendUser {
  id: string;
  company_id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: BackendUserRole | 'super_admin';
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface UserListResponse {
  users: BackendUser[];
  total: number;
}

async function request<T>(path: string, accessToken: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set('Authorization', `Bearer ${accessToken}`);
  if (options.body) headers.set('Content-Type', 'application/json');
  const response = await fetch(path, {
    ...options,
    credentials: 'include',
    headers,
  });
  const payload: unknown = await response.json();
  if (!response.ok) {
    const error = payload as {error?: {code?: string; message?: string}};
    throw new AuthApiError(
      error.error?.message ?? `Request failed with HTTP ${response.status}`,
      response.status,
      error.error?.code,
    );
  }
  return payload as T;
}

export function createUser(accessToken: string, input: {
  company_id?: string;
  first_name: string;
  last_name: string;
  email: string;
  password: string;
  role: BackendUserRole;
  is_active?: boolean;
}): Promise<BackendUser> {
  return request('/api/v1/users', accessToken, {method: 'POST', body: JSON.stringify(input)});
}

export function listUsers(accessToken: string, search = '', role = '', status = ''): Promise<UserListResponse> {
  const params = new URLSearchParams();
  if (search) params.set('search', search);
  if (role) params.set('role', role);
  if (status) params.set('status', status);
  const query = params.toString();
  return request(`/api/v1/users${query ? `?${query}` : ''}`, accessToken);
}

export function getUser(accessToken: string, id: string): Promise<BackendUser> {
  return request(`/api/v1/users/${id}`, accessToken);
}

export function updateUser(accessToken: string, id: string, input: {
  first_name?: string;
  last_name?: string;
  email?: string;
  role?: BackendUserRole;
  is_active?: boolean;
}): Promise<BackendUser> {
  return request(`/api/v1/users/${id}`, accessToken, {method: 'PATCH', body: JSON.stringify(input)});
}

export function deactivateUser(accessToken: string, id: string): Promise<BackendUser> {
  return request(`/api/v1/users/${id}`, accessToken, {method: 'DELETE'});
}

export function updateUserRole(accessToken: string, id: string, role: BackendUserRole): Promise<BackendUser> {
  return request(`/api/v1/users/${id}/role`, accessToken, {method: 'PATCH', body: JSON.stringify({role})});
}

export function updateUserStatus(accessToken: string, id: string, isActive: boolean): Promise<BackendUser> {
  return request(`/api/v1/users/${id}/status`, accessToken, {
    method: 'PATCH',
    body: JSON.stringify({is_active: isActive}),
  });
}

export function inviteUser(accessToken: string, id: string): Promise<BackendUser> {
  return request(`/api/v1/users/${id}/invite`, accessToken, {method: 'POST'});
}

export function getOwnProfile(accessToken: string): Promise<BackendUser> {
  return request('/api/v1/users/me', accessToken);
}

export function updateOwnProfile(accessToken: string, input: {
  first_name?: string;
  last_name?: string;
  email?: string;
}): Promise<BackendUser> {
  return request('/api/v1/users/me', accessToken, {method: 'PATCH', body: JSON.stringify(input)});
}
