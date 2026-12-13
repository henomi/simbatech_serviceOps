export interface BackendUser {
  id: string;
  company_id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: string;
  is_active: boolean;
}

export interface BackendCompany {
  id: string;
  name: string;
  slug: string;
  domain: string;
  city: string;
  industry: string;
  plan: 'Starter' | 'Growth' | 'Enterprise';
  monthly_fee_etb: number;
  seats_used: number;
  seats_total: number;
  status: 'active' | 'pending' | 'suspended' | 'deactivated';
  billing_status: 'paid' | 'past_due' | 'trial';
  renewal_date?: string;
  owner_name: string;
  owner_email: string;
  owner_phone: string;
  branches: string[];
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  user: BackendUser;
  company: BackendCompany;
  tokens: {
    access_token: string;
    refresh_token: string;
    token_type: string;
    expires_in: number;
  };
}

export interface MeResponse {
  user: BackendUser;
  company: BackendCompany;
}

export interface MessageResponse {
  message: string;
}

export interface RegistrationOTPResponse {
  message: string;
  email: string;
  expires_in: number;
}

interface ApiErrorEnvelope {
  error?: {
    code?: string;
    message?: string;
  };
}

export class AuthApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string,
  ) {
    super(message);
    this.name = 'AuthApiError';
  }
}

let refreshRequest: Promise<AuthResponse> | null = null;

async function parseResponse<T>(response: Response): Promise<T> {
  const payload: unknown = await response.json();

  if (!response.ok) {
    const error = payload as ApiErrorEnvelope;
    throw new AuthApiError(
      error.error?.message ?? `Request failed with HTTP ${response.status}`,
      response.status,
      error.error?.code,
    );
  }

  return payload as T;
}

async function postJson<T>(
  path: string,
  body?: object,
  accessToken?: string,
): Promise<T> {
  const headers: Record<string, string> = {};
  if (body) {
    headers['Content-Type'] = 'application/json';
  }
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }

  const response = await fetch(path, {
    method: 'POST',
    credentials: 'include',
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  return parseResponse<T>(response);
}

export function login(email: string, password: string): Promise<AuthResponse> {
  return postJson<AuthResponse>('/api/v1/auth/login', {email, password});
}

export function registerOrganization(input: {
  companyName: string;
  firstName: string;
  lastName: string;
  email: string;
  password: string;
}): Promise<RegistrationOTPResponse> {
  return postJson<RegistrationOTPResponse>('/api/v1/auth/register', {
    company_name: input.companyName,
    first_name: input.firstName,
    last_name: input.lastName,
    email: input.email,
    password: input.password,
  });
}

export function verifyRegistration(email: string, code: string): Promise<AuthResponse> {
  return postJson<AuthResponse>('/api/v1/auth/verify-registration', {email, code});
}

export function refreshSession(): Promise<AuthResponse> {
  if (!refreshRequest) {
    refreshRequest = postJson<AuthResponse>('/api/v1/auth/refresh').finally(() => {
      refreshRequest = null;
    });
  }
  return refreshRequest;
}

export function logout(): Promise<{message: string}> {
  return postJson<{message: string}>('/api/v1/auth/logout');
}

export async function getCurrentUser(accessToken: string): Promise<MeResponse> {
  const response = await fetch('/api/v1/auth/me', {
    headers: {Authorization: `Bearer ${accessToken}`},
    credentials: 'include',
  });
  return parseResponse<MeResponse>(response);
}

export function forgotPassword(email: string): Promise<MessageResponse> {
  return postJson<MessageResponse>('/api/v1/auth/forgot-password', {email});
}

export function resetPassword(token: string, newPassword: string): Promise<MessageResponse> {
  return postJson<MessageResponse>('/api/v1/auth/reset-password', {
    token,
    new_password: newPassword,
  });
}

export function changePassword(
  accessToken: string,
  currentPassword: string,
  newPassword: string,
): Promise<MessageResponse> {
  return postJson<MessageResponse>(
    '/api/v1/auth/change-password',
    {
      current_password: currentPassword,
      new_password: newPassword,
    },
    accessToken,
  );
}
