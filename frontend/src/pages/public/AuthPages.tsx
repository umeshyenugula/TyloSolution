import React, { useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import { ActionButton, BrandLogo, ErrorBanner } from '../../components/UI';

export function LoginPage({ portal }: { portal: 'STUDENT' | 'EVALUATOR' | 'ADMIN' }) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { refresh } = useAuth();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  const portalTitle =
    portal === 'STUDENT' ? 'Student Portal Login' : portal === 'EVALUATOR' ? 'Officer (Evaluator) Login' : 'Administrator Console Login';

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await apiRequest('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ email, password, portal }),
      });
      await refresh();
      const redirect = searchParams.get('redirect');
      if (redirect && portal === 'STUDENT') {
        navigate(redirect);
      } else if (portal === 'STUDENT') {
        navigate('/student/dashboard');
      } else if (portal === 'EVALUATOR') {
        navigate('/evaluator/dashboard');
      } else {
        navigate('/admin');
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-md px-4 py-16">
      <div className="card-sharp border-t-4 border-t-maroon p-8">
        <BrandLogo />
        <h1 className="mt-6 font-heading text-2xl font-bold">{portalTitle}</h1>
        <p className="mt-1 text-xs text-charcoal/70 dark:text-white/70">
          {portal === 'EVALUATOR'
            ? 'Authorized track evaluators provisioned by TyloSolution administrators.'
            : portal === 'ADMIN'
            ? 'Restricted administrative portal.'
            : 'Sign in to access your internship applications, modules, and certificates.'}
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          {error && <ErrorBanner message={error} />}
          <div>
            <label className="block text-xs font-semibold uppercase tracking-wider mb-1">Email Address</label>
            <input required type="email" autoComplete="email" className="input-field" value={email} onChange={(e) => setEmail(e.target.value)} />
          </div>
          <div>
            <label className="block text-xs font-semibold uppercase tracking-wider mb-1">Password</label>
            <input required type="password" autoComplete="current-password" className="input-field" value={password} onChange={(e) => setPassword(e.target.value)} />
          </div>
          <ActionButton type="submit" loading={loading} loadingText="Signing In..." className="btn-primary w-full uppercase tracking-wider text-xs py-3">
            Sign In
          </ActionButton>
        </form>

        <div className="mt-6 flex flex-wrap justify-between gap-2 border-t border-charcoal/10 pt-4 text-xs dark:border-charcoal-border">
          <Link to="/forgot-password" className="text-maroon hover:underline dark:text-gold">
            Forgot Password?
          </Link>
          {portal === 'STUDENT' && (
            <Link to="/student/register" className="font-semibold text-maroon hover:underline dark:text-gold">
              Create Student Account
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}

export function StudentRegisterPage() {
  const [form, setForm] = useState({
    full_name: '',
    email: '',
    phone: '',
    password: '',
    confirm_password: '',
    college: '',
    degree: '',
    department: '',
    academic_year: '3rd Year',
    graduation_year: 2027,
    country: 'India',
    state: '',
    city: '',
    linkedin_url: '',
    github_url: '',
    portfolio_url: '',
    accept_privacy_policy: false,
    accept_terms_conditions: false,
  });
  const [error, setError] = useState('');
  const [successMsg, setSuccessMsg] = useState('');
  const [resendMsg, setResendMsg] = useState('');
  const [loading, setLoading] = useState(false);
  const [resending, setResending] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (loading) return;
    setError('');
    setLoading(true);
    try {
      await apiRequest('/auth/register', {
        method: 'POST',
        body: JSON.stringify({ ...form, graduation_year: Number(form.graduation_year) }),
      });
      setSuccessMsg('Registration successful! Please check your email inbox (and spam folder) for the verification link to activate your account.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Registration failed');
    } finally {
      setLoading(false);
    }
  }

  async function resendEmail() {
    if (resending) return;
    setResendMsg('');
    setResending(true);
    try {
      await apiRequest('/auth/resend-verification', {
        method: 'POST',
        body: JSON.stringify({ email: form.email }),
      });
      setResendMsg('A new verification email has been dispatched.');
    } catch (err) {
      setResendMsg(err instanceof Error ? err.message : 'Failed to resend email');
    } finally {
      setResending(false);
    }
  }

  return (
    <div className="mx-auto max-w-3xl px-4 py-12">
      <div className="card-sharp border-t-4 border-t-maroon p-8">
        <h1 className="font-heading text-3xl font-bold">Student Account Registration</h1>
        <p className="mt-1 text-sm text-charcoal/70 dark:text-white/70">
          Complete your academic profile to apply for TyloSolution internship tracks.
        </p>

        {successMsg ? (
          <div className="mt-6 space-y-4 border border-emerald-700/40 bg-emerald-700/10 p-6 text-sm">
            <p className="font-semibold text-emerald-900 dark:text-emerald-300">{successMsg}</p>
            {resendMsg && <p className="text-xs text-charcoal/80 dark:text-white/80">{resendMsg}</p>}
            <div className="flex flex-wrap items-center gap-3">
              <Link to="/student/login" className="btn-primary text-xs uppercase tracking-wider">
                Proceed to Student Login
              </Link>
              <ActionButton type="button" loading={resending} loadingText="Resending..." onClick={resendEmail} className="btn-secondary text-xs uppercase tracking-wider">
                Resend Verification Email
              </ActionButton>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="mt-6 space-y-4">
            {error && <ErrorBanner message={error} />}
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Full Name *</label>
                <input required autoComplete="name" className="input-field" value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Email *</label>
                <input required type="email" autoComplete="email" className="input-field" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Phone Number *</label>
                <input required autoComplete="tel" placeholder="+91 9876543210" className="input-field" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">College / Institution *</label>
                <input required autoComplete="organization" className="input-field" value={form.college} onChange={(e) => setForm({ ...form, college: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Degree *</label>
                <input required placeholder="B.Tech / B.Sc / MCA" className="input-field" value={form.degree} onChange={(e) => setForm({ ...form, degree: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Department *</label>
                <input required placeholder="Computer Science" className="input-field" value={form.department} onChange={(e) => setForm({ ...form, department: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Current Academic Year *</label>
                <input required className="input-field" value={form.academic_year} onChange={(e) => setForm({ ...form, academic_year: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Graduation Year *</label>
                <input required type="number" min={1990} max={2040} className="input-field" value={form.graduation_year} onChange={(e) => setForm({ ...form, graduation_year: Number(e.target.value) })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Country *</label>
                <input required className="input-field" value={form.country} onChange={(e) => setForm({ ...form, country: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">State *</label>
                <input required className="input-field" value={form.state} onChange={(e) => setForm({ ...form, state: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">City *</label>
                <input required className="input-field" value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">GitHub / LinkedIn URL (Optional)</label>
                <input className="input-field" placeholder="https://github.com/..." value={form.github_url} onChange={(e) => setForm({ ...form, github_url: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Password (10+ chars, upper/lower/digit/symbol) *</label>
                <input required type="password" autoComplete="new-password" className="input-field" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase mb-1">Confirm Password *</label>
                <input required type="password" autoComplete="new-password" className="input-field" value={form.confirm_password} onChange={(e) => setForm({ ...form, confirm_password: e.target.value })} />
              </div>
            </div>

            <div className="space-y-2 border-t border-charcoal/10 pt-4 text-xs dark:border-charcoal-border">
              <label className="flex items-start gap-2">
                <input type="checkbox" required checked={form.accept_privacy_policy} onChange={(e) => setForm({ ...form, accept_privacy_policy: e.target.checked })} className="mt-0.5" />
                <span>
                  I have read and accept the <Link to="/privacy-policy" className="underline text-maroon dark:text-gold">Privacy Policy</Link> and{' '}
                  <Link to="/data-protection" className="underline text-maroon dark:text-gold">Data Protection Notice</Link>.
                </span>
              </label>
              <label className="flex items-start gap-2">
                <input type="checkbox" required checked={form.accept_terms_conditions} onChange={(e) => setForm({ ...form, accept_terms_conditions: e.target.checked })} className="mt-0.5" />
                <span>
                  I accept the <Link to="/terms" className="underline text-maroon dark:text-gold">Terms and Conditions</Link>.
                </span>
              </label>
            </div>

            <ActionButton type="submit" loading={loading} loadingText="Creating Account..." className="btn-primary w-full uppercase tracking-wider text-xs py-3">
              Register Student Account
            </ActionButton>
          </form>
        )}
      </div>
    </div>
  );
}

export function VerifyEmailPage() {
  const [params] = useSearchParams();
  const initialToken = params.get('token') || '';
  const [token, setToken] = useState(initialToken);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [loading, setLoading] = useState(false);

  async function verifyToken(tok: string) {
    setErr('');
    setLoading(true);
    try {
      await apiRequest('/auth/verify-email', { method: 'POST', body: JSON.stringify({ token: tok }) });
      setMsg('Email verified! Your student account is now active.');
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Verification failed');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (initialToken) {
      verifyToken(initialToken);
    }
  }, [initialToken]);

  async function verify(e?: React.FormEvent) {
    if (e) e.preventDefault();
    await verifyToken(token);
  }

  return (
    <div className="mx-auto max-w-md px-4 py-16">
      <div className="card-sharp border-t-4 border-t-maroon p-8 space-y-4">
        <h1 className="font-heading text-2xl font-bold">Verify Email Address</h1>
        {err && <ErrorBanner message={err} />}
        {msg ? (
          <div className="space-y-4">
            <p className="text-sm text-emerald-700 dark:text-emerald-300">{msg}</p>
            <Link to="/student/login" className="btn-primary w-full text-xs uppercase">Sign In Now</Link>
          </div>
        ) : (
          <form onSubmit={verify} className="space-y-4">
            <input required placeholder="Verification token" className="input-field" value={token} onChange={(e) => setToken(e.target.value)} />
            <ActionButton type="submit" loading={loading} loadingText="Verifying..." className="btn-primary w-full text-xs uppercase">
              Verify Email
            </ActionButton>
          </form>
        )}
      </div>
    </div>
  );
}

export function ForgotPasswordPage() {
  const [email, setEmail] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [loading, setLoading] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setErr('');
    setMsg('');
    setLoading(true);
    try {
      await apiRequest('/auth/forgot-password', {
        method: 'POST',
        body: JSON.stringify({ email }),
      });
      setMsg('If an account exists for that email, password reset instructions have been sent.');
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to process password reset request');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-md px-4 py-16">
      <div className="card-sharp border-t-4 border-t-maroon p-8 space-y-4">
        <h1 className="font-heading text-2xl font-bold">Password Recovery</h1>
        {err && <ErrorBanner message={err} />}
        {msg && <p className="text-sm text-emerald-700 dark:text-emerald-300">{msg}</p>}
        <form onSubmit={submit} className="space-y-4">
          <input required type="email" placeholder="Registered email" className="input-field" value={email} onChange={(e) => setEmail(e.target.value)} />
          <ActionButton type="submit" loading={loading} loadingText="Sending..." className="btn-primary w-full text-xs uppercase">
            Send Reset Link
          </ActionButton>
        </form>
      </div>
    </div>
  );
}

export function ResetPasswordPage({ mode = 'reset' }: { mode?: 'reset' | 'invite' }) {
  const [params] = useSearchParams();
  const [token, setToken] = useState(params.get('token') || '');
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [err, setErr] = useState('');
  const [done, setDone] = useState(false);
  const [loading, setLoading] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (loading) return;
    setErr('');
    setLoading(true);
    try {
      const path = mode === 'invite' ? '/auth/invitations/accept' : '/auth/reset-password';
      await apiRequest(path, {
        method: 'POST',
        body: JSON.stringify({ token, password, confirm_password: confirm }),
      });
      setDone(true);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Operation failed');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-md px-4 py-16">
      <div className="card-sharp border-t-4 border-t-maroon p-8 space-y-4">
        <h1 className="font-heading text-2xl font-bold">
          {mode === 'invite' ? 'Activate Evaluator Account' : 'Set New Password'}
        </h1>
        {err && <ErrorBanner message={err} />}
        {done ? (
          <div className="space-y-3">
            <p className="text-sm text-emerald-700 dark:text-emerald-300">
              {mode === 'invite' ? 'Account activated!' : 'Password updated and previous sessions revoked.'}
            </p>
            <Link to={mode === 'invite' ? '/officer/login' : '/student/login'} className="btn-primary w-full text-xs uppercase">
              Proceed to Login
            </Link>
          </div>
        ) : (
          <form onSubmit={submit} className="space-y-3">
            <input required placeholder="Token" className="input-field" value={token} onChange={(e) => setToken(e.target.value)} />
            <input required type="password" placeholder="New strong password" className="input-field" value={password} onChange={(e) => setPassword(e.target.value)} />
            <input required type="password" placeholder="Confirm password" className="input-field" value={confirm} onChange={(e) => setConfirm(e.target.value)} />
            <ActionButton type="submit" loading={loading} loadingText={mode === 'invite' ? 'Activating...' : 'Resetting...'} className="btn-primary w-full text-xs uppercase">
              {mode === 'invite' ? 'Activate Account' : 'Reset Password'}
            </ActionButton>
          </form>
        )}
      </div>
    </div>
  );
}
