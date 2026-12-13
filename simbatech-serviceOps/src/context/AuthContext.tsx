import React, {createContext, useContext, useEffect, useState} from 'react';
import {
  CurrencyCode,
  ModuleKey,
  PermissionAction,
  PermissionMatrix,
  RoleKey,
  UserAccount,
} from '../types/domain';
import {INITIAL_PERMISSION_MATRIX, ROLE_METADATA, SEED_USERS} from '../data/seedData';
import {
  AuthApiError,
  AuthResponse,
  BackendCompany,
  RegistrationOTPResponse,
  changePassword as changePasswordRequest,
  getCurrentUser,
  login,
  logout,
  refreshSession,
  registerOrganization,
  verifyRegistration,
} from '../api/auth';

const CURRENCY_STORAGE_KEY = 'simbatech_currency';
const ETB_PER_USD = 122;

interface AuthContextValue {
  currentUser: UserAccount | null;
  currentCompany: BackendCompany | null;
  accessToken: string | null;
  isAuthLoading: boolean;
  isAuthenticated: boolean;
  currency: CurrencyCode;
  activeBranch: string;
  permissionMatrix: PermissionMatrix;
  setCurrency: (currency: CurrencyCode) => void;
  setActiveBranch: (branch: string) => void;
  formatCurrency: (amountEtb: number) => string;
  signInWithCredentials: (email: string, password: string) => Promise<UserAccount>;
  refreshAccessToken: () => Promise<string>;
  registerOrganization: (input: {
    companyName: string;
    firstName: string;
    lastName: string;
    email: string;
    password: string;
  }) => Promise<RegistrationOTPResponse>;
  verifyOrganizationRegistration: (email: string, code: string) => Promise<UserAccount>;
  changePassword: (currentPassword: string, newPassword: string) => Promise<void>;
  signInAsRole: (role: RoleKey) => UserAccount;
  setSessionUser: (user: UserAccount) => void;
  signOut: () => Promise<void>;
  hasPermission: (module: ModuleKey, action?: PermissionAction) => boolean;
  togglePermission: (role: RoleKey, module: ModuleKey, action: PermissionAction) => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

function mapBackendUser(user: AuthResponse['user']): UserAccount {
  let role: RoleKey;
  switch (user.role) {
    case 'super_admin':
      role = 'super_admin';
      break;
    case 'admin':
      role = 'org_owner';
      break;
    case 'manager':
      role = 'ops_manager';
      break;
    case 'technician':
      role = 'technician';
      break;
    case 'member':
      role = 'supervisor';
      break;
    default:
      throw new Error(`Unsupported backend role: ${user.role}`);
  }

  const fullName = `${user.first_name} ${user.last_name}`.trim();
  const initials = `${user.first_name[0] ?? ''}${user.last_name[0] ?? ''}`.toUpperCase() || 'US';
  return {
    id: user.id,
    orgId: user.company_id,
    fullName,
    initials,
    email: user.email,
    phone: '',
    role,
    status: user.is_active ? 'Active' : 'Suspended',
    mfaEnabled: false,
    lastLogin: 'Just now',
  };
}

export const AuthProvider: React.FC<{children: React.ReactNode}> = ({children}) => {
  const [currentUser, setCurrentUser] = useState<UserAccount | null>(null);
  const [currentCompany, setCurrentCompany] = useState<BackendCompany | null>(null);
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [isAuthLoading, setIsAuthLoading] = useState(true);

  const [currency, setCurrencyState] = useState<CurrencyCode>(() => {
    try {
      const saved = localStorage.getItem(CURRENCY_STORAGE_KEY);
      if (saved === 'USD' || saved === 'ETB') {
        return saved;
      }
    } catch {
      // Ignore
    }
    return 'ETB';
  });

  const [activeBranch, setActiveBranch] = useState<string>('Simbatech Trading PLC — Addis Ababa HQ');
  const [permissionMatrix, setPermissionMatrix] = useState<PermissionMatrix>(INITIAL_PERMISSION_MATRIX);

  const persistUser = (user: UserAccount | null) => {
    setCurrentUser(user);
  };

  const loadAuthUser = async (response: AuthResponse): Promise<UserAccount> => {
    const profile = await getCurrentUser(response.tokens.access_token);
    return mapBackendUser(profile.user);
  };

  const saveAuthResponse = async (response: AuthResponse): Promise<UserAccount> => {
    const profile = await getCurrentUser(response.tokens.access_token);
    const user = mapBackendUser(profile.user);
    setAccessToken(response.tokens.access_token);
    persistUser(user);
    setCurrentCompany(profile.company);
    return user;
  };

  useEffect(() => {
    let active = true;
    refreshSession()
      .then(async (response) => {
        const user = await loadAuthUser(response);
        if (active) {
          setCurrentUser(user);
          setCurrentCompany(response.company);
          setAccessToken(response.tokens.access_token);
        }
      })
      .catch((error: unknown) => {
        if (
          error instanceof AuthApiError &&
          (error.status === 400 || error.status === 401)
        ) {
          return;
        }
        if (active) {
          console.error('Unable to restore backend session:', error);
        }
      })
      .finally(() => {
        if (active) {
          setIsAuthLoading(false);
        }
      });

    return () => {
      active = false;
    };
  }, []);

  const setCurrency = (next: CurrencyCode) => {
    setCurrencyState(next);
    try {
      localStorage.setItem(CURRENCY_STORAGE_KEY, next);
    } catch {
      // Ignore
    }
  };

  const formatCurrency = (amountEtb: number): string => {
    if (currency === 'USD') {
      const usd = amountEtb / ETB_PER_USD;
      return `$${usd.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2})}`;
    }
    return `ETB ${amountEtb.toLocaleString('en-US', {maximumFractionDigits: 0})}`;
  };

  const signInWithCredentials = async (email: string, password: string): Promise<UserAccount> => {
    const response = await login(email.trim().toLowerCase(), password);
    return saveAuthResponse(response);
  };

  const refreshAccessToken = async (): Promise<string> => {
    const response = await refreshSession();
    await saveAuthResponse(response);
    return response.tokens.access_token;
  };

  const registerWithBackend = async (input: {
    companyName: string;
    firstName: string;
    lastName: string;
    email: string;
    password: string;
  }): Promise<RegistrationOTPResponse> => {
    return registerOrganization(input);
  };

  const verifyRegistrationWithBackend = async (email: string, code: string): Promise<UserAccount> => {
    const response = await verifyRegistration(email, code);
    return saveAuthResponse(response);
  };

  const signInAsRole = (role: RoleKey): UserAccount => {
    const matched =
      SEED_USERS.find((u) => u.role === role && u.status === 'Active') ??
      SEED_USERS.find((u) => u.email === ROLE_METADATA[role].demoEmail) ??
      SEED_USERS[1];
    setAccessToken(null);
    setCurrentCompany(null);
    persistUser(matched);
    return matched;
  };

  const setSessionUser = (user: UserAccount) => {
    setAccessToken(null);
    setCurrentCompany(null);
    persistUser(user);
  };

  const signOut = async () => {
    const hasBackendSession = accessToken !== null;
    setAccessToken(null);
    setCurrentCompany(null);
    persistUser(null);
    if (hasBackendSession) {
      await logout();
    }
  };

  const changePassword = async (currentPassword: string, newPassword: string) => {
    if (!accessToken) {
      throw new Error('A backend-authenticated session is required to change your password.');
    }

    await changePasswordRequest(accessToken, currentPassword, newPassword);
    setAccessToken(null);
    setCurrentCompany(null);
    persistUser(null);
  };

  const hasPermission = (module: ModuleKey, action: PermissionAction = 'view'): boolean => {
    if (!currentUser) {
      return false;
    }
    return Boolean(permissionMatrix[currentUser.role]?.[module]?.[action]);
  };

  const togglePermission = (role: RoleKey, module: ModuleKey, action: PermissionAction) => {
    setPermissionMatrix((prev) => ({
      ...prev,
      [role]: {
        ...prev[role],
        [module]: {
          ...prev[role][module],
          [action]: !prev[role][module][action],
        },
      },
    }));
  };

  return (
    <AuthContext.Provider
      value={{
        currentUser,
        currentCompany,
        accessToken,
        isAuthLoading,
        isAuthenticated: Boolean(currentUser),
        currency,
        activeBranch,
        permissionMatrix,
        setCurrency,
        setActiveBranch,
        formatCurrency,
        signInWithCredentials,
        refreshAccessToken,
        registerOrganization: registerWithBackend,
        verifyOrganizationRegistration: verifyRegistrationWithBackend,
        changePassword,
        signInAsRole,
        setSessionUser,
        signOut,
        hasPermission,
        togglePermission,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return ctx;
}
