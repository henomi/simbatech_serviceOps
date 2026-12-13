/**
 * @license
 * SPDX-License-Identifier: Apache-2.0
 */

import React, {lazy, Suspense, useEffect, useState} from 'react';
import {ThemeProvider} from './context/ThemeContext';
import {AuthProvider, useAuth} from './context/AuthContext';
import {AppDataProvider} from './context/AppDataContext';
import {RouterProvider, useRouter} from './context/RouterContext';
import {SeoHead} from './components/common/SeoHead';
import {
  ErrorBoundary,
  ForbiddenView,
  NotFoundView,
  RouteSuspenseFallback,
} from './components/common/ErrorBoundary';
import {AppShell} from './components/layout/AppShell';

// Lazy-loaded Route Pages
const SignInPage = lazy(() => import('./pages/auth/SignInPage'));
const RegisterOrgPage = lazy(() => import('./pages/auth/RegisterOrgPage'));
const ForgotPasswordPage = lazy(() =>
  import('./pages/auth/AuthRecoveryPages').then((m) => ({default: m.ForgotPasswordPage})),
);
const ResetPasswordPage = lazy(() =>
  import('./pages/auth/AuthRecoveryPages').then((m) => ({default: m.ResetPasswordPage})),
);
const InviteAcceptPage = lazy(() =>
  import('./pages/auth/AuthRecoveryPages').then((m) => ({default: m.InviteAcceptPage})),
);

const DashboardPage = lazy(() => import('./pages/ops/DashboardPage'));
const ServiceRequestsPage = lazy(() => import('./pages/ops/ServiceRequestsPage'));
const ServiceRequestDetailPage = lazy(() => import('./pages/ops/ServiceRequestDetailPage'));
const WorkOrdersPage = lazy(() => import('./pages/ops/WorkOrdersPage'));
const WorkOrderDetailPage = lazy(() => import('./pages/ops/WorkOrderDetailPage'));
const DispatchWorkspacePage = lazy(() => import('./pages/ops/DispatchWorkspacePage'));

const CustomersPage = lazy(() => import('./pages/directory/CustomersPage'));
const CustomerProfilePage = lazy(() => import('./pages/directory/CustomerProfilePage'));
const AssetsPage = lazy(() => import('./pages/directory/AssetsPage'));
const AssetProfilePage = lazy(() => import('./pages/directory/AssetProfilePage'));
const TechniciansPage = lazy(() => import('./pages/directory/TechniciansPage'));
const TechnicianProfilePage = lazy(() => import('./pages/directory/TechnicianProfilePage'));
const TeamManagementPage = lazy(() => import('./pages/directory/TeamManagementPage'));

const ServiceReportsPage = lazy(() => import('./pages/governance/ServiceReportsPage'));
const ServiceReportDetailPage = lazy(() => import('./pages/governance/ServiceReportDetailPage'));
const PreventiveMaintenancePage = lazy(() => import('./pages/governance/PreventiveMaintenancePage'));
const SlaManagementPage = lazy(() => import('./pages/governance/SlaManagementPage'));
const AnalyticsPage = lazy(() => import('./pages/governance/AnalyticsPage'));
const UsersManagementPage = lazy(() => import('./pages/governance/UsersManagementPage'));
const RolePermissionsPage = lazy(() => import('./pages/governance/RolePermissionsPage'));
const OrganizationSettingsPage = lazy(() => import('./pages/governance/OrganizationSettingsPage'));
const AuditLogsPage = lazy(() => import('./pages/governance/AuditLogsPage'));
const NotificationsPage = lazy(() => import('./pages/governance/NotificationsPage'));

const TechnicianDashboardPage = lazy(() => import('./pages/technician/TechnicianDashboardPage'));
const TechnicianWorkOrderDetailPage = lazy(
  () => import('./pages/technician/TechnicianWorkOrderDetailPage'),
);
const TechnicianExecutionPage = lazy(() => import('./pages/technician/TechnicianExecutionPage'));

const CustomerDashboardPage = lazy(() => import('./pages/portal/CustomerDashboardPage'));
const CustomerRequestsEquipmentPage = lazy(
  () => import('./pages/portal/CustomerRequestsEquipmentPage'),
);
const CustomerReportsFeedbackPage = lazy(() => import('./pages/portal/CustomerReportsFeedbackPage'));

const PlatformOverviewPage = lazy(() => import('./pages/admin/PlatformOverviewPage'));
const PlatformOrganizationsPage = lazy(() => import('./pages/admin/PlatformOrganizationsPage'));
const PlatformOrganizationDetailPage = lazy(
  () => import('./pages/admin/PlatformOrganizationDetailPage'),
);

function renderRouteComponent(routeId: string): React.ReactNode {
  switch (routeId) {
    case 'sign-in':
      return <SignInPage />;
    case 'register':
      return <RegisterOrgPage />;
    case 'forgot-password':
      return <ForgotPasswordPage />;
    case 'reset-password':
      return <ResetPasswordPage />;
    case 'accept-invite':
      return <InviteAcceptPage />;
    case 'dashboard':
      return <DashboardPage />;
    case 'service-requests':
      return <ServiceRequestsPage />;
    case 'service-request-detail':
      return <ServiceRequestDetailPage />;
    case 'work-orders':
      return <WorkOrdersPage />;
    case 'work-order-detail':
      return <WorkOrderDetailPage />;
    case 'dispatch':
      return <DispatchWorkspacePage />;
    case 'customers':
      return <CustomersPage />;
    case 'customer-detail':
      return <CustomerProfilePage />;
    case 'assets':
      return <AssetsPage />;
    case 'asset-detail':
      return <AssetProfilePage />;
    case 'technicians':
      return <TechniciansPage />;
    case 'technician-detail':
      return <TechnicianProfilePage />;
    case 'teams':
      return <TeamManagementPage />;
    case 'service-reports':
      return <ServiceReportsPage />;
    case 'service-report-detail':
      return <ServiceReportDetailPage />;
    case 'preventive-maintenance':
      return <PreventiveMaintenancePage />;
    case 'sla-management':
      return <SlaManagementPage />;
    case 'analytics':
      return <AnalyticsPage />;
    case 'users':
      return <UsersManagementPage />;
    case 'roles-matrix':
      return <RolePermissionsPage />;
    case 'settings':
      return <OrganizationSettingsPage />;
    case 'audit-logs':
      return <AuditLogsPage />;
    case 'notifications':
      return <NotificationsPage />;
    case 'tech-dashboard':
      return <TechnicianDashboardPage />;
    case 'tech-wo-detail':
      return <TechnicianWorkOrderDetailPage />;
    case 'tech-wo-execute':
      return <TechnicianExecutionPage />;
    case 'portal-dashboard':
      return <CustomerDashboardPage />;
    case 'portal-requests-equipment':
      return <CustomerRequestsEquipmentPage />;
    case 'portal-reports-feedback':
      return <CustomerReportsFeedbackPage />;
    case 'admin-overview':
      return <PlatformOverviewPage />;
    case 'admin-organizations':
      return <PlatformOrganizationsPage />;
    case 'admin-org-detail':
      return <PlatformOrganizationDetailPage />;
    default:
      return <NotFoundView path={routeId} />;
  }
}

const AppRouterOutlet: React.FC = () => {
  const {evaluation, pathname} = useRouter();
  const {isAuthLoading} = useAuth();

  if (isAuthLoading && pathname !== '/') {
    return <RouteSuspenseFallback />;
  }

  if (evaluation.status === 'redirect') {
    return <RouteSuspenseFallback />;
  }

  if (evaluation.status === 'not_found') {
    return (
      <AppShell>
        <NotFoundView path={evaluation.path} />
      </AppShell>
    );
  }

  if (evaluation.status === 'forbidden') {
    return (
      <AppShell>
        <ForbiddenView reason={evaluation.reason} />
      </AppShell>
    );
  }

  const {route} = evaluation.matched;
  const pageNode = (
    <ErrorBoundary key={pathname}>
      <Suspense fallback={<RouteSuspenseFallback />}>{renderRouteComponent(route.id)}</Suspense>
    </ErrorBoundary>
  );

  if (route.access === 'guest_only') {
    return pageNode;
  }

  return <AppShell>{pageNode}</AppShell>;
};

export default function App() {
  const [backendStatus, setBackendStatus] = useState<'checking' | 'connected' | 'unavailable'>(
    'checking',
  );

  useEffect(() => {
    const controller = new AbortController();

    const checkBackend = async () => {
      try {
        const response = await fetch('/api/health', {signal: controller.signal});
        if (!response.ok) {
          throw new Error(`Health check failed with HTTP ${response.status}`);
        }

        const data: unknown = await response.json();
        if (
          typeof data !== 'object' ||
          data === null ||
          !('status' in data) ||
          data.status !== 'ok'
        ) {
          throw new Error('Backend health check returned an unexpected response');
        }

        setBackendStatus('connected');
      } catch (error) {
        if (controller.signal.aborted) {
          return;
        }
        console.error('Backend health check failed:', error);
        setBackendStatus('unavailable');
      }
    };

    void checkBackend();
    return () => controller.abort();
  }, []);

  return (
    <ErrorBoundary>
      <ThemeProvider>
        <AuthProvider>
          <AppDataProvider>
            <RouterProvider>
              <SeoHead />
              <div
                role="status"
                aria-live="polite"
                className="fixed bottom-4 right-4 z-50 rounded-sm border border-outline bg-surface-card px-3 py-2 text-label-sm text-on-surface shadow-sm"
              >
                Backend: {backendStatus}
              </div>
              <AppRouterOutlet />
            </RouterProvider>
          </AppDataProvider>
        </AuthProvider>
      </ThemeProvider>
    </ErrorBoundary>
  );
}
