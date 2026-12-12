import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { Award, CheckCircle2, CreditCard, Download, FileText, Lock, Upload } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import {
  Certificate, InternshipTrack, PaymentDetail, ScoreSummary,
  StudentProfile, TrackApplication, User,
} from '../../types';
import { formatCurrencyINR, formatDateIST, formatDateTimeIST } from '../../utils/format';
import { ActionButton, EmptyPanel, ErrorBanner, LoadingPanel, StatusBadge } from '../../components/UI';

export function StudentOverviewPage() {
  const { displayName } = useAuth();
  const [profile, setProfile] = useState<StudentProfile | null>(null);
  const [apps, setApps] = useState<TrackApplication[]>([]);
  const [progress, setProgress] = useState<ScoreSummary[]>([]);
  const [certs, setCerts] = useState<Certificate[]>([]);
  const [payments, setPayments] = useState<PaymentDetail[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      apiRequest<{ user: User; profile: StudentProfile }>('/students/me'),
      apiRequest<TrackApplication[]>('/students/me/applications'),
      apiRequest<ScoreSummary[]>('/students/me/progress'),
      apiRequest<Certificate[]>('/students/me/certificates'),
      apiRequest<PaymentDetail[]>('/payments/me'),
    ])
      .then(([p, a, pr, c, pay]) => {
        setProfile(p.profile);
        setApps(a || []);
        setProgress(pr || []);
        setCerts(c || []);
        setPayments(pay || []);
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <LoadingPanel />;

  const profileFields = profile
    ? [profile.full_name, profile.phone, profile.college, profile.degree, profile.resume_path, profile.linkedin_url || profile.github_url].filter(Boolean).length
    : 0;
  const profilePct = Math.round((profileFields / 6) * 100);
  const activeCount = apps.filter((a) => a.status === 'ACCEPTED').length;
  const pendingCount = apps.filter((a) => !['ACCEPTED', 'REJECTED', 'WITHDRAWN', 'CANCELLED'].includes(a.status)).length;
  const completedModules = progress.reduce((s, x) => s + x.completed_modules, 0);
  const totalModules = progress.reduce((s, x) => s + x.total_modules, 0);
  const evaluatedAssigns = progress.reduce((s, x) => s + x.evaluated_assignments, 0);
  const pendingAssigns = progress.reduce((s, x) => s + Math.max(0, x.total_assignments - x.submitted_assignments), 0);

  return (
    <div className="space-y-6">
      <div className="card-sharp border-l-4 border-l-maroon p-6">
        <p className="text-xs font-bold uppercase tracking-widest text-maroon dark:text-gold">Welcome Back</p>
        <h1 className="mt-1 font-heading text-3xl font-bold">{displayName}</h1>
        <p className="mt-1 text-sm text-charcoal/70 dark:text-white/70">
          Profile completion: <strong>{profilePct}%</strong> • Active Internships: <strong>{activeCount}</strong>
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[
          { label: 'Active Internships', value: activeCount },
          { label: 'Pending Applications', value: pendingCount },
          { label: 'Modules Completed', value: `${completedModules}/${totalModules}` },
          { label: 'Evaluated / Pending Tasks', value: `${evaluatedAssigns} / ${pendingAssigns}` },
        ].map((kpi) => (
          <div key={kpi.label} className="card-sharp p-5">
            <p className="text-xs font-semibold uppercase tracking-wider text-charcoal/60 dark:text-white/60">{kpi.label}</p>
            <p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{kpi.value}</p>
          </div>
        ))}
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <div className="card-sharp p-6 space-y-4">
          <h2 className="font-heading text-xl font-bold">Programme Progress</h2>
          {progress.length === 0 ? (
            <p className="text-sm text-charcoal/70 dark:text-white/70">
              No active accepted internships yet. <Link to="/student/dashboard/explore" className="underline text-maroon dark:text-gold">Explore Tracks</Link>
            </p>
          ) : (
            progress.map((p) => {
              const modPct = p.total_modules > 0 ? Math.round((p.completed_modules / p.total_modules) * 100) : 0;
              return (
                <div key={p.track_id} className="border border-charcoal/10 p-4 dark:border-charcoal-border space-y-2">
                  <div className="flex justify-between text-sm font-semibold">
                    <span>Modules: {p.completed_modules}/{p.total_modules}</span>
                    <span>Score: {p.final_percentage}% ({p.achievement_level})</span>
                  </div>
                  <div className="h-2 w-full bg-charcoal/10 dark:bg-white/10">
                    <div className="h-2 bg-maroon" style={{ width: `${modPct}%` }} />
                  </div>
                </div>
              );
            })
          )}
        </div>

        <div className="card-sharp p-6 space-y-4">
          <h2 className="font-heading text-xl font-bold">Certificates & Payments</h2>
          <p className="text-sm">Issued Certificates: <strong>{certs.filter((c) => c.status === 'VALID').length}</strong></p>
          <p className="text-sm">Recorded Payments: <strong>{payments.length}</strong></p>
          <div className="flex flex-wrap gap-3 pt-2">
            <Link to="/student/dashboard/modules" className="btn-primary text-xs uppercase">Continue Learning</Link>
            <Link to="/student/dashboard/certificates" className="btn-secondary text-xs uppercase">View Certificates</Link>
          </div>
        </div>
      </div>
    </div>
  );
}

export function StudentProfilePage() {
  const [user, setUser] = useState<User | null>(null);
  const [profile, setProfile] = useState<StudentProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [saving, setSaving] = useState(false);
  const [uploadingKind, setUploadingKind] = useState<'resume' | 'photo' | null>(null);

  async function load() {
    setLoading(true);
    try {
      const d = await apiRequest<{ user: User; profile: StudentProfile }>('/students/me');
      setUser(d.user);
      setProfile(d.profile);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    if (!profile || saving) return;
    setErr('');
    setMsg('');
    setSaving(true);
    try {
      const updated = await apiRequest<StudentProfile>('/students/me', {
        method: 'PATCH',
        body: JSON.stringify(profile),
      });
      setProfile(updated);
      setMsg('Profile updated successfully.');
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Update failed');
    } finally {
      setSaving(false);
    }
  }

  async function uploadFile(kind: 'resume' | 'photo', file: File | null) {
    if (!file || uploadingKind) return;
    setErr('');
    setMsg('');
    setUploadingKind(kind);
    const fd = new FormData();
    fd.append('kind', kind);
    fd.append('file', file);
    try {
      await apiRequest('/students/me/upload', { method: 'POST', body: fd });
      setMsg(`${kind === 'photo' ? 'Profile photo' : 'Resume'} uploaded securely.`);
      await load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Upload failed');
    } finally {
      setUploadingKind(null);
    }
  }

  if (loading || !profile) return <LoadingPanel />;

  return (
    <div className="max-w-3xl space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="font-heading text-3xl font-bold">My Profile</h1>
        {user && <StatusBadge status={user.account_status} />}
      </div>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">{msg}</div>}

      <form onSubmit={save} className="card-sharp p-6 space-y-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <div><label className="text-xs font-semibold uppercase block mb-1">Full Name</label><input className="input-field" value={profile.full_name} onChange={(e) => setProfile({ ...profile, full_name: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">Phone</label><input className="input-field" value={profile.phone} onChange={(e) => setProfile({ ...profile, phone: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">College</label><input className="input-field" value={profile.college} onChange={(e) => setProfile({ ...profile, college: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">Degree</label><input className="input-field" value={profile.degree} onChange={(e) => setProfile({ ...profile, degree: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">Department</label><input className="input-field" value={profile.department} onChange={(e) => setProfile({ ...profile, department: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">Graduation Year</label><input type="number" className="input-field" value={profile.graduation_year} onChange={(e) => setProfile({ ...profile, graduation_year: Number(e.target.value) })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">LinkedIn URL</label><input className="input-field" value={profile.linkedin_url || ''} onChange={(e) => setProfile({ ...profile, linkedin_url: e.target.value })} /></div>
          <div><label className="text-xs font-semibold uppercase block mb-1">GitHub URL</label><input className="input-field" value={profile.github_url || ''} onChange={(e) => setProfile({ ...profile, github_url: e.target.value })} /></div>
        </div>
        <div><label className="text-xs font-semibold uppercase block mb-1">Bio</label><textarea rows={3} className="input-field" value={profile.bio || ''} onChange={(e) => setProfile({ ...profile, bio: e.target.value })} /></div>
        <ActionButton type="submit" loading={saving} loadingText="Saving..." className="btn-primary text-xs uppercase">
          Save Profile Changes
        </ActionButton>
      </form>

      <div className="card-sharp p-6 grid gap-6 sm:grid-cols-2">
        <div>
          <p className="text-xs font-bold uppercase tracking-wider mb-2">Resume (PDF/DOCX)</p>
          <input type="file" accept=".pdf,.docx" onChange={(e) => uploadFile('resume', e.target.files?.[0] || null)} className="text-xs" />
          {profile.resume_path && (
            <a href={apiDownloadUrl(`/files/download?key=${encodeURIComponent(profile.resume_path)}`)} className="mt-2 inline-flex items-center gap-1 text-xs underline text-maroon dark:text-gold">
              <Download className="h-3.5 w-3.5" /> Download Uploaded Resume
            </a>
          )}
        </div>
        <div>
          <p className="text-xs font-bold uppercase tracking-wider mb-2">Profile Photo (PNG/JPG)</p>
          <input type="file" accept=".png,.jpg,.jpeg" onChange={(e) => uploadFile('photo', e.target.files?.[0] || null)} className="text-xs" />
          {profile.profile_image && <p className="mt-2 text-xs text-emerald-700 dark:text-emerald-300">Photo uploaded privately</p>}
        </div>
      </div>
    </div>
  );
}

export function StudentExplorePage() {
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<InternshipTrack[]>('/internships?availability=open').then((d) => setTracks(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Explore Internships</h1>
      <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
        {tracks.map((t) => (
          <div key={t.id} className="card-sharp flex flex-col justify-between p-6">
            <div>
              <span className="text-xs font-bold uppercase text-maroon dark:text-gold">{t.domain}</span>
              <h2 className="mt-2 font-heading text-xl font-bold">{t.title}</h2>
              <p className="mt-2 text-sm text-charcoal/75 dark:text-white/75">{t.short_description}</p>
              <p className="mt-4 text-sm font-bold">{formatCurrencyINR(t.enrollment_price_paise, t.currency)} • {t.duration_label}</p>
            </div>
            <Link to={`/internships/${t.slug}`} className="btn-primary mt-5 w-full text-xs uppercase">View & Apply</Link>
          </div>
        ))}
      </div>
    </div>
  );
}

export function StudentApplicationsPage() {
  const [apps, setApps] = useState<TrackApplication[]>([]);
  const [tracksMap, setTracksMap] = useState<Record<string, InternshipTrack>>({});
  const [loading, setLoading] = useState(true);
  const [payingApp, setPayingApp] = useState<TrackApplication | null>(null);
  const [acceptPolicy, setAcceptPolicy] = useState(false);
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');
  const [checkoutBusy, setCheckoutBusy] = useState(false);

  async function load() {
    setLoading(true);
    try {
      const [a, ts] = await Promise.all([
        apiRequest<TrackApplication[]>('/students/me/applications'),
        apiRequest<InternshipTrack[]>('/internships'),
      ]);
      setApps(a || []);
      const map: Record<string, InternshipTrack> = {};
      (ts || []).forEach((t) => (map[t.id] = t));
      setTracksMap(map);
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    load();
  }, []);

  async function startCheckout(e: React.FormEvent) {
    e.preventDefault();
    if (!payingApp || checkoutBusy) return;
    setErr('');
    setCheckoutBusy(true);
    try {
      const res = await apiRequest<{ order: { id: string; razorpay_order_id: string; amount_paise: number; currency: string }; razorpay_key_id: string; test_mode: boolean }>('/payments/orders', {
        method: 'POST',
        body: JSON.stringify({ application_id: payingApp.id, accept_policies: acceptPolicy }),
      });

      // Open Razorpay Checkout whenever a real Razorpay gateway order was created (both test & live keys)
      const win = window as unknown as {
        Razorpay?: new (opts: Record<string, unknown>) => {
          open: () => void;
          on?: (event: string, cb: (errResp: { error?: { description?: string } }) => void) => void;
        };
      };
      if (!res.order.razorpay_order_id.startsWith('order_test_') && win.Razorpay) {
        const rzp = new win.Razorpay({
          key: res.razorpay_key_id || import.meta.env.VITE_RAZORPAY_KEY_ID,
          amount: res.order.amount_paise,
          currency: res.order.currency,
          order_id: res.order.razorpay_order_id,
          name: 'TyloSolution',
          description: payingApp.track_title || 'Internship Enrollment Fee',
          handler: async (resp: { razorpay_order_id?: string; razorpay_payment_id: string; razorpay_signature: string }) => {
            try {
              await apiRequest('/payments/verify', {
                method: 'POST',
                body: JSON.stringify({
                  razorpay_order_id: resp.razorpay_order_id || res.order.razorpay_order_id,
                  razorpay_payment_id: resp.razorpay_payment_id,
                  razorpay_signature: resp.razorpay_signature,
                }),
              });
              setMsg('Payment verified! Your application is now awaiting administrative review.');
              setPayingApp(null);
              load();
            } catch (verifyErr) {
              setErr(verifyErr instanceof Error ? verifyErr.message : 'Payment signature verification failed');
            }
          },
          modal: {
            ondismiss: () => {
              setMsg(`Checkout closed. Order ${res.order.razorpay_order_id} remains pending if payment was not completed.`);
              load();
            },
          },
        });
        rzp.on?.('payment.failed', (failResp) => {
          setErr(failResp?.error?.description || 'Payment failed at Razorpay gateway. Please retry or raise a payment complaint.');
        });
        rzp.open();
      } else {
        setMsg(`Razorpay order ${res.order.razorpay_order_id} created (${formatCurrencyINR(res.order.amount_paise)}). Complete payment via Razorpay webhook or signature verification.`);
        setPayingApp(null);
        load();
      }
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Checkout failed');
    } finally {
      setCheckoutBusy(false);
    }
  }

  if (loading) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">My Applications</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-4 text-sm text-emerald-800 dark:text-emerald-300">{msg}</div>}

      {payingApp && (
        <form onSubmit={startCheckout} className="card-sharp border-2 border-maroon p-6 space-y-4">
          <h2 className="font-heading text-xl font-bold">Payment Checkout Consent — {payingApp.track_title}</h2>
          <div className="text-sm space-y-1">
            <p><strong>Enrollment Fee:</strong> {formatCurrencyINR(tracksMap[payingApp.track_id]?.enrollment_price_paise || 0)}</p>
            <p><strong>Refund Policy:</strong> {tracksMap[payingApp.track_id]?.refund_policy_summary || 'Subject to TyloSolution Refund Policy'}</p>
            <p className="text-xs text-charcoal/70 dark:text-white/70">Note: Payment and administrative acceptance are separate business events.</p>
          </div>
          <label className="flex items-start gap-2 text-xs">
            <input type="checkbox" required checked={acceptPolicy} onChange={(e) => setAcceptPolicy(e.target.checked)} className="mt-0.5" />
            <span>I accept the Enrollment Terms, Privacy Policy, Cancellation Rules, and Refund Policy.</span>
          </label>
          <div className="flex gap-3">
            <ActionButton type="submit" loading={checkoutBusy} loadingText="Starting Checkout..." className="btn-primary text-xs uppercase">
              Proceed to Razorpay Checkout
            </ActionButton>
            <button type="button" onClick={() => setPayingApp(null)} className="btn-secondary text-xs uppercase">Cancel</button>
          </div>
        </form>
      )}

      {apps.length === 0 ? (
        <EmptyPanel title="No applications submitted yet" subtitle="Browse published tracks to submit your first application." />
      ) : (
        <div className="space-y-4">
          {apps.map((app) => (
            <div key={app.id} className="card-sharp p-5 flex flex-wrap items-center justify-between gap-4">
              <div>
                <div className="flex items-center gap-3">
                  <h2 className="font-heading text-lg font-bold">{app.track_title}</h2>
                  <StatusBadge status={app.status} />
                </div>
                <p className="mt-1 text-xs text-charcoal/60 dark:text-white/60">Submitted {formatDateTimeIST(app.submitted_at)}</p>
                {app.admin_notes && <p className="mt-1 text-xs text-maroon dark:text-gold">Admin Note: {app.admin_notes}</p>}
              </div>
              <div className="flex flex-wrap gap-2">
                {app.status === 'PAYMENT_PENDING' && !app.payment_exempt && (
                  <button type="button" onClick={() => setPayingApp(app)} className="btn-primary text-xs uppercase">
                    <CreditCard className="h-3.5 w-3.5" /> Pay Enrollment Fee
                  </button>
                )}
                {app.status === 'ACCEPTED' && (
                  <a href={apiDownloadUrl(`/applications/${app.id}/offer-letter`)} className="btn-secondary text-xs uppercase">
                    <Download className="h-3.5 w-3.5" /> Offer Letter PDF
                  </a>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
