import React, { useEffect, useState } from 'react';
import { apiRequest } from '../../services/api';
import {
  Assignment, CourseModule, InternshipTrack, TrackApplication,
} from '../../types';
import { formatCurrencyINR, formatDateIST, formatDateTimeIST } from '../../utils/format';
import { EmptyPanel, ErrorBanner, LoadingPanel, StatusBadge } from '../../components/UI';
import { ModuleContentEditor } from '../../components/ModuleContentEditor';

export function AdminOverviewPage() {
  const [stats, setStats] = useState<Record<string, number> | null>(null);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<Record<string, number>>('/admin/analytics').then(setStats).finally(() => setLoading(false));
  }, []);
  if (loading || !stats) return <LoadingPanel />;

  const kpis = [
    { label: 'Total / Active Students', value: `${stats.total_students} / ${stats.active_students}` },
    { label: 'Published / Total Tracks', value: `${stats.published_tracks} / ${stats.total_tracks}` },
    { label: 'Pending / Accepted Apps', value: `${stats.pending_applications} / ${stats.accepted_applications}` },
    { label: 'Total Revenue', value: formatCurrencyINR(stats.total_revenue_paise || 0) },
    { label: 'Pending Evaluations', value: stats.pending_evaluations },
    { label: 'Certificates Valid / Revoked', value: `${stats.certificates_issued} / ${stats.certificates_revoked}` },
    { label: 'Pending Payments', value: stats.pending_payments },
    { label: 'Processed Refunds', value: stats.refunds_count },
  ];

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Administrator Overview</h1>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {kpis.map((k) => (
          <div key={k.label} className="card-sharp border-t-2 border-t-maroon p-5">
            <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">{k.label}</p>
            <p className="mt-2 font-heading text-2xl font-bold text-maroon dark:text-gold">{k.value}</p>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminTracksPage() {
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [loading, setLoading] = useState(true);
  const [form, setForm] = useState({
    title: '', slug: '', domain: 'Software Engineering', short_description: '', description: '',
    price_inr: 2499, duration_weeks: 8, eligibility: 'Undergraduate / Graduate Students',
    prerequisites: 'Programming basics', payment_policy: 'PAYMENT_BEFORE_REVIEW', status: 'PUBLISHED', is_featured: true,
  });
  const [submitting, setSubmitting] = useState(false);
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');

  async function load() {
    setLoading(true);
    try {
      const d = await apiRequest<InternshipTrack[]>('/admin/internships');
      setTracks(d || []);
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => { load(); }, []);

  function toSlug(val: string): string {
    return val.toLowerCase().trim().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  }

  async function createTrack(e: React.FormEvent) {
    e.preventDefault();
    setErr(''); setMsg('');
    const { price_inr, ...trackFields } = form;
    const cleanSlug = toSlug(trackFields.slug || trackFields.title);
    if (!cleanSlug) {
      setErr('Please enter a valid track title and URL slug (e.g. cloud-devops-engineering).');
      return;
    }
    setSubmitting(true);
    try {
      await apiRequest('/admin/internships', {
        method: 'POST',
        body: JSON.stringify({
          ...trackFields,
          slug: cleanSlug,
          enrollment_price_paise: Math.max(0, Math.round(Number(price_inr || 0) * 100)),
          duration_label: `${Math.max(1, Number(form.duration_weeks || 8))} Weeks`,
          duration_weeks: Math.max(1, Number(form.duration_weeks || 8)),
          learning_outcomes: [],
        }),
      });
      setMsg('Internship track created.');
      setForm({ ...form, title: '', slug: '', short_description: '', description: '' });
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Creation failed');
    } finally {
      setSubmitting(false);
    }
  }

  async function setStatus(id: string, status: string) {
    await apiRequest(`/admin/internships/${id}`, { method: 'PATCH', body: JSON.stringify({ status }) });
    load();
  }

  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Internship Track Management</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}

      <form onSubmit={createTrack} className="card-sharp p-6 space-y-4">
        <h2 className="font-heading text-xl font-bold">Create New Internship Track</h2>
        <div className="grid gap-3 sm:grid-cols-3">
          <input required placeholder="Track Title" className="input-field" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <input required placeholder="slug-name" className="input-field" value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} />
          <input required placeholder="Domain" className="input-field" value={form.domain} onChange={(e) => setForm({ ...form, domain: e.target.value })} />
          <input required type="number" min={0} placeholder="Fee (INR)" className="input-field" value={form.price_inr} onChange={(e) => setForm({ ...form, price_inr: Number(e.target.value) })} />
          <input required type="number" min={1} placeholder="Weeks" className="input-field" value={form.duration_weeks} onChange={(e) => setForm({ ...form, duration_weeks: Number(e.target.value) })} />
          <select className="input-field" value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value })}>
            <option value="DRAFT">DRAFT</option>
            <option value="PUBLISHED">PUBLISHED</option>
          </select>
        </div>
        <input required placeholder="Short summary" className="input-field" value={form.short_description} onChange={(e) => setForm({ ...form, short_description: e.target.value })} />
        <textarea required rows={2} placeholder="Detailed description" className="input-field" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        <button type="submit" disabled={submitting} className="btn-primary text-xs uppercase">
          {submitting ? 'Creating Track...' : 'Create Track'}
        </button>
      </form>

      <div className="space-y-3">
        {tracks.map((tr) => (
          <div key={tr.id} className="card-sharp p-5 flex flex-wrap items-center justify-between gap-4">
            <div>
              <div className="flex items-center gap-3">
                <h3 className="font-heading text-lg font-bold">{tr.title}</h3>
                <StatusBadge status={tr.status} />
              </div>
              <p className="text-xs text-charcoal/70 dark:text-white/70">{tr.domain} • {formatCurrencyINR(tr.enrollment_price_paise)} • {tr.duration_label}</p>
            </div>
            <div className="flex gap-2">
              {tr.status !== 'PUBLISHED' && <button type="button" onClick={() => setStatus(tr.id, 'PUBLISHED')} className="btn-primary px-3 py-1.5 text-xs">Publish</button>}
              {tr.status === 'PUBLISHED' && <button type="button" onClick={() => setStatus(tr.id, 'DRAFT')} className="btn-secondary px-3 py-1.5 text-xs">Unpublish</button>}
              <button type="button" onClick={() => setStatus(tr.id, 'ARCHIVED')} className="btn-secondary px-3 py-1.5 text-xs">Archive</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminModulesPage() {
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [trackId, setTrackId] = useState('');
  const [modules, setModules] = useState<CourseModule[]>([]);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [title, setTitle] = useState('');
  const [desc, setDesc] = useState('');
  const [contentHtml, setContentHtml] = useState('');
  const [prereq, setPrereq] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  useEffect(() => {
    apiRequest<InternshipTrack[]>('/admin/internships').then((d) => {
      setTracks(d || []);
      if (d && d.length > 0) setTrackId(d[0].id);
    });
  }, []);

  async function loadMods(tid: string) {
    if (!tid) return;
    try {
      const d = await apiRequest<CourseModule[]>(`/admin/tracks/${tid}/modules`);
      setModules(d || []);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Failed to load modules');
    }
  }
  useEffect(() => { loadMods(trackId); }, [trackId]);

  function startEdit(m: CourseModule) {
    setErr('');
    setMsg('');
    setEditingId(m.id);
    setTitle(m.title);
    setDesc(m.description);
    setContentHtml(m.content_html || '');
    setPrereq(m.prerequisite_module_id || '');
  }

  function resetForm() {
    setEditingId(null);
    setTitle('');
    setDesc('');
    setContentHtml('');
    setPrereq('');
  }

  async function saveModule(e: React.FormEvent) {
    e.preventDefault();
    setErr('');
    setMsg('');
    if (!editingId && !trackId) {
      setErr('Please select an internship track first.');
      return;
    }
    setSubmitting(true);
    try {
      if (editingId) {
        await apiRequest(`/admin/modules/${editingId}`, {
          method: 'PATCH',
          body: JSON.stringify({
            title,
            description: desc,
            content_html: contentHtml,
            prerequisite_module_id: prereq || '',
            change_summary: 'Updated module HTML learning content',
          }),
        });
        setMsg('Module learning content updated.');
      } else {
        await apiRequest(`/admin/tracks/${trackId}/modules`, {
          method: 'POST',
          body: JSON.stringify({
            title,
            description: desc,
            content_html: contentHtml,
            display_order: modules.length + 1,
            is_required: true,
            estimated_minutes: 90,
            prerequisite_module_id: prereq || null,
          }),
        });
        setMsg('Module created with HTML learning content.');
      }
      resetForm();
      await loadMods(trackId);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Could not save module');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Module Management</h1>
        <select className="input-field max-w-xs" value={trackId} onChange={(e) => { setTrackId(e.target.value); resetForm(); }}>
          {tracks.map((t) => <option key={t.id} value={t.id}>{t.title}</option>)}
        </select>
      </div>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      <form onSubmit={saveModule} className="card-sharp p-6 space-y-3">
        <div className="flex items-center justify-between">
          <h2 className="font-heading text-lg font-bold">{editingId ? 'Edit Module & Learning Content' : 'Add Course Module'}</h2>
          {editingId && <button type="button" onClick={resetForm} className="btn-secondary px-3 py-1 text-xs">Cancel Edit</button>}
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          <input required placeholder="Module title" className="input-field" value={title} onChange={(e) => setTitle(e.target.value)} />
          <select className="input-field" value={prereq} onChange={(e) => setPrereq(e.target.value)}>
            <option value="">No Prerequisite</option>
            {modules.filter((m) => m.id !== editingId).map((m) => <option key={m.id} value={m.id}>Requires: {m.title}</option>)}
          </select>
        </div>
        <textarea required rows={2} placeholder="Short module summary" className="input-field" value={desc} onChange={(e) => setDesc(e.target.value)} />
        <ModuleContentEditor value={contentHtml} onChange={setContentHtml} />
        <button type="submit" disabled={submitting} className="btn-primary text-xs uppercase">
          {submitting ? 'Saving Module...' : editingId ? 'Update Module Content' : 'Create Module'}
        </button>
      </form>
      <div className="space-y-2">
        {modules.map((m) => (
          <div key={m.id} className="card-sharp p-4 flex flex-wrap justify-between items-center gap-3">
            <div>
              <p className="font-bold">{m.display_order}. {m.title} <span className="text-xs font-normal text-charcoal/60">(v{m.version})</span></p>
              <p className="text-xs text-charcoal/70 dark:text-white/70">{m.description}</p>
            </div>
            <div className="flex items-center gap-2">
              <StatusBadge status={m.is_archived ? 'ARCHIVED' : 'ACTIVE'} />
              <button type="button" onClick={() => startEdit(m)} className="btn-secondary px-3 py-1 text-xs">Edit Content</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminAssignmentsPage() {
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [trackId, setTrackId] = useState('');
  const [assignments, setAssignments] = useState<Assignment[]>([]);
  const [form, setForm] = useState({ title: '', description: '', instructions: '', max_marks: 100, passing_marks: 40 });
  const [msg, setMsg] = useState('');

  useEffect(() => {
    apiRequest<InternshipTrack[]>('/admin/internships').then((d) => {
      setTracks(d || []);
      if (d && d.length > 0) setTrackId(d[0].id);
    });
  }, []);

  async function loadAssigns(tid: string) {
    if (!tid) return;
    const d = await apiRequest<Assignment[]>(`/admin/tracks/${tid}/assignments`);
    setAssignments(d || []);
  }
  useEffect(() => { loadAssigns(trackId); }, [trackId]);

  async function createAssign(e: React.FormEvent) {
    e.preventDefault();
    await apiRequest(`/admin/tracks/${trackId}/assignments`, {
      method: 'POST',
      body: JSON.stringify({
        ...form,
        assignment_number: assignments.length + 1,
        max_marks: Number(form.max_marks),
        passing_marks: Number(form.passing_marks),
        allow_resubmission: true,
        is_mandatory: true,
      }),
    });
    setForm({ title: '', description: '', instructions: '', max_marks: 100, passing_marks: 40 });
    setMsg('Assignment created.');
    loadAssigns(trackId);
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Assignment Management</h1>
        <select className="input-field max-w-xs" value={trackId} onChange={(e) => setTrackId(e.target.value)}>
          {tracks.map((t) => <option key={t.id} value={t.id}>{t.title}</option>)}
        </select>
      </div>
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      <form onSubmit={createAssign} className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-lg font-bold">Create Assignment</h2>
        <div className="grid gap-3 sm:grid-cols-3">
          <input required placeholder="Assignment title" className="input-field" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <input required type="number" min={1} placeholder="Max Marks" className="input-field" value={form.max_marks} onChange={(e) => setForm({ ...form, max_marks: Number(e.target.value) })} />
          <input required type="number" min={0} placeholder="Passing Marks" className="input-field" value={form.passing_marks} onChange={(e) => setForm({ ...form, passing_marks: Number(e.target.value) })} />
        </div>
        <input required placeholder="Description" className="input-field" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        <textarea required rows={2} placeholder="Submission instructions" className="input-field" value={form.instructions} onChange={(e) => setForm({ ...form, instructions: e.target.value })} />
        <button type="submit" className="btn-primary text-xs uppercase">Create Assignment</button>
      </form>
      <div className="space-y-2">
        {assignments.map((a) => (
          <div key={a.id} className="card-sharp p-4 flex justify-between items-center">
            <div><p className="font-bold">#{a.assignment_number} {a.title}</p><p className="text-xs text-charcoal/70 dark:text-white/70">Max: {a.max_marks} • Pass: {a.passing_marks}</p></div>
            <StatusBadge status={a.is_active ? 'ACTIVE' : 'INACTIVE'} />
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminApplicationsPage() {
  const [apps, setApps] = useState<TrackApplication[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');

  async function load() {
    setLoading(true);
    try {
      const d = await apiRequest<TrackApplication[]>('/admin/applications');
      setApps(d || []);
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => { load(); }, []);

  async function accept(id: string, exempt = false) {
    setErr(''); setMsg('');
    try {
      await apiRequest(`/admin/applications/${id}/accept`, {
        method: 'POST',
        body: JSON.stringify({
          admin_notes: exempt ? 'Accepted with admin fee exemption' : 'Approved by Admissions',
          payment_exempt: exempt,
          exemption_reason: exempt ? 'Scholarship / Admin exemption' : '',
        }),
      });
      setMsg('Application accepted and PDF Offer Letter generated.');
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Accept failed');
    }
  }

  async function reject(id: string) {
    const reason = window.prompt('Enter mandatory rejection reason:');
    if (!reason) return;
    setErr(''); setMsg('');
    try {
      await apiRequest(`/admin/applications/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) });
      setMsg('Application rejected.');
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Reject failed');
    }
  }

  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Application Approvals</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      {apps.length === 0 ? <EmptyPanel title="No applications submitted yet" /> : (
        <div className="space-y-3">
          {apps.map((app) => (
            <div key={app.id} className="card-sharp p-5 flex flex-wrap justify-between items-center gap-4">
              <div>
                <div className="flex items-center gap-3">
                  <p className="font-heading text-lg font-bold">{app.student_name || app.student_email}</p>
                  <StatusBadge status={app.status} />
                </div>
                <p className="text-xs text-charcoal/70 dark:text-white/70">{app.track_title} • {app.student_email} • {formatDateTimeIST(app.submitted_at)}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                {app.status !== 'ACCEPTED' && (
                  <>
                    <button type="button" onClick={() => accept(app.id, false)} className="btn-primary px-3 py-1.5 text-xs">Accept & Issue Offer</button>
                    <button type="button" onClick={() => accept(app.id, true)} className="btn-secondary px-3 py-1.5 text-xs">Accept (Fee Exempt)</button>
                  </>
                )}
                {app.status !== 'REJECTED' && app.status !== 'ACCEPTED' && (
                  <button type="button" onClick={() => reject(app.id)} className="btn-secondary px-3 py-1.5 text-xs text-red-700">Reject</button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function AdminEvaluatorsPage() {
  const [evaluators, setEvaluators] = useState<Array<{ user: { id: string; email: string; account_status: string }; profile: { full_name: string; designation: string }; assigned_tracks: string[] }>>([]);
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [form, setForm] = useState({ email: '', full_name: '', phone: '', designation: 'Senior Track Evaluator', bio: '' });
  const [assign, setAssign] = useState({ evaluator_id: '', track_id: '', can_edit_content: false });
  const [inviteToken, setInviteToken] = useState('');
  const [inviteURL, setInviteURL] = useState('');
  const [emailWarning, setEmailWarning] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  async function load() {
    const [evs, trs] = await Promise.all([
      apiRequest<typeof evaluators>('/admin/evaluators'),
      apiRequest<InternshipTrack[]>('/admin/internships'),
    ]);
    setEvaluators(evs || []);
    setTracks(trs || []);
    if (evs && evs.length > 0 && !assign.evaluator_id) setAssign((a) => ({ ...a, evaluator_id: evs[0].user.id }));
    if (trs && trs.length > 0 && !assign.track_id) setAssign((a) => ({ ...a, track_id: trs[0].id }));
  }
  useEffect(() => { load(); }, []);

  async function createEval(e: React.FormEvent) {
    e.preventDefault();
    setErr(''); setMsg(''); setEmailWarning(''); setInviteToken(''); setInviteURL('');
    try {
      const res = await apiRequest<{ invitation_token?: string; invite_url?: string; email_sent?: boolean; email_error?: string }>('/admin/evaluators', { method: 'POST', body: JSON.stringify(form) });
      if (res?.email_sent === false) {
        setEmailWarning(`Account provisioned, but email delivery failed: ${res.email_error || 'Resend rejected the recipient (verify domain in Resend or share the activation link below).'}`);
      } else {
        setMsg('Evaluator provisioned and activation email sent.');
      }
      if (res?.invitation_token) setInviteToken(res.invitation_token);
      if (res?.invite_url) setInviteURL(res.invite_url);
      setForm({ email: '', full_name: '', phone: '', designation: 'Senior Track Evaluator', bio: '' });
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Failed');
    }
  }

  async function resendInvite(id: string) {
    setErr(''); setMsg(''); setEmailWarning(''); setInviteToken(''); setInviteURL('');
    try {
      const res = await apiRequest<{ invitation_token?: string; invite_url?: string; email_sent?: boolean; email_error?: string }>(`/admin/evaluators/${id}/resend-invite`, { method: 'POST' });
      if (res?.email_sent === false) {
        setEmailWarning(`Fresh activation token created, but email delivery failed: ${res.email_error || 'Resend delivery rejected.'}`);
      } else {
        setMsg('Fresh invitation email dispatched to evaluator.');
      }
      if (res?.invitation_token) setInviteToken(res.invitation_token);
      if (res?.invite_url) setInviteURL(res.invite_url);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Resend failed');
    }
  }

  async function assignTrack(e: React.FormEvent) {
    e.preventDefault();
    setErr(''); setMsg('');
    try {
      await apiRequest(`/admin/evaluators/${assign.evaluator_id}/tracks`, {
        method: 'POST',
        body: JSON.stringify({ track_id: assign.track_id, can_edit_content: assign.can_edit_content }),
      });
      setMsg('Evaluator assigned to track.');
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Assignment failed');
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Evaluator Management</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      {emailWarning && (
        <div className="border border-amber-700/40 bg-amber-600/10 p-3 text-sm text-amber-900 dark:text-amber-200">
          {emailWarning}
        </div>
      )}
      {(inviteToken || inviteURL) && (
        <div className="border border-gold bg-neutral-bg p-3 text-xs space-y-1 dark:bg-charcoal">
          {inviteURL && (
            <p className="break-all">
              <strong>Activation Link:</strong> <code>{inviteURL}</code>
            </p>
          )}
          {inviteToken && (
            <p className="break-all">
              <strong>Invitation Token:</strong> <code>{inviteToken}</code> (Activate at <code>/officer/activate?token=...</code>)
            </p>
          )}
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-2">
        <form onSubmit={createEval} className="card-sharp p-6 space-y-3">
          <h2 className="font-heading text-xl font-bold">Provision Evaluator Account</h2>
          <input required placeholder="Full Name" className="input-field" value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} />
          <input required type="email" placeholder="Official Email" className="input-field" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          <input placeholder="Designation" className="input-field" value={form.designation} onChange={(e) => setForm({ ...form, designation: e.target.value })} />
          <button type="submit" className="btn-primary text-xs uppercase">Create & Send Invite</button>
        </form>

        <form onSubmit={assignTrack} className="card-sharp p-6 space-y-3">
          <h2 className="font-heading text-xl font-bold">Assign Evaluator to Track</h2>
          <select className="input-field" value={assign.evaluator_id} onChange={(e) => setAssign({ ...assign, evaluator_id: e.target.value })}>
            {evaluators.map((ev) => <option key={ev.user.id} value={ev.user.id}>{ev.profile.full_name} ({ev.user.email})</option>)}
          </select>
          <select className="input-field" value={assign.track_id} onChange={(e) => setAssign({ ...assign, track_id: e.target.value })}>
            {tracks.map((tr) => <option key={tr.id} value={tr.id}>{tr.title}</option>)}
          </select>
          <label className="flex items-center gap-2 text-xs">
            <input type="checkbox" checked={assign.can_edit_content} onChange={(e) => setAssign({ ...assign, can_edit_content: e.target.checked })} />
            <span>Grant course content editing permission</span>
          </label>
          <button type="submit" className="btn-primary text-xs uppercase">Assign Track</button>
        </form>
      </div>

      <div className="space-y-3">
        {evaluators.map((ev) => (
          <div key={ev.user.id} className="card-sharp p-4 flex flex-wrap justify-between items-center gap-3">
            <div>
              <p className="font-bold">{ev.profile.full_name} — <span className="text-xs font-normal">{ev.user.email}</span></p>
              <p className="text-xs text-charcoal/70 dark:text-white/70">{ev.profile.designation} • Assigned Tracks: {ev.assigned_tracks?.length || 0}</p>
            </div>
            <div className="flex items-center gap-2">
              {ev.user.account_status === 'PENDING_VERIFICATION' && (
                <button type="button" onClick={() => resendInvite(ev.user.id)} className="btn-secondary px-3 py-1 text-xs">
                  Resend Invite
                </button>
              )}
              <StatusBadge status={ev.user.account_status} />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
