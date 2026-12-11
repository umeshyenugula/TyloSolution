import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { Award, CheckCircle2, Download, ExternalLink, Lock, Upload } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import {
  Assignment, AssignmentEvaluation, AssignmentSubmission, Certificate,
  CourseModule, ModuleProgress, PaymentDetail, ScoreSummary, TrackApplication,
} from '../../types';
import { formatCurrencyINR, formatDateIST, formatDateTimeIST } from '../../utils/format';
import { EmptyPanel, ErrorBanner, LoadingPanel, StatusBadge } from '../../components/UI';
import { ModuleContentRenderer } from '../../components/ModuleContentEditor';

export function StudentInternshipsPage() {
  const [items, setItems] = useState<Array<{ application: TrackApplication; track: { id: string; title: string; duration_label: string; start_date: string; end_date: string }; score?: ScoreSummary; offer_letter?: { offer_reference: string } }>>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<typeof items>('/students/me/internships').then((d) => setItems(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">My Active Internships</h1>
      {items.length === 0 ? (
        <EmptyPanel title="No accepted internships yet" subtitle="Once an administrator accepts your application, your internship workspace unlocks here." />
      ) : (
        <div className="grid gap-6 md:grid-cols-2">
          {items.map((it) => (
            <div key={it.application.id} className="card-sharp border-t-4 border-t-maroon p-6 space-y-4">
              <div className="flex justify-between items-start">
                <h2 className="font-heading text-xl font-bold">{it.track.title}</h2>
                <StatusBadge status={it.application.status} />
              </div>
              <p className="text-xs text-charcoal/70 dark:text-white/70">
                {it.track.duration_label} • {formatDateIST(it.track.start_date)} to {formatDateIST(it.track.end_date)}
              </p>
              {it.score && (
                <div className="border border-charcoal/10 p-3 text-xs space-y-1 dark:border-charcoal-border">
                  <p>Modules: <strong>{it.score.completed_modules}/{it.score.total_modules}</strong></p>
                  <p>Assignments Evaluated: <strong>{it.score.evaluated_assignments}/{it.score.total_assignments}</strong></p>
                  <p>Current Score: <strong>{it.score.final_percentage}% ({it.score.achievement_level})</strong></p>
                </div>
              )}
              <div className="flex flex-wrap gap-2">
                <Link to="/student/dashboard/modules" className="btn-primary text-xs uppercase">Open Modules</Link>
                {it.offer_letter && (
                  <a href={apiDownloadUrl(`/applications/${it.application.id}/offer-letter`)} className="btn-secondary text-xs uppercase">
                    <Download className="h-3.5 w-3.5" /> Offer Letter ({it.offer_letter.offer_reference})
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

export function StudentModulesPage() {
  const [tracks, setTracks] = useState<Array<{ id: string; title: string }>>([]);
  const [selectedTrack, setSelectedTrack] = useState('');
  const [modules, setModules] = useState<Array<{ module: CourseModule; progress?: ModuleProgress; locked: boolean }>>([]);
  const [activeModule, setActiveModule] = useState<CourseModule | null>(null);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState('');

  useEffect(() => {
    apiRequest<Array<{ track: { id: string; title: string } }>>('/students/me/internships')
      .then((list) => {
        const ts = (list || []).map((x) => x.track);
        setTracks(ts);
        if (ts.length > 0) setSelectedTrack(ts[0].id);
      })
      .finally(() => setLoading(false));
  }, []);

  async function loadModules(trackID: string) {
    if (!trackID) return;
    setErr('');
    const data = await apiRequest<typeof modules>(`/internships/${trackID}/modules`);
    setModules(data || []);
  }

  useEffect(() => {
    if (selectedTrack) loadModules(selectedTrack);
  }, [selectedTrack]);

  async function openModule(modID: string) {
    setErr('');
    try {
      const res = await apiRequest<{ module: CourseModule }>(`/modules/${modID}/access`, { method: 'POST' });
      setActiveModule(res.module);
      await loadModules(selectedTrack);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to open module');
    }
  }

  async function markComplete(modID: string) {
    setErr('');
    try {
      await apiRequest(`/modules/${modID}/complete`, { method: 'POST' });
      await loadModules(selectedTrack);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to complete module');
    }
  }

  if (loading) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Learning Modules</h1>
        {tracks.length > 0 && (
          <select className="input-field max-w-xs" value={selectedTrack} onChange={(e) => setSelectedTrack(e.target.value)}>
            {tracks.map((t) => <option key={t.id} value={t.id}>{t.title}</option>)}
          </select>
        )}
      </div>
      {err && <ErrorBanner message={err} />}
      {tracks.length === 0 ? (
        <EmptyPanel title="No enrolled tracks" subtitle="Modules unlock once your internship application is accepted." />
      ) : (
        <div className="grid gap-6 lg:grid-cols-12">
          <div className="lg:col-span-6 space-y-3">
            {modules.map(({ module, progress, locked }) => (
              <div key={module.id} className="card-sharp p-5 space-y-3">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <p className="font-heading text-lg font-bold">{module.title}</p>
                    <p className="text-xs text-charcoal/70 dark:text-white/70">{module.estimated_minutes} mins • {module.is_required ? 'Mandatory' : 'Optional'}</p>
                  </div>
                  {locked ? <StatusBadge status="LOCKED" /> : <StatusBadge status={progress?.status || 'NOT_STARTED'} />}
                </div>
                <p className="text-sm text-charcoal/80 dark:text-white/80">{module.description}</p>
                <div className="flex flex-wrap gap-2">
                  <button type="button" disabled={locked} onClick={() => openModule(module.id)} className="btn-secondary text-xs uppercase">
                    {locked ? <><Lock className="h-3.5 w-3.5" /> Prerequisite Required</> : 'Open Module'}
                  </button>
                  {!locked && progress?.status !== 'COMPLETED' && (
                    <button type="button" onClick={() => markComplete(module.id)} className="btn-primary text-xs uppercase">
                      <CheckCircle2 className="h-3.5 w-3.5" /> Mark Completed
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>

          <div className="lg:col-span-6">
            {activeModule ? (
              <div className="card-sharp border-t-4 border-t-maroon p-6 space-y-4">
                <h2 className="font-heading text-2xl font-bold">{activeModule.title}</h2>
                <p className="text-xs text-charcoal/70 dark:text-white/70">{activeModule.description}</p>
                <div className="border-t border-charcoal/10 pt-4 dark:border-charcoal-border">
                  <ModuleContentRenderer html={activeModule.content_html} fallbackText={activeModule.description} />
                </div>
                {(activeModule.learning_objectives || []).length > 0 && (
                  <div>
                    <h3 className="text-xs font-bold uppercase tracking-wider text-maroon dark:text-gold">Learning Objectives</h3>
                    <ul className="mt-2 list-disc pl-5 text-sm space-y-1">
                      {(activeModule.learning_objectives || []).map((o) => <li key={o}>{o}</li>)}
                    </ul>
                  </div>
                )}
                {(activeModule.resources || []).length > 0 && (
                  <div>
                    <h3 className="text-xs font-bold uppercase tracking-wider text-maroon dark:text-gold">Resources</h3>
                    <div className="mt-2 space-y-2">
                      {(activeModule.resources || []).map((res) => (
                        <div key={res.id} className="border border-charcoal/15 p-3 text-xs flex justify-between items-center dark:border-charcoal-border">
                          <span>{res.title} ({res.resource_type})</span>
                          {res.external_url ? (
                            <a href={res.external_url} target="_blank" rel="noreferrer" className="underline text-maroon dark:text-gold">Open</a>
                          ) : res.storage_key ? (
                            <a href={apiDownloadUrl(`/files/download?key=${encodeURIComponent(res.storage_key)}`)} className="underline text-maroon dark:text-gold">Download</a>
                          ) : null}
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            ) : (
              <EmptyPanel title="Select a module" subtitle="Click Open Module to inspect learning objectives and materials. Access is recorded server-side." />
            )}
          </div>
        </div>
      )}
    </div>
  );
}

export function StudentAssignmentsPage() {
  const [items, setItems] = useState<Array<{ assignment: Assignment; track_title: string; submissions: AssignmentSubmission[]; evaluation?: AssignmentEvaluation }>>([]);
  const [loading, setLoading] = useState(true);
  const [descMap, setDescMap] = useState<Record<string, string>>({});
  const [urlMap, setUrlMap] = useState<Record<string, string>>({});
  const [fileMap, setFileMap] = useState<Record<string, File | null>>({});
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');

  async function load() {
    setLoading(true);
    try {
      const d = await apiRequest<typeof items>('/students/me/assignments');
      setItems(d || []);
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    load();
  }, []);

  async function submitWork(assignmentID: string) {
    setErr('');
    setMsg('');
    const fd = new FormData();
    fd.append('description', descMap[assignmentID] || '');
    fd.append('submission_url', urlMap[assignmentID] || '');
    if (fileMap[assignmentID]) {
      fd.append('file', fileMap[assignmentID]!);
    }
    try {
      await apiRequest(`/assignments/${assignmentID}/submissions`, { method: 'POST', body: fd });
      setMsg('Assignment submission uploaded and preserved in version history.');
      await load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Submission failed');
    }
  }

  if (loading) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Assignments & Evaluations</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">{msg}</div>}
      {items.length === 0 ? (
        <EmptyPanel title="No assignments available" subtitle="Assignments appear once you are accepted into an internship track." />
      ) : (
        <div className="space-y-6">
          {items.map(({ assignment, track_title, submissions, evaluation }) => {
            const subs = submissions || [];
            return (
            <div key={assignment.id} className="card-sharp p-6 space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                  <p className="text-xs font-bold uppercase tracking-wider text-maroon dark:text-gold">{track_title} • Assignment #{assignment.assignment_number}</p>
                  <h2 className="mt-1 font-heading text-2xl font-bold">{assignment.title}</h2>
                  <p className="mt-1 text-sm text-charcoal/75 dark:text-white/75">{assignment.instructions}</p>
                </div>
                <div className="text-right text-xs">
                  <p className="font-bold">Max Marks: {assignment.max_marks}</p>
                  <p>Due: {formatDateIST(assignment.deadline)}</p>
                </div>
              </div>

              {evaluation && (
                <div className="border-l-4 border-l-maroon bg-neutral-bg p-4 dark:bg-charcoal">
                  <div className="flex items-center justify-between">
                    <p className="text-sm font-bold">Official Marks: {evaluation.marks_awarded} / {evaluation.max_marks_snapshot}</p>
                    <StatusBadge status={evaluation.status} />
                  </div>
                  <p className="mt-2 text-sm">{evaluation.feedback}</p>
                  {evaluation.is_override && <p className="mt-1 text-xs text-maroon dark:text-gold">Admin Override Reason: {evaluation.override_reason}</p>}
                </div>
              )}

              {subs.length > 0 && (
                <div className="text-xs space-y-1">
                  <p className="font-bold uppercase tracking-wider">Submission History ({subs.length})</p>
                  {subs.map((s) => (
                    <div key={s.id} className="flex items-center justify-between border border-charcoal/10 px-3 py-2 dark:border-charcoal-border">
                      <span>v{s.version} — {formatDateTimeIST(s.submitted_at)}</span>
                      <StatusBadge status={s.status} />
                    </div>
                  ))}
                </div>
              )}

              {(subs.length === 0 || assignment.allow_resubmission) && (
                <div className="border-t border-charcoal/10 pt-4 space-y-3 dark:border-charcoal-border">
                  <textarea
                    rows={2}
                    placeholder="Submission notes / summary..."
                    className="input-field"
                    value={descMap[assignment.id] || ''}
                    onChange={(e) => setDescMap({ ...descMap, [assignment.id]: e.target.value })}
                  />
                  <div className="grid gap-3 sm:grid-cols-2">
                    <input
                      placeholder="Repository / Live Demo URL (optional)"
                      className="input-field"
                      value={urlMap[assignment.id] || ''}
                      onChange={(e) => setUrlMap({ ...urlMap, [assignment.id]: e.target.value })}
                    />
                    <input
                      type="file"
                      accept=".pdf,.docx,.zip"
                      onChange={(e) => setFileMap({ ...fileMap, [assignment.id]: e.target.files?.[0] || null })}
                      className="text-xs self-center"
                    />
                  </div>
                  <button type="button" onClick={() => submitWork(assignment.id)} className="btn-primary text-xs uppercase">
                    <Upload className="h-3.5 w-3.5" /> {subs.length > 0 ? 'Submit New Version' : 'Submit Assignment'}
                  </button>
                </div>
              )}
            </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

export function StudentPerformancePage() {
  const [summaries, setSummaries] = useState<ScoreSummary[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<ScoreSummary[]>('/students/me/progress').then((d) => setSummaries(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Performance & Achievement</h1>
      {summaries.length === 0 ? (
        <EmptyPanel title="No performance records yet" subtitle="Performance metrics populate once you enroll and complete modules/assignments." />
      ) : (
        summaries.map((s) => (
          <div key={s.track_id} className="card-sharp p-6 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <p className="text-xs uppercase font-bold text-charcoal/60 dark:text-white/60">Final Score</p>
                <p className="font-heading text-4xl font-bold text-maroon dark:text-gold">{s.final_percentage}%</p>
                <p className="text-xs text-charcoal/70 dark:text-white/70">{s.earned_marks} / {s.max_marks} marks</p>
              </div>
              <StatusBadge status={s.achievement_level} />
            </div>
            <div className="grid gap-3 sm:grid-cols-3 text-sm">
              <div className="border border-charcoal/10 p-3 dark:border-charcoal-border">Modules: {s.completed_modules}/{s.total_modules}</div>
              <div className="border border-charcoal/10 p-3 dark:border-charcoal-border">Assignments Submitted: {s.submitted_assignments}/{s.total_assignments}</div>
              <div className="border border-charcoal/10 p-3 dark:border-charcoal-border">Evaluated: {s.evaluated_assignments}/{s.total_assignments}</div>
            </div>
            {!s.certificate_eligible && (s.ineligibility_reasons || []).length > 0 && (
              <div className="border border-amber-600/30 bg-amber-500/10 p-4 text-xs space-y-1">
                <p className="font-bold uppercase">Certificate Eligibility Checklist (Pending):</p>
                <ul className="list-disc pl-4">
                  {(s.ineligibility_reasons || []).map((r) => <li key={r}>{r}</li>)}
                </ul>
              </div>
            )}
          </div>
        ))
      )}
    </div>
  );
}

export function StudentCertificatesPage() {
  const [certs, setCerts] = useState<Certificate[]>([]);
  const [loading, setLoading] = useState(true);
  const [copied, setCopied] = useState('');
  useEffect(() => {
    apiRequest<Certificate[]>('/students/me/certificates').then((d) => setCerts(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">My Certificates</h1>
      {certs.length === 0 ? (
        <EmptyPanel title="No certificates issued yet" subtitle="Complete all mandatory modules and evaluated assignments to qualify." />
      ) : (
        <div className="grid gap-6 md:grid-cols-2">
          {certs.map((c) => (
            <div key={c.id} className="card-sharp border-t-4 border-t-maroon p-6 space-y-4">
              <div className="flex justify-between items-start">
                <div>
                  <p className="font-mono text-xs font-bold text-maroon dark:text-gold">{c.cid}</p>
                  <p className="mt-1 font-certificate text-4xl text-charcoal dark:text-white">{c.student_name_snapshot}</p>
                  <p className="font-certificate text-2xl text-maroon dark:text-gold-muted">{c.track_title_snapshot}</p>
                </div>
                <StatusBadge status={c.status} />
              </div>
              <p className="text-xs">Tier: <strong>{c.achievement_level}</strong> ({c.final_percentage}%) • Issued {formatDateIST(c.issued_at)}</p>
              <div className="flex flex-wrap gap-2">
                <a href={apiDownloadUrl(`/certificates/${c.id}/download`)} className="btn-primary text-xs uppercase">
                  <Download className="h-3.5 w-3.5" /> Download PDF
                </a>
                <button
                  type="button"
                  onClick={() => {
                    navigator.clipboard.writeText(c.cid);
                    setCopied(c.cid);
                  }}
                  className="btn-secondary text-xs uppercase"
                >
                  {copied === c.cid ? 'Copied!' : 'Copy CID'}
                </button>
                <Link to={`/verify/${c.cid}`} className="btn-secondary text-xs uppercase">
                  <ExternalLink className="h-3.5 w-3.5" /> Verify Portal
                </Link>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function StudentPaymentsPage() {
  const [payments, setPayments] = useState<PaymentDetail[]>([]);
  const [loading, setLoading] = useState(true);
  const [refundTx, setRefundTx] = useState<string | null>(null);
  const [reason, setReason] = useState('');
  const [msg, setMsg] = useState('');

  useEffect(() => {
    apiRequest<PaymentDetail[]>('/payments/me').then((d) => setPayments(d || [])).finally(() => setLoading(false));
  }, []);

  async function requestRefund(e: React.FormEvent) {
    e.preventDefault();
    if (!refundTx) return;
    await apiRequest(`/payments/${refundTx}/refund-request`, { method: 'POST', body: JSON.stringify({ reason }) });
    setMsg('Refund request submitted for administrative review.');
    setRefundTx(null);
    setReason('');
  }

  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Payments & Receipts</h1>
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">{msg}</div>}
      {refundTx && (
        <form onSubmit={requestRefund} className="card-sharp p-5 space-y-3">
          <h2 className="font-heading text-lg font-bold">Request Refund</h2>
          <textarea required rows={2} placeholder="Reason for refund request..." className="input-field" value={reason} onChange={(e) => setReason(e.target.value)} />
          <div className="flex gap-2">
            <button type="submit" className="btn-primary text-xs uppercase">Submit Refund Request</button>
            <button type="button" onClick={() => setRefundTx(null)} className="btn-secondary text-xs uppercase">Cancel</button>
          </div>
        </form>
      )}
      {payments.length === 0 ? (
        <EmptyPanel title="No payment records" />
      ) : (
        <div className="card-sharp overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-charcoal/15 bg-neutral-bg text-xs uppercase dark:border-charcoal-border dark:bg-charcoal">
              <tr>
                <th className="p-3">Track</th><th className="p-3">Order ID</th><th className="p-3">Amount</th><th className="p-3">Status</th><th className="p-3">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
              {payments.map((p) => (
                <tr key={p.order.id}>
                  <td className="p-3 font-medium">{p.track_title}</td>
                  <td className="p-3 font-mono text-xs">{p.order.razorpay_order_id}</td>
                  <td className="p-3">{formatCurrencyINR(p.order.amount_paise, p.order.currency)}</td>
                  <td className="p-3"><StatusBadge status={p.order.status} /></td>
                  <td className="p-3 flex gap-2">
                    {p.transaction && (
                      <>
                        <a href={apiDownloadUrl(`/payments/${p.order.id}/receipt`)} className="btn-secondary px-3 py-1 text-xs">Receipt PDF</a>
                        {p.order.status === 'CAPTURED' && (
                          <button type="button" onClick={() => setRefundTx(p.transaction!.id)} className="btn-secondary px-3 py-1 text-xs">Request Refund</button>
                        )}
                      </>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

export function StudentSettingsPage() {
  const { logoutAll } = useAuth();
  const [reqType, setReqType] = useState('ACCESS');
  const [details, setDetails] = useState('');
  const [msg, setMsg] = useState('');

  async function submitPrivacyReq(e: React.FormEvent) {
    e.preventDefault();
    await apiRequest('/legal/data-requests', { method: 'POST', body: JSON.stringify({ request_type: reqType, details }) });
    setMsg('Your data protection request has been recorded.');
    setDetails('');
  }

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="font-heading text-3xl font-bold">Account & Privacy Settings</h1>
      <div className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">Session Security</h2>
        <p className="text-sm text-charcoal/75 dark:text-white/75">Revoke all active sessions across every browser and device.</p>
        <button type="button" onClick={logoutAll} className="btn-secondary text-xs uppercase">Log Out All Devices</button>
      </div>
      <form onSubmit={submitPrivacyReq} className="card-sharp p-6 space-y-4">
        <h2 className="font-heading text-xl font-bold">Data Access, Correction & Deletion Requests</h2>
        {msg && <p className="text-sm text-emerald-700 dark:text-emerald-300">{msg}</p>}
        <select className="input-field" value={reqType} onChange={(e) => setReqType(e.target.value)}>
          <option value="ACCESS">Data Access Request</option>
          <option value="CORRECTION">Data Correction Request</option>
          <option value="DELETION">Account Deletion / Anonymization Request</option>
        </select>
        <textarea required rows={3} placeholder="Describe your request..." className="input-field" value={details} onChange={(e) => setDetails(e.target.value)} />
        <button type="submit" className="btn-primary text-xs uppercase">Submit Privacy Request</button>
      </form>
    </div>
  );
}
