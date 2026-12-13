import {
  ModuleKey,
  OrganizationTenant,
  PermissionAction,
  PermissionMatrix,
  RoleKey,
  UserAccount,
} from '../types/domain';
import {ROLE_METADATA} from '../data/seedData';

export interface RouteSeoMeta {
  title: string;
  description: string;
}

export interface RouteDefinition {
  id: string;
  pattern: string;
  label: string;
  breadcrumbGroup: string;
  access: 'guest_only' | 'authenticated';
  allowedRoles?: RoleKey[];
  requiredPermission?: {module: ModuleKey; action?: PermissionAction};
  seo: RouteSeoMeta;
}

export const ROUTE_DEFINITIONS: RouteDefinition[] = [
  // Guest-Only Auth Routes
  {
    id: 'sign-in',
    pattern: '/sign-in',
    label: 'Sign In',
    breadcrumbGroup: 'Authentication',
    access: 'guest_only',
    seo: {
      title: 'Sign In — Simbatech ServiceOps',
      description: 'Sign in to Simbatech ServiceOps multi-tenant field service management workspace.',
    },
  },
  {
    id: 'register',
    pattern: '/register',
    label: 'Organization Registration',
    breadcrumbGroup: 'Onboarding',
    access: 'guest_only',
    seo: {
      title: 'Organization Registration — Simbatech ServiceOps',
      description: 'Provision a new Simbatech ServiceOps tenant workspace for your field service teams.',
    },
  },
  {
    id: 'forgot-password',
    pattern: '/forgot-password',
    label: 'Forgot Password',
    breadcrumbGroup: 'Authentication',
    access: 'guest_only',
    seo: {
      title: 'Forgot Password — Simbatech ServiceOps',
      description: 'Request a secure password reset link for your Simbatech ServiceOps account.',
    },
  },
  {
    id: 'reset-password',
    pattern: '/reset-password',
    label: 'Reset Password',
    breadcrumbGroup: 'Authentication',
    access: 'guest_only',
    seo: {
      title: 'Reset Password — Simbatech ServiceOps',
      description: 'Create a new password for your Simbatech ServiceOps workspace account.',
    },
  },
  {
    id: 'accept-invite',
    pattern: '/accept-invite',
    label: 'Accept Invitation',
    breadcrumbGroup: 'Onboarding',
    access: 'guest_only',
    seo: {
      title: 'Invitation Acceptance — Simbatech ServiceOps',
      description: 'Activate your invited technician, dispatcher, or supervisor account.',
    },
  },

  // Tenant Operations Routes
  {
    id: 'dashboard',
    pattern: '/dashboard',
    label: 'Operations Dashboard',
    breadcrumbGroup: 'Operations',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'dashboard', action: 'view'},
    seo: {
      title: 'Operations Dashboard — Simbatech ServiceOps',
      description: 'Live work orders, SLA compliance, technician utilization, and service performance KPIs.',
    },
  },
  {
    id: 'service-requests',
    pattern: '/service-requests',
    label: 'Service Requests',
    breadcrumbGroup: 'Operations',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'service_requests', action: 'view'},
    seo: {
      title: 'Service Requests — Simbatech ServiceOps',
      description: 'Triage incoming customer service requests and convert approved requests into work orders.',
    },
  },
  {
    id: 'service-request-detail',
    pattern: '/service-requests/:id',
    label: 'Service Request Detail',
    breadcrumbGroup: 'Service Requests',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'service_requests', action: 'view'},
    seo: {
      title: 'Service Request Details — Simbatech ServiceOps',
      description: 'Review customer issue details, assign team, or convert to an active field work order.',
    },
  },
  {
    id: 'work-orders',
    pattern: '/work-orders',
    label: 'Work Orders',
    breadcrumbGroup: 'Operations',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'work_orders', action: 'view'},
    seo: {
      title: 'Work Orders — Simbatech ServiceOps',
      description: 'Filter, track, and manage all corrective, preventive, installation, and emergency work orders.',
    },
  },
  {
    id: 'work-order-detail',
    pattern: '/work-orders/:id',
    label: 'Work Order Lifecycle',
    breadcrumbGroup: 'Work Orders',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'work_orders', action: 'view'},
    seo: {
      title: 'Work Order Lifecycle — Simbatech ServiceOps',
      description: 'Track the 10-step work order lifecycle, checklist completion, parts usage, and activity log.',
    },
  },
  {
    id: 'dispatch',
    pattern: '/dispatch',
    label: 'Dispatch Workspace',
    breadcrumbGroup: 'Operations',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher'],
    requiredPermission: {module: 'dispatch', action: 'view'},
    seo: {
      title: 'Dispatch Workspace — Simbatech ServiceOps',
      description: 'Schedule unassigned work orders and validate technician conflicts, hours, and certifications.',
    },
  },
  {
    id: 'customers',
    pattern: '/customers',
    label: 'Customers',
    breadcrumbGroup: 'Directory',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'customers', action: 'view'},
    seo: {
      title: 'Customers — Simbatech ServiceOps',
      description: 'Manage B2B and individual customer accounts, contracts, and service sites.',
    },
  },
  {
    id: 'customer-detail',
    pattern: '/customers/:id',
    label: 'Customer Profile',
    breadcrumbGroup: 'Customers',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'customers', action: 'view'},
    seo: {
      title: 'Customer Profile & Locations — Simbatech ServiceOps',
      description: 'Inspect customer branches, registered assets, service requests, and SLA history.',
    },
  },
  {
    id: 'assets',
    pattern: '/assets',
    label: 'Assets',
    breadcrumbGroup: 'Directory',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'assets', action: 'view'},
    seo: {
      title: 'Equipment & Assets — Simbatech ServiceOps',
      description: 'Track generators, chillers, UPS units, warranty coverage, and maintenance logs.',
    },
  },
  {
    id: 'asset-detail',
    pattern: '/assets/:id',
    label: 'Asset Profile',
    breadcrumbGroup: 'Assets',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'assets', action: 'view'},
    seo: {
      title: 'Asset Profile & Maintenance History — Simbatech ServiceOps',
      description: 'Equipment specifications, QR tag, warranty status, documents, and complete repair ledger.',
    },
  },
  {
    id: 'technicians',
    pattern: '/technicians',
    label: 'Technicians',
    breadcrumbGroup: 'Directory',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'technicians', action: 'view'},
    seo: {
      title: 'Technicians & Availability — Simbatech ServiceOps',
      description: 'Monitor field technician skills, availability status, active jobs, and performance.',
    },
  },
  {
    id: 'technician-detail',
    pattern: '/technicians/:id',
    label: 'Technician Profile',
    breadcrumbGroup: 'Technicians',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'technicians', action: 'view'},
    seo: {
      title: 'Technician Performance Profile — Simbatech ServiceOps',
      description: 'Certifications, first-time fix rate, utilization metrics, and assigned jobs.',
    },
  },
  {
    id: 'teams',
    pattern: '/teams',
    label: 'Team Management',
    breadcrumbGroup: 'Directory',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'teams', action: 'view'},
    seo: {
      title: 'Team Management & Workload — Simbatech ServiceOps',
      description: 'Organize multi-specialty technician crews and balance regional dispatch capacity.',
    },
  },
  {
    id: 'service-reports',
    pattern: '/service-reports',
    label: 'Service Reports',
    breadcrumbGroup: 'Quality',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'service_reports', action: 'view'},
    seo: {
      title: 'Service Reports Review Queue — Simbatech ServiceOps',
      description: 'Review field execution reports, checklists, parts consumed, and approve job completion.',
    },
  },
  {
    id: 'service-report-detail',
    pattern: '/service-reports/:id',
    label: 'Service Report Approval',
    breadcrumbGroup: 'Service Reports',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'service_reports', action: 'view'},
    seo: {
      title: 'Service Report Approval — Simbatech ServiceOps',
      description: 'Inspect technician diagnosis, customer sign-off, and approve or request corrections.',
    },
  },
  {
    id: 'preventive-maintenance',
    pattern: '/preventive-maintenance',
    label: 'Preventive Maintenance',
    breadcrumbGroup: 'Phase 2',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'preventive_maintenance', action: 'view'},
    seo: {
      title: 'Preventive Maintenance Plans — Simbatech ServiceOps',
      description: 'Configure recurring equipment maintenance schedules and automatic work order generation.',
    },
  },
  {
    id: 'sla-management',
    pattern: '/sla-management',
    label: 'SLA Management',
    breadcrumbGroup: 'Phase 2',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'dispatcher', 'supervisor'],
    requiredPermission: {module: 'sla_management', action: 'view'},
    seo: {
      title: 'SLA Policies & Compliance — Simbatech ServiceOps',
      description: 'Monitor response and resolution targets across Critical, High, Medium, and Low priorities.',
    },
  },
  {
    id: 'analytics',
    pattern: '/analytics',
    label: 'Analytics & Reporting',
    breadcrumbGroup: 'Insights',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'supervisor'],
    requiredPermission: {module: 'analytics', action: 'view'},
    seo: {
      title: 'Operations Analytics — Simbatech ServiceOps',
      description: 'First-time fix rates, SLA attainment trends, revenue breakdown, and technician output.',
    },
  },
  {
    id: 'notifications',
    pattern: '/notifications',
    label: 'Notifications Center',
    breadcrumbGroup: 'Alerts',
    access: 'authenticated',
    requiredPermission: {module: 'notifications', action: 'view'},
    seo: {
      title: 'Unified Alert Center — Simbatech ServiceOps',
      description: 'Real-time operational notifications for assignments, SLA risks, and approvals.',
    },
  },
  {
    id: 'users',
    pattern: '/users',
    label: 'Users & Access',
    breadcrumbGroup: 'Governance',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager'],
    requiredPermission: {module: 'users_roles', action: 'view'},
    seo: {
      title: 'User Management — Simbatech ServiceOps',
      description: 'Invite staff, assign operational roles, and manage MFA & account status.',
    },
  },
  {
    id: 'roles-matrix',
    pattern: '/roles-matrix',
    label: 'Role & Permission Matrix',
    breadcrumbGroup: 'Governance',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager'],
    requiredPermission: {module: 'users_roles', action: 'view'},
    seo: {
      title: 'Role & Permission Matrix — Simbatech ServiceOps',
      description: 'Configure granular module permissions across all 7 ServiceOps roles.',
    },
  },
  {
    id: 'settings',
    pattern: '/settings',
    label: 'Organization Settings',
    breadcrumbGroup: 'Governance',
    access: 'authenticated',
    allowedRoles: ['org_owner'],
    requiredPermission: {module: 'settings', action: 'view'},
    seo: {
      title: 'Organization Settings — Simbatech ServiceOps',
      description: 'Configure currency, working hours, dispatch rules, and security defaults.',
    },
  },
  {
    id: 'audit-logs',
    pattern: '/audit-logs',
    label: 'Audit Logs',
    breadcrumbGroup: 'Security',
    access: 'authenticated',
    allowedRoles: ['org_owner', 'ops_manager', 'super_admin'],
    requiredPermission: {module: 'audit_logs', action: 'view'},
    seo: {
      title: 'Immutable Security Audit Trail — Simbatech ServiceOps',
      description: 'Tamper-evident log of authentication, dispatch, approval, and permission changes.',
    },
  },

  // Field Technician Mobile & Responsive Routes
  {
    id: 'tech-dashboard',
    pattern: '/technician/dashboard',
    label: 'My Assignments',
    breadcrumbGroup: 'Field App',
    access: 'authenticated',
    allowedRoles: ['technician'],
    requiredPermission: {module: 'work_orders', action: 'view'},
    seo: {
      title: 'Technician Assignments — Simbatech ServiceOps',
      description: 'View today’s field assignments, accept or decline jobs, and track shift status.',
    },
  },
  {
    id: 'tech-wo-detail',
    pattern: '/technician/work-orders/:id',
    label: 'Assignment Details',
    breadcrumbGroup: 'Field App',
    access: 'authenticated',
    allowedRoles: ['technician'],
    requiredPermission: {module: 'work_orders', action: 'view'},
    seo: {
      title: 'Field Work Order Details — Simbatech ServiceOps',
      description: 'Site access instructions, asset details, checklist preview, and start-job controls.',
    },
  },
  {
    id: 'tech-wo-execute',
    pattern: '/technician/work-orders/:id/execute',
    label: 'Work Execution & Report',
    breadcrumbGroup: 'Field App',
    access: 'authenticated',
    allowedRoles: ['technician'],
    requiredPermission: {module: 'service_reports', action: 'create'},
    seo: {
      title: 'Work Execution & Field Report — Simbatech ServiceOps',
      description: 'Record diagnosis, work logs, inspection checklist, spare parts, and customer sign-off.',
    },
  },

  // Customer Portal Phase 2 Routes (Strictly Isolated to Customer's Organization)
  {
    id: 'portal-dashboard',
    pattern: '/portal/dashboard',
    label: 'Customer Dashboard',
    breadcrumbGroup: 'Customer Portal',
    access: 'authenticated',
    allowedRoles: ['customer'],
    requiredPermission: {module: 'customer_portal', action: 'view'},
    seo: {
      title: 'Customer Portal — Simbatech ServiceOps',
      description: 'Track open service requests, upcoming technician visits, and registered equipment.',
    },
  },
  {
    id: 'portal-requests-equipment',
    pattern: '/portal/requests-equipment',
    label: 'Requests & Equipment',
    breadcrumbGroup: 'Customer Portal',
    access: 'authenticated',
    allowedRoles: ['customer'],
    requiredPermission: {module: 'customer_portal', action: 'view'},
    seo: {
      title: 'My Requests & Equipment — Customer Portal — Simbatech ServiceOps',
      description: 'View service request progress, site appointments, equipment inventory, and repair history.',
    },
  },
  {
    id: 'portal-reports-feedback',
    pattern: '/portal/reports-feedback',
    label: 'Reports, Feedback & Settings',
    breadcrumbGroup: 'Customer Portal',
    access: 'authenticated',
    allowedRoles: ['customer'],
    requiredPermission: {module: 'customer_portal', action: 'view'},
    seo: {
      title: 'Service Reports & Feedback — Customer Portal — Simbatech ServiceOps',
      description: 'Review completed field reports, provide customer acknowledgment, and update portal preferences.',
    },
  },

  // Platform Super Admin Control Plane (Zero-Trust Isolated from Tenant Operations)
  {
    id: 'admin-overview',
    pattern: '/admin/overview',
    label: 'Platform Overview',
    breadcrumbGroup: 'Platform Control',
    access: 'authenticated',
    allowedRoles: ['super_admin'],
    requiredPermission: {module: 'platform_admin', action: 'view'},
    seo: {
      title: 'Platform Super Admin Overview — Simbatech ServiceOps',
      description: 'SaaS tenant health, onboarding requests, active seats, and infrastructure integrations.',
    },
  },
  {
    id: 'admin-organizations',
    pattern: '/admin/organizations',
    label: 'Organizations & Governance',
    breadcrumbGroup: 'Platform Control',
    access: 'authenticated',
    allowedRoles: ['super_admin'],
    requiredPermission: {module: 'platform_admin', action: 'view'},
    seo: {
      title: 'Organizations Governance — Simbatech ServiceOps',
      description: 'Manage tenant subscriptions, global user accounts, audit logs, and platform settings.',
    },
  },
  {
    id: 'admin-org-detail',
    pattern: '/admin/organizations/:id',
    label: 'Organization Detail',
    breadcrumbGroup: 'Organizations',
    access: 'authenticated',
    allowedRoles: ['super_admin'],
    requiredPermission: {module: 'platform_admin', action: 'view'},
    seo: {
      title: 'Organization Metadata & Lifecycle — Simbatech ServiceOps',
      description: 'Inspect tenant metadata, seat utilization, and approve, suspend, or reactivate access.',
    },
  },
];

export interface MatchedRoute {
  route: RouteDefinition;
  params: Record<string, string>;
}

export type MiddlewareEvaluation =
  | {
      status: 'ok';
      matched: MatchedRoute;
    }
  | {
      status: 'redirect';
      to: string;
      reason: string;
    }
  | {
      status: 'forbidden';
      matched: MatchedRoute;
      reason: string;
    }
  | {
      status: 'not_found';
      path: string;
    };

export function matchRoutePattern(path: string): MatchedRoute | null {
  const clean = path === '/' ? '/' : path.replace(/\/+$/, '');
  const segments = clean.split('/').filter(Boolean);

  for (const route of ROUTE_DEFINITIONS) {
    const patternSegments = route.pattern.split('/').filter(Boolean);
    if (patternSegments.length !== segments.length) continue;

    const params: Record<string, string> = {};
    let isMatch = true;
    for (let i = 0; i < patternSegments.length; i++) {
      const pat = patternSegments[i];
      const seg = segments[i];
      if (pat.startsWith(':')) {
        params[pat.slice(1)] = decodeURIComponent(seg);
      } else if (pat !== seg) {
        isMatch = false;
        break;
      }
    }
    if (isMatch) {
      return {route, params};
    }
  }
  return null;
}

export function evaluateRouteMiddleware(input: {
  pathname: string;
  currentUser: UserAccount | null;
  organizations: OrganizationTenant[];
  permissionMatrix: PermissionMatrix;
}): MiddlewareEvaluation {
  const {pathname, currentUser, organizations, permissionMatrix} = input;
  const cleanPath = pathname === '' ? '/' : pathname;

  // Show sign-in on startup; authenticated users can explicitly continue to their workspace.
  if (cleanPath === '/') {
    const signInRoute = ROUTE_DEFINITIONS.find((route) => route.id === 'sign-in');
    if (!signInRoute) {
      return {status: 'not_found', path: cleanPath};
    }
    return {status: 'ok', matched: {route: signInRoute, params: {}}};
  }

  const matched = matchRoutePattern(cleanPath);
  if (!matched) {
    return {status: 'not_found', path: cleanPath};
  }

  const {route} = matched;

  // 1. Guest-only middleware (prevent authenticated users from landing back on login/register)
  if (route.access === 'guest_only') {
    if (currentUser) {
      return {
        status: 'redirect',
        to: ROLE_METADATA[currentUser.role].defaultRoute,
        reason: 'Already authenticated',
      };
    }
    return {status: 'ok', matched};
  }

  // 2. Authentication middleware
  if (!currentUser) {
    const redirectParam = encodeURIComponent(cleanPath);
    return {
      status: 'redirect',
      to: `/sign-in?redirect=${redirectParam}`,
      reason: 'Authentication required',
    };
  }

  // 3. Tenant isolation & organization status middleware
  if (currentUser.role !== 'super_admin') {
    const org = organizations.find((o) => o.id === currentUser.orgId);
    if (org && (org.status === 'Suspended' || org.status === 'Deactivated')) {
      return {
        status: 'forbidden',
        matched,
        reason: `Organization "${org.name}" is currently ${org.status}. Contact Platform Support.`,
      };
    }
  }

  // 4. Role Guard middleware (enforces strict boundaries e.g. Super Admin zero-trust, Customer Portal, Technician App)
  if (route.allowedRoles && !route.allowedRoles.includes(currentUser.role)) {
    return {
      status: 'forbidden',
      matched,
      reason: `${ROLE_METADATA[currentUser.role].label} does not have role clearance for "${route.label}".`,
    };
  }

  // 5. Dynamic RBAC Permission Matrix middleware
  if (route.requiredPermission) {
    const action = route.requiredPermission.action ?? 'view';
    const allowed = Boolean(permissionMatrix[currentUser.role]?.[route.requiredPermission.module]?.[action]);
    if (!allowed) {
      return {
        status: 'forbidden',
        matched,
        reason: `Permission "${route.requiredPermission.module}.${action}" is disabled for ${ROLE_METADATA[currentUser.role].label} in the Role Matrix.`,
      };
    }
  }

  return {status: 'ok', matched};
}
