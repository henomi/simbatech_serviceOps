import React, {useState} from 'react';
import {ArrowRight, Layers, Lock, Mail, Moon, ShieldCheck, Sun} from 'lucide-react';
import {useAuth} from '../../context/AuthContext';
import {useRouter, Link} from '../../context/RouterContext';
import {useTheme} from '../../context/ThemeContext';
import {ROLE_METADATA} from '../../data/seedData';
import {RoleKey} from '../../types/domain';
import {Button} from '../../components/ui/Primitives';

const ROLE_PRESETS: RoleKey[] = [
  'org_owner',
  'ops_manager',
  'dispatcher',
  'supervisor',
  'technician',
  'customer',
  'super_admin',
];

const AuthBrandAside: React.FC<{title: string; subtitle: string}> = ({title, subtitle}) => (
  <aside className="lg:col-span-5 bg-brand text-on-brand p-8 lg:p-12 flex flex-col justify-between gap-8">
    <div className="flex items-center justify-between gap-3">
      <div className="flex items-center gap-3">
        <div className="w-9 h-9 rounded-sm bg-secondary flex items-center justify-center shrink-0">
          <Layers className="w-5 h-5 text-on-secondary" aria-hidden="true" />
        </div>
        <div>
          <p className="font-title text-title-md text-on-brand">Simbatech ServiceOps</p>
          <p className="font-label text-label-sm text-on-brand-container">Enterprise Field Operations</p>
        </div>
      </div>
    </div>

    <div className="flex flex-col gap-4">
      <span className="inline-flex w-fit items-center gap-1.5 px-2.5 py-1 rounded-xs bg-brand-container text-on-brand-container text-label-sm font-label">
        <ShieldCheck className="w-3.5 h-3.5 text-accent" aria-hidden="true" />
        Multi-Tenant · Zero-Trust RBAC
      </span>
      <h1 className="font-headline text-headline-lg text-on-brand text-balance">{title}</h1>
      <p className="text-body-md text-on-brand-container max-w-md text-pretty">{subtitle}</p>
    </div>

    <div className="pt-6 border-t border-brand-container flex flex-col gap-1.5 text-body-sm text-on-brand-container">
      <p>7 Role Workspaces · Conflict-Checked Dispatch · SLA & PM Automation</p>
      <p>© 2026 Simbatech Trading PLC · Addis Ababa, Ethiopia</p>
    </div>
  </aside>
);

const AuthThemeCorner: React.FC = () => {
  const {theme, toggleTheme} = useTheme();
  return (
    <button
      type="button"
      onClick={toggleTheme}
      aria-label={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
      className="fixed top-4 right-4 z-40 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-sm bg-surface-card border border-outline-strong text-label-md text-on-surface hover:bg-surface-subtle shadow-xs"
    >
      {theme === 'dark' ? <Sun className="w-4 h-4 text-warning" /> : <Moon className="w-4 h-4" />}
      <span>{theme === 'dark' ? 'Light' : 'Dark'}</span>
    </button>
  );
};

export const SignInPage: React.FC = () => {
  const {currentUser, signInWithCredentials, signInAsRole} = useAuth();
  const {navigate, query} = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const notice =
    query.get('passwordChanged') === '1' ? 'Password changed. Sign in with your new password.' : '';

  const redirectTo = query.get('redirect');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setIsSubmitting(true);
    try {
      const user = await signInWithCredentials(email, password);
      navigate(redirectTo || ROLE_METADATA[user.role].defaultRoute, {replace: true});
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Authentication failed.');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleQuickRole = (rk: RoleKey) => {
    const user = signInAsRole(rk);
    navigate(ROLE_METADATA[user.role].defaultRoute, {replace: true});
  };

  return (
    <div className="min-h-screen grid grid-cols-1 lg:grid-cols-12 bg-surface">
      <AuthThemeCorner />
      <AuthBrandAside
        title="Sign In to Your Operations Control Center"
        subtitle="Access work orders, technician dispatch schedules, preventive maintenance plans, SLA tracking, and customer service portals."
      />

      <main className="lg:col-span-7 p-6 sm:p-10 flex items-center justify-center">
        <div className="w-full max-w-lg flex flex-col gap-6">
          <div className="bg-surface-card border border-outline rounded-md p-6 sm:p-8 shadow-sm flex flex-col gap-5">
            <div>
              <h2 className="font-headline text-headline-md text-on-surface">Sign In</h2>
              <p className="text-body-sm text-on-surface-muted mt-1">
                Sign in with an account registered in this workspace.
              </p>
            </div>

            {currentUser ? (
              <div className="flex flex-col gap-2 rounded-sm border border-outline bg-surface p-3">
                <p className="text-body-sm text-on-surface-muted">
                  Already signed in as <span className="font-label text-on-surface">{currentUser.fullName}</span>.
                </p>
                <Button
                  type="button"
                  variant="secondary"
                  className="w-full justify-center"
                  onClick={() => navigate(ROLE_METADATA[currentUser.role].defaultRoute, {replace: true})}
                >
                  Continue to Your Workspace
                  <ArrowRight className="w-4 h-4" aria-hidden="true" />
                </Button>
              </div>
            ) : null}

            {notice ? (
              <div className="px-3.5 py-2.5 rounded-sm bg-success-container text-on-success-container text-body-sm">
                {notice}
              </div>
            ) : null}

            {error ? (
              <div className="px-3.5 py-2.5 rounded-sm bg-danger-container text-on-danger-container text-body-sm">
                {error}
              </div>
            ) : null}

            <form onSubmit={handleSubmit} className="flex flex-col gap-4">
              <label className="flex flex-col gap-1.5">
                <span className="text-label-md text-on-surface">Work Email</span>
                <div className="relative">
                  <Mail className="w-4 h-4 text-on-surface-muted absolute left-3 top-1/2 -translate-y-1/2" />
                  <input
                    type="email"
                    required
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="name@company.et"
                    className="w-full pl-9 pr-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
                  />
                </div>
              </label>

              <label className="flex flex-col gap-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-label-md text-on-surface">Password</span>
                  <Link to="/forgot-password" className="text-label-md text-secondary hover:underline">
                    Forgot password?
                  </Link>
                </div>
                <div className="relative">
                  <Lock className="w-4 h-4 text-on-surface-muted absolute left-3 top-1/2 -translate-y-1/2" />
                  <input
                    type="password"
                    required
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    className="w-full pl-9 pr-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
                  />
                </div>
              </label>

              <Button
                type="submit"
                variant="primary"
                disabled={isSubmitting}
                className="w-full justify-center py-2.5"
              >
                {isSubmitting ? 'Signing in...' : 'Sign In to Workspace'}
                <ArrowRight className="w-4 h-4" aria-hidden="true" />
              </Button>
            </form>

            <div className="pt-4 border-t border-outline flex flex-wrap items-center justify-between gap-2 text-body-sm">
              <Link to="/register" className="text-label-md text-secondary hover:underline">
                Register New Organization
              </Link>
              <Link to="/accept-invite" className="text-label-md text-on-surface-muted hover:text-on-surface">
                Have an invite code?
              </Link>
            </div>
          </div>

          <section className="bg-surface-card border border-outline rounded-md p-5 shadow-xs flex flex-col gap-3">
            <div>
              <h3 className="font-title text-title-md text-on-surface">Local Role Preview</h3>
              <p className="text-body-sm text-on-surface-muted">
                These seeded demo roles bypass backend sign-in and only preview the frontend.
              </p>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
              {ROLE_PRESETS.map((rk) => {
                const meta = ROLE_METADATA[rk];
                return (
                  <button
                    key={rk}
                    type="button"
                    onClick={() => handleQuickRole(rk)}
                    className="p-2.5 rounded-sm border border-outline bg-surface hover:border-secondary hover:bg-secondary-tint/40 text-left transition-colors"
                  >
                    <p className="text-label-md font-label text-on-surface">{meta.label}</p>
                    <p className="text-body-sm text-on-surface-muted truncate">{meta.demoEmail}</p>
                  </button>
                );
              })}
            </div>
          </section>
        </div>
      </main>
    </div>
  );
};

export default SignInPage;
