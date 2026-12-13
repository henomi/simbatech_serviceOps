import React, {useState} from 'react';
import {Layers, Moon, Sun} from 'lucide-react';
import {useAuth} from '../../context/AuthContext';
import {useRouter, Link} from '../../context/RouterContext';
import {useTheme} from '../../context/ThemeContext';
import {Button} from '../../components/ui/Primitives';

export const RegisterOrgPage: React.FC = () => {
  const {registerOrganization, verifyOrganizationRegistration, setCurrency} = useAuth();
  const {navigate} = useRouter();
  const {theme, toggleTheme} = useTheme();

  const [orgName, setOrgName] = useState('');
  const [city, setCity] = useState('Addis Ababa');
  const [defaultCurrency, setDefaultCurrency] = useState<'ETB' | 'USD'>('ETB');
  const [ownerName, setOwnerName] = useState('');
  const [phone, setPhone] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [verificationCode, setVerificationCode] = useState('');
  const [pendingEmail, setPendingEmail] = useState('');
  const [verificationStep, setVerificationStep] = useState(false);
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    const [firstName, ...lastNameParts] = ownerName.trim().split(/\s+/);
    if (!firstName || lastNameParts.length === 0) {
      setError('Enter the owner’s first and last name.');
      return;
    }

    setIsSubmitting(true);
    try {
      const result = await registerOrganization({
        companyName: orgName.trim(),
        firstName,
        lastName: lastNameParts.join(' '),
        email: email.trim().toLowerCase(),
        password,
      });
      setPendingEmail(result.email);
      setVerificationStep(true);
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Organization registration failed.');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setIsSubmitting(true);
    try {
      await verifyOrganizationRegistration(pendingEmail, verificationCode.trim());
      setCurrency(defaultCurrency);
      navigate('/dashboard', {replace: true});
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Unable to verify your email.');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleResendCode = async () => {
    setError('');
    setIsSubmitting(true);
    try {
      const result = await registerOrganization({
        companyName: orgName.trim(),
        firstName: ownerName.trim().split(/\s+/)[0],
        lastName: ownerName.trim().split(/\s+/).slice(1).join(' '),
        email: pendingEmail,
        password,
      });
      setPendingEmail(result.email);
      setVerificationCode('');
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Unable to resend the verification code.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen grid grid-cols-1 lg:grid-cols-12 bg-surface">
      <button
        type="button"
        onClick={toggleTheme}
        aria-label="Toggle theme"
        className="fixed top-4 right-4 z-40 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-sm bg-surface-card border border-outline-strong text-label-md text-on-surface hover:bg-surface-subtle shadow-xs"
      >
        {theme === 'dark' ? <Sun className="w-4 h-4 text-warning" /> : <Moon className="w-4 h-4" />}
        <span>{theme === 'dark' ? 'Light' : 'Dark'}</span>
      </button>

      <aside className="lg:col-span-5 bg-brand text-on-brand p-8 lg:p-12 flex flex-col justify-between gap-8">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-sm bg-secondary flex items-center justify-center shrink-0">
            <Layers className="w-5 h-5 text-on-secondary" aria-hidden="true" />
          </div>
          <div>
            <p className="font-title text-title-md text-on-brand">Simbatech ServiceOps</p>
            <p className="font-label text-label-sm text-on-brand-container">Enterprise Onboarding</p>
          </div>
        </div>

        <div className="flex flex-col gap-4">
          <h1 className="font-headline text-headline-lg text-on-brand text-balance">
            Register Your Organization
          </h1>
          <p className="text-body-md text-on-brand-container max-w-md">
            Provision an isolated tenant workspace for your field teams, dispatchers, customers, and equipment assets.
          </p>
        </div>

        <p className="text-body-sm text-on-brand-container">
          © 2026 Simbatech Trading PLC · Addis Ababa, Ethiopia
        </p>
      </aside>

      <main className="lg:col-span-7 p-6 sm:p-10 flex items-center justify-center">
        <div className="w-full max-w-lg bg-surface-card border border-outline rounded-md p-6 sm:p-8 shadow-sm flex flex-col gap-5">
          <div>
            <h2 className="font-headline text-headline-md text-on-surface">
              {verificationStep ? 'Verify Your Email' : 'Organization Registration'}
            </h2>
            <p className="text-body-sm text-on-surface-muted mt-1">
              {verificationStep
                ? `Enter the 6-digit code sent to ${pendingEmail}.`
                : 'Create your organization workspace and Organization Owner account.'}
            </p>
          </div>

          {error ? (
            <div className="px-3.5 py-2.5 rounded-sm bg-danger-container text-on-danger-container text-body-sm">
              {error}
            </div>
          ) : null}

          <form onSubmit={verificationStep ? handleVerify : handleSubmit} className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            {verificationStep ? (
              <>
                <label className="flex flex-col gap-1.5 sm:col-span-2">
                  <span className="text-label-md text-on-surface">Email Verification Code *</span>
                  <input
                    type="text"
                    required
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    pattern="[0-9]{6}"
                    maxLength={6}
                    value={verificationCode}
                    onChange={(e) => setVerificationCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
                    placeholder="6-digit code"
                    className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
                  />
                </label>
                <Button
                  type="submit"
                  variant="primary"
                  disabled={isSubmitting}
                  className="sm:col-span-2 w-full justify-center py-2.5"
                >
                  {isSubmitting ? 'Verifying...' : 'Verify Email & Create Account'}
                </Button>
                <Button
                  type="button"
                  variant="secondary"
                  disabled={isSubmitting}
                  className="sm:col-span-2 w-full justify-center py-2.5"
                  onClick={() => void handleResendCode()}
                >
                  Resend Verification Code
                </Button>
              </>
            ) : (
              <>
            <label className="flex flex-col gap-1.5 sm:col-span-2">
              <span className="text-label-md text-on-surface">Organization Name *</span>
              <input
                type="text"
                required
                value={orgName}
                onChange={(e) => setOrgName(e.target.value)}
                placeholder="e.g. Abyssinia Power Solutions PLC"
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <label className="flex flex-col gap-1.5">
              <span className="text-label-md text-on-surface">City *</span>
              <input
                type="text"
                required
                value={city}
                onChange={(e) => setCity(e.target.value)}
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <label className="flex flex-col gap-1.5">
              <span className="text-label-md text-on-surface">Default Currency</span>
              <select
                value={defaultCurrency}
                onChange={(e) => setDefaultCurrency(e.target.value as 'ETB' | 'USD')}
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              >
                <option value="ETB">ETB — Ethiopian Birr</option>
                <option value="USD">USD — US Dollar</option>
              </select>
            </label>

            <label className="flex flex-col gap-1.5">
              <span className="text-label-md text-on-surface">Owner Full Name *</span>
              <input
                type="text"
                required
                value={ownerName}
                onChange={(e) => setOwnerName(e.target.value)}
                placeholder="Abebe Tadesse"
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <label className="flex flex-col gap-1.5">
              <span className="text-label-md text-on-surface">Phone *</span>
              <input
                type="tel"
                required
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                placeholder="+251 911 XXX XXX"
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <label className="flex flex-col gap-1.5 sm:col-span-2">
              <span className="text-label-md text-on-surface">Work Email *</span>
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="owner@company.com.et"
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <label className="flex flex-col gap-1.5 sm:col-span-2">
              <span className="text-label-md text-on-surface">Password *</span>
              <input
                type="password"
                required
                minLength={8}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Minimum 8 characters"
                className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface focus:border-secondary focus:outline-none"
              />
            </label>

            <Button
              type="submit"
              variant="primary"
              disabled={isSubmitting}
              className="sm:col-span-2 w-full justify-center py-2.5"
            >
              {isSubmitting ? 'Sending verification code...' : 'Continue with Email Verification'}
            </Button>
              </>
            )}
          </form>

          <div className="pt-4 border-t border-outline flex items-center justify-between text-body-sm">
            <span className="text-on-surface-muted">Already registered?</span>
            <Link to="/sign-in" className="text-label-md text-secondary hover:underline">
              Sign In
            </Link>
          </div>
        </div>
      </main>
    </div>
  );
};

export default RegisterOrgPage;
