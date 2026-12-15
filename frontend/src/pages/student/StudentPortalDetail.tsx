import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  AlertCircle, Award, CheckCircle2, CreditCard, Download, ExternalLink, Eye, Lock, MessageSquareWarning, Upload, X,
} from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import {
  Assignment, AssignmentEvaluation, AssignmentSubmission, Certificate,
  CourseModule, ModuleProgress, PaymentComplaint, PaymentDetail, RefundRequestItem, ScoreSummary, TrackApplication,
} from '../../types';
import { formatCurrencyINR, formatDateIST, formatDateTimeIST } from '../../utils/format';
import { ActionButton, EmptyPanel, ErrorBanner, LoadingPanel, StatusBadge } from '../../components/UI';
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
  const [openingModId, setOpeningModId] = useState<string | null>(null);
  const [completingModId, setCompletingModId] = useState<string | null>(null);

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
    if (openingModId) return;
    setErr('');
    setOpeningModId(modID);
    try {
      const res = await apiRequest<{ module: CourseModule }>(`/modules/${modID}/access`, { method: 'POST' });
      setActiveModule(res.module);
      await loadModules(selectedTrack);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to open module');
    } finally {
      setOpeningModId(null);
    }
  }

  async function markComplete(modID: string) {
    if (completingModId) return;
    setErr('');
    setCompletingModId(modID);
    try {
      await apiRequest(`/modules/${modID}/complete`, { method: 'POST' });
      await loadModules(selectedTrack);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to complete module');
    } finally {
      setCompletingModId(null);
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
                  <ActionButton
                    type="button"
                    disabled={locked}
                    loading={openingModId === module.id}
                    loadingText="Opening..."
                    onClick={() => openModule(module.id)}
                    className="btn-secondary text-xs uppercase"
                  >
                    {locked ? <><Lock className="h-3.5 w-3.5" /> Prerequisite Required</> : 'Open Module'}
                  </ActionButton>
                  {!locked && progress?.status !== 'COMPLETED' && (
                    <ActionButton
                      type="button"
                      loading={completingModId === module.id}
                      loadingText="Saving..."
                      onClick={() => markComplete(module.id)}
                      className="btn-primary text-xs uppercase"
                    >
                      <CheckCircle2 className="h-3.5 w-3.5" /> Mark Completed
                    </ActionButton>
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
  const [submittingId, setSubmittingId] = useState<string | null>(null);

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
    if (submittingId) return;
    setErr('');
    setMsg('');
    setSubmittingId(assignmentID);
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
    } finally {
      setSubmittingId(null);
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
                  <ActionButton
                    type="button"
                    loading={submittingId === assignment.id}
                    loadingText="Uploading..."
                    onClick={() => submitWork(assignment.id)}
                    className="btn-primary text-xs uppercase"
                  >
                    <Upload className="h-3.5 w-3.5" /> {subs.length > 0 ? 'Submit New Version' : 'Submit Assignment'}
                  </ActionButton>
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

const COMPLAINT_CATEGORIES = [
  { value: 'PAYMENT_DEBITED_NOT_UPDATED', label: 'Amount debited from bank, order status still pending / failed' },
  { value: 'DUPLICATE_CHARGE', label: 'Charged more than once for the same internship track' },
  { value: 'REFUND_NOT_RECEIVED', label: 'Approved refund not credited to bank / source account' },
  { value: 'RECEIPT_DISCREPANCY', label: 'Receipt details incorrect or invoice PDF unavailable' },
  { value: 'CHECKOUT_FAILURE', label: 'Razorpay checkout failed or session timed out mid-payment' },
  { value: 'FEE_OR_EXEMPTION_ISSUE', label: 'Fee calculation, currency, or payment exemption discrepancy' },
  { value: 'OTHER', label: 'Other payment / billing concern' },
];

export function StudentPaymentsPage() {
  const [payments, setPayments] = useState<PaymentDetail[]>([]);
  const [refunds, setRefunds] = useState<RefundRequestItem[]>([]);
  const [complaints, setComplaints] = useState<PaymentComplaint[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedDetail, setSelectedDetail] = useState<PaymentDetail | null>(null);
  const [refundTx, setRefundTx] = useState<string | null>(null);
  const [reason, setReason] = useState('');
  const [showComplaintForm, setShowComplaintForm] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [complaintForm, setComplaintForm] = useState({
    order_id: '',
    category: 'PAYMENT_DEBITED_NOT_UPDATED',
    subject: '',
    gateway_reference: '',
    amount_inr: '',
    description: '',
  });
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  async function loadAll() {
    try {
      const [payList, refList, cmpList] = await Promise.all([
        apiRequest<PaymentDetail[]>('/payments/me'),
        apiRequest<RefundRequestItem[]>('/payments/refunds/me'),
        apiRequest<PaymentComplaint[]>('/payments/complaints/me'),
      ]);
      setPayments(payList || []);
      setRefunds(refList || []);
      setComplaints(cmpList || []);
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Could not load payment management records');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadAll();
  }, []);

  function openComplaintForPayment(p?: PaymentDetail) {
    setErr('');
    setMsg('');
    if (p) {
      setComplaintForm({
        order_id: p.order.id,
        category: p.order.status === 'FAILED' || p.order.status === 'CREATED' || p.order.status === 'PENDING'
          ? 'PAYMENT_DEBITED_NOT_UPDATED'
          : 'OTHER',
        subject: `Issue regarding ${p.track_title} (${p.order.receipt_number})`,
        gateway_reference: p.transaction?.razorpay_payment_id || p.order.razorpay_order_id || '',
        amount_inr: ((p.order.amount_paise || 0) / 100).toFixed(2),
        description: '',
      });
    } else {
      setComplaintForm({
        order_id: '',
        category: 'PAYMENT_DEBITED_NOT_UPDATED',
        subject: '',
        gateway_reference: '',
        amount_inr: '',
        description: '',
      });
    }
    setShowComplaintForm(true);
  }

  async function requestRefund(e: React.FormEvent) {
    e.preventDefault();
    if (!refundTx) return;
    setErr('');
    setMsg('');
    setSubmitting(true);
    try {
      await apiRequest(`/payments/${refundTx}/refund-request`, { method: 'POST', body: JSON.stringify({ reason }) });
      setMsg('Refund request submitted for administrative review.');
      setRefundTx(null);
      setReason('');
      await loadAll();
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Refund request failed');
    } finally {
      setSubmitting(false);
    }
  }

  async function submitComplaint(e: React.FormEvent) {
    e.preventDefault();
    setErr('');
    setMsg('');
    setSubmitting(true);
    try {
      const parsedAmount = Number(complaintForm.amount_inr || '0');
      const amountPaise = Number.isFinite(parsedAmount) && parsedAmount > 0 ? Math.round(parsedAmount * 100) : 0;
      await apiRequest('/payments/complaints', {
        method: 'POST',
        body: JSON.stringify({
          order_id: complaintForm.order_id,
          category: complaintForm.category,
          subject: complaintForm.subject,
          gateway_reference: complaintForm.gateway_reference,
          amount_disputed_paise: amountPaise,
          description: complaintForm.description,
        }),
      });
      setMsg('Your payment complaint has been registered. A confirmation with your reference ID has been sent to your email.');
      setShowComplaintForm(false);
      await loadAll();
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Could not submit payment complaint');
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) return <LoadingPanel />;

  const capturedPaise = payments
    .filter((p) => p.order.status === 'CAPTURED')
    .reduce((sum, p) => sum + (p.order.amount_paise || 0), 0);
  const pendingOrFailedCount = payments.filter((p) => ['CREATED', 'PENDING', 'FAILED', 'DISPUTED'].includes(p.order.status)).length;
  const openComplaintsCount = complaints.filter((c) => ['OPEN', 'UNDER_REVIEW'].includes(c.status)).length;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="font-heading text-3xl font-bold">Payment Management</h1>
          <p className="mt-1 text-sm text-charcoal/70 dark:text-white/70">
            Inspect full transaction details, download official receipts, request refunds, or raise a complaint for any billing issue.
          </p>
        </div>
        <button
          type="button"
          onClick={() => openComplaintForPayment()}
          className="btn-primary text-xs uppercase"
        >
          <MessageSquareWarning className="h-4 w-4" /> Raise Payment Complaint
        </button>
      </div>

      {msg && (
        <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">
          {msg}
        </div>
      )}
      <ErrorBanner message={err} />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Total Orders</p>
          <p className="mt-1 font-heading text-2xl font-bold">{payments.length}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Verified Paid</p>
          <p className="mt-1 font-heading text-2xl font-bold text-maroon dark:text-gold">{formatCurrencyINR(capturedPaise)}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Pending / Failed</p>
          <p className="mt-1 font-heading text-2xl font-bold">{pendingOrFailedCount}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Active Complaints</p>
          <p className="mt-1 font-heading text-2xl font-bold">{openComplaintsCount}</p>
        </div>
      </div>

      {showComplaintForm && (
        <form onSubmit={submitComplaint} className="card-sharp border-l-4 border-l-maroon p-6 space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="font-heading text-xl font-bold">Raise a Payment Complaint</h2>
              <p className="text-xs text-charcoal/70 dark:text-white/70">
                Report failed checkouts, bank debits not reflected, duplicate charges, refund delays, or general billing discrepancies.
              </p>
            </div>
            <button type="button" onClick={() => setShowComplaintForm(false)} className="text-charcoal/60 hover:text-charcoal dark:text-white/60">
              <X className="h-5 w-5" />
            </button>
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div>
              <label className="block text-xs font-bold uppercase tracking-wider mb-1">Issue Category</label>
              <select
                className="input-field"
                value={complaintForm.category}
                onChange={(e) => setComplaintForm({ ...complaintForm, category: e.target.value })}
              >
                {COMPLAINT_CATEGORIES.map((c) => (
                  <option key={c.value} value={c.value}>{c.label}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="block text-xs font-bold uppercase tracking-wider mb-1">Related Payment Order (Optional)</label>
              <select
                className="input-field"
                value={complaintForm.order_id}
                onChange={(e) => {
                  const oid = e.target.value;
                  const match = payments.find((p) => p.order.id === oid);
                  setComplaintForm((prev) => ({
                    ...prev,
                    order_id: oid,
                    gateway_reference: match ? (match.transaction?.razorpay_payment_id || match.order.razorpay_order_id) : prev.gateway_reference,
                    amount_inr: match ? ((match.order.amount_paise || 0) / 100).toFixed(2) : prev.amount_inr,
                  }));
                }}
              >
                <option value="">General / Payment order not listed</option>
                {payments.map((p) => (
                  <option key={p.order.id} value={p.order.id}>
                    {p.track_title} — {p.order.receipt_number} ({p.order.status}) — {formatCurrencyINR(p.order.amount_paise, p.order.currency)}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="grid gap-4 md:grid-cols-3">
            <div className="md:col-span-2">
              <label className="block text-xs font-bold uppercase tracking-wider mb-1">Subject</label>
              <input
                required
                minLength={3}
                maxLength={200}
                placeholder="Brief summary of the payment issue"
                className="input-field"
                value={complaintForm.subject}
                onChange={(e) => setComplaintForm({ ...complaintForm, subject: e.target.value })}
              />
            </div>
            <div>
              <label className="block text-xs font-bold uppercase tracking-wider mb-1">Disputed Amount (INR, optional)</label>
              <input
                type="number"
                min="0"
                step="0.01"
                placeholder="e.g. 1499.00"
                className="input-field"
                value={complaintForm.amount_inr}
                onChange={(e) => setComplaintForm({ ...complaintForm, amount_inr: e.target.value })}
              />
            </div>
          </div>

          <div>
            <label className="block text-xs font-bold uppercase tracking-wider mb-1">Bank UTR / UPI Ref / Razorpay Payment or Order ID (Optional)</label>
            <input
              maxLength={120}
              placeholder="e.g. pay_... / order_... / 12-digit UPI UTR reference"
              className="input-field font-mono text-xs"
              value={complaintForm.gateway_reference}
              onChange={(e) => setComplaintForm({ ...complaintForm, gateway_reference: e.target.value })}
            />
          </div>

          <div>
            <label className="block text-xs font-bold uppercase tracking-wider mb-1">Detailed Description</label>
            <textarea
              required
              minLength={5}
              rows={3}
              placeholder="Explain what happened, date/time of payment attempt, and what resolution you need..."
              className="input-field"
              value={complaintForm.description}
              onChange={(e) => setComplaintForm({ ...complaintForm, description: e.target.value })}
            />
          </div>

          <div className="flex flex-wrap gap-2">
            <ActionButton type="submit" loading={submitting} loadingText="Submitting..." className="btn-primary text-xs uppercase">
              Submit Payment Complaint
            </ActionButton>
            <button type="button" onClick={() => setShowComplaintForm(false)} className="btn-secondary text-xs uppercase">
              Cancel
            </button>
          </div>
        </form>
      )}

      {refundTx && (
        <form onSubmit={requestRefund} className="card-sharp border-l-4 border-l-gold p-5 space-y-3">
          <h2 className="font-heading text-lg font-bold">Request Refund</h2>
          <textarea required rows={2} placeholder="Reason for refund request..." className="input-field" value={reason} onChange={(e) => setReason(e.target.value)} />
          <div className="flex gap-2">
            <ActionButton type="submit" loading={submitting} loadingText="Submitting..." className="btn-primary text-xs uppercase">
              Submit Refund Request
            </ActionButton>
            <button type="button" onClick={() => setRefundTx(null)} className="btn-secondary text-xs uppercase">Cancel</button>
          </div>
        </form>
      )}

      {selectedDetail && (
        <div className="card-sharp border-2 border-maroon/40 p-6 space-y-5">
          <div className="flex flex-wrap items-start justify-between gap-4 border-b border-charcoal/10 pb-4 dark:border-charcoal-border">
            <div>
              <p className="font-mono text-xs uppercase tracking-wider text-maroon dark:text-gold">Complete Payment Record</p>
              <h2 className="font-heading text-2xl font-bold">{selectedDetail.track_title}</h2>
              <p className="text-xs text-charcoal/70 dark:text-white/70">
                Receipt <span className="font-mono font-semibold">{selectedDetail.order.receipt_number}</span>
                {selectedDetail.track_domain ? ` • ${selectedDetail.track_domain}` : ''}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <StatusBadge status={selectedDetail.order.status} />
              <button type="button" onClick={() => setSelectedDetail(null)} className="btn-secondary px-2.5 py-1 text-xs">
                <X className="h-4 w-4" /> Close
              </button>
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 text-sm">
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Amount & Currency</p>
              <p className="mt-0.5 font-semibold text-base">{formatCurrencyINR(selectedDetail.order.amount_paise, selectedDetail.order.currency)} ({selectedDetail.order.currency})</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Razorpay Order ID</p>
              <p className="mt-0.5 font-mono text-xs break-all">{selectedDetail.order.razorpay_order_id}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Razorpay Payment ID</p>
              <p className="mt-0.5 font-mono text-xs break-all">{selectedDetail.transaction?.razorpay_payment_id || 'Not captured yet'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Verification Method</p>
              <p className="mt-0.5 text-xs uppercase">{selectedDetail.transaction?.gateway_method ? selectedDetail.transaction.gateway_method.replace(/_/g, ' ') : 'Awaiting checkout'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Order Created (IST)</p>
              <p className="mt-0.5 text-xs">{formatDateTimeIST(selectedDetail.order.created_at)}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Verified At (IST)</p>
              <p className="mt-0.5 text-xs">{selectedDetail.transaction?.verified_at ? formatDateTimeIST(selectedDetail.transaction.verified_at) : 'Pending verification'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Application Status</p>
              <div className="mt-1">{selectedDetail.application_status ? <StatusBadge status={selectedDetail.application_status} /> : <span className="text-xs">—</span>}</div>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Policy Consent Snapshot</p>
              <p className="mt-0.5 text-xs">
                {selectedDetail.order.consent_accepted ? `Accepted (${selectedDetail.order.consent_version || 'v1.0'})` : 'Not recorded'}
              </p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Internal Order ID</p>
              <p className="mt-0.5 font-mono text-[11px] text-charcoal/70 dark:text-white/70 break-all">{selectedDetail.order.id}</p>
            </div>
          </div>

          {selectedDetail.refund_request && (
            <div className="border border-charcoal/15 bg-neutral-bg/60 p-4 dark:border-charcoal-border dark:bg-charcoal/40 space-y-1">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-xs font-bold uppercase tracking-wider">Linked Refund Request</p>
                <StatusBadge status={selectedDetail.refund_request.status} />
              </div>
              <p className="text-xs">Requested: {formatCurrencyINR(selectedDetail.refund_request.requested_amount_paise)} — Reason: {selectedDetail.refund_request.reason}</p>
              {selectedDetail.refund_request.review_reason && (
                <p className="text-xs text-maroon dark:text-gold">Admin Review Note: {selectedDetail.refund_request.review_reason}</p>
              )}
              {selectedDetail.refund_transaction && (
                <p className="font-mono text-xs">
                  Gateway Refund ID: {selectedDetail.refund_transaction.razorpay_refund_id} •
                  {selectedDetail.refund_transaction.processed_at
                    ? ` Processed ${formatDateTimeIST(selectedDetail.refund_transaction.processed_at)}`
                    : ` Status ${selectedDetail.refund_transaction.status}`}
                </p>
              )}
            </div>
          )}

          <div className="flex flex-wrap gap-2 pt-2 border-t border-charcoal/10 dark:border-charcoal-border">
            {selectedDetail.transaction && (
              <a href={apiDownloadUrl(`/payments/${selectedDetail.order.id}/receipt`)} className="btn-secondary px-3 py-1.5 text-xs uppercase">
                <Download className="h-3.5 w-3.5" /> Receipt PDF
              </a>
            )}
            {selectedDetail.transaction && selectedDetail.order.status === 'CAPTURED' && !selectedDetail.refund_request && (
              <button
                type="button"
                onClick={() => { setRefundTx(selectedDetail.transaction!.id); setSelectedDetail(null); }}
                className="btn-secondary px-3 py-1.5 text-xs uppercase"
              >
                Request Refund
              </button>
            )}
            <button
              type="button"
              onClick={() => openComplaintForPayment(selectedDetail)}
              className="btn-primary px-3 py-1.5 text-xs uppercase"
            >
              <AlertCircle className="h-3.5 w-3.5" /> Raise Complaint for This Payment
            </button>
          </div>
        </div>
      )}

      <div>
        <h2 className="font-heading text-xl font-bold mb-3">Payment Orders & Transactions</h2>
        {payments.length === 0 ? (
          <EmptyPanel
            title="No payment records yet"
            subtitle="Once you initiate an enrollment fee checkout, all order, transaction, and receipt details appear here. You can still raise a complaint above if you experienced an unrecorded debit."
          />
        ) : (
          <div className="card-sharp overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-charcoal/15 bg-neutral-bg text-xs uppercase dark:border-charcoal-border dark:bg-charcoal">
                <tr>
                  <th className="p-3">Track & Receipt</th>
                  <th className="p-3">Order / Payment ID</th>
                  <th className="p-3">Amount</th>
                  <th className="p-3">Date (IST)</th>
                  <th className="p-3">Status</th>
                  <th className="p-3">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
                {payments.map((p) => (
                  <tr key={p.order.id}>
                    <td className="p-3">
                      <p className="font-medium">{p.track_title}</p>
                      <p className="font-mono text-[11px] text-charcoal/65 dark:text-white/65">{p.order.receipt_number}</p>
                    </td>
                    <td className="p-3 font-mono text-xs">
                      <p>{p.order.razorpay_order_id}</p>
                      <p className="text-[11px] text-charcoal/65 dark:text-white/65">
                        {p.transaction?.razorpay_payment_id || 'No payment captured'}
                      </p>
                    </td>
                    <td className="p-3 font-semibold">{formatCurrencyINR(p.order.amount_paise, p.order.currency)}</td>
                    <td className="p-3 text-xs">{formatDateTimeIST(p.transaction?.verified_at || p.order.created_at)}</td>
                    <td className="p-3 space-y-1">
                      <div><StatusBadge status={p.order.status} /></div>
                      {p.refund_request && (
                        <div className="text-[10px] font-mono uppercase text-charcoal/70 dark:text-white/70">
                          Refund: {p.refund_request.status}
                        </div>
                      )}
                      {(p.complaints_count || 0) > 0 && (
                        <div className="text-[10px] font-mono uppercase text-maroon dark:text-gold">
                          {p.complaints_count} Complaint(s)
                        </div>
                      )}
                    </td>
                    <td className="p-3">
                      <div className="flex flex-wrap gap-2">
                        <button type="button" onClick={() => setSelectedDetail(p)} className="btn-secondary px-2.5 py-1 text-xs">
                          <Eye className="h-3.5 w-3.5" /> Details
                        </button>
                        {p.transaction && (
                          <a href={apiDownloadUrl(`/payments/${p.order.id}/receipt`)} className="btn-secondary px-2.5 py-1 text-xs">
                            <Download className="h-3.5 w-3.5" /> Receipt
                          </a>
                        )}
                        {p.transaction && p.order.status === 'CAPTURED' && !p.refund_request && (
                          <button type="button" onClick={() => setRefundTx(p.transaction!.id)} className="btn-secondary px-2.5 py-1 text-xs">
                            Refund
                          </button>
                        )}
                        <button type="button" onClick={() => openComplaintForPayment(p)} className="btn-secondary px-2.5 py-1 text-xs">
                          Complain
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {refunds.length > 0 && (
        <div>
          <h2 className="font-heading text-xl font-bold mb-3">My Refund Requests</h2>
          <div className="space-y-3">
            {refunds.map((r) => (
              <div key={r.id} className="card-sharp p-4 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="font-semibold">{formatCurrencyINR(r.requested_amount_paise)}</span>
                    <StatusBadge status={r.status} />
                  </div>
                  <p className="mt-1 text-xs text-charcoal/75 dark:text-white/75">Reason: {r.reason}</p>
                  {r.review_reason && (
                    <p className="mt-1 text-xs text-maroon dark:text-gold">Review Note: {r.review_reason}</p>
                  )}
                </div>
                <div className="text-right font-mono text-[11px] text-charcoal/60 dark:text-white/60">
                  <p>Requested {formatDateTimeIST(r.created_at)}</p>
                  {r.reviewed_at && <p>Reviewed {formatDateTimeIST(r.reviewed_at)}</p>}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      <div>
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-heading text-xl font-bold">My Payment Complaints ({complaints.length})</h2>
        </div>
        {complaints.length === 0 ? (
          <EmptyPanel
            title="No payment complaints raised"
            subtitle="If you face any payment deduction without confirmation, failed transaction, duplicate payment, or billing discrepancy, use Raise Payment Complaint."
          />
        ) : (
          <div className="space-y-3">
            {complaints.map((c) => (
              <div key={c.id} className="card-sharp p-5 space-y-2">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-xs font-bold text-maroon dark:text-gold">{c.complaint_ref}</span>
                      <StatusBadge status={c.status} />
                      <span className="rounded bg-neutral-bg px-2 py-0.5 font-mono text-[10px] uppercase text-charcoal/75 dark:bg-white/10 dark:text-white/75">
                        {c.category.replace(/_/g, ' ')}
                      </span>
                    </div>
                    <h3 className="mt-1 font-heading text-lg font-bold">{c.subject}</h3>
                  </div>
                  <div className="text-right text-xs text-charcoal/65 dark:text-white/65">
                    <p>Raised {formatDateTimeIST(c.created_at)}</p>
                    {c.resolved_at && <p>Resolved {formatDateTimeIST(c.resolved_at)}</p>}
                  </div>
                </div>
                <p className="text-sm text-charcoal/85 dark:text-white/85 whitespace-pre-wrap">{c.description}</p>
                <div className="flex flex-wrap gap-x-5 gap-y-1 text-xs text-charcoal/65 dark:text-white/65 font-mono">
                  {c.track_title && <span>Track: {c.track_title}</span>}
                  {c.receipt_number && <span>Receipt: {c.receipt_number}</span>}
                  {c.razorpay_order_id && <span>Order: {c.razorpay_order_id}</span>}
                  {c.gateway_reference && <span>Ref/UTR: {c.gateway_reference}</span>}
                  {c.amount_disputed_paise > 0 && <span>Disputed: {formatCurrencyINR(c.amount_disputed_paise)}</span>}
                </div>
                {c.resolution_summary && (
                  <div className="mt-2 border-t border-charcoal/10 pt-2 text-xs dark:border-charcoal-border">
                    <span className="font-bold uppercase tracking-wider text-maroon dark:text-gold">Admin Resolution: </span>
                    <span>{c.resolution_summary}</span>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export function StudentSettingsPage() {
  const { logoutAll } = useAuth();
  const [reqType, setReqType] = useState('ACCESS');
  const [details, setDetails] = useState('');
  const [msg, setMsg] = useState('');
  const [submittingReq, setSubmittingReq] = useState(false);
  const [loggingOut, setLoggingOut] = useState(false);

  async function handleLogoutAll() {
    if (loggingOut) return;
    setLoggingOut(true);
    try {
      await logoutAll();
    } finally {
      setLoggingOut(false);
    }
  }

  async function submitPrivacyReq(e: React.FormEvent) {
    e.preventDefault();
    if (submittingReq) return;
    setSubmittingReq(true);
    try {
      await apiRequest('/legal/data-requests', { method: 'POST', body: JSON.stringify({ request_type: reqType, details }) });
      setMsg('Your data protection request has been recorded.');
      setDetails('');
    } finally {
      setSubmittingReq(false);
    }
  }

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="font-heading text-3xl font-bold">Account & Privacy Settings</h1>
      <div className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">Session Security</h2>
        <p className="text-sm text-charcoal/75 dark:text-white/75">Revoke all active sessions across every browser and device.</p>
        <ActionButton type="button" loading={loggingOut} loadingText="Logging out..." onClick={handleLogoutAll} className="btn-secondary text-xs uppercase">
          Log Out All Devices
        </ActionButton>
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
        <ActionButton type="submit" loading={submittingReq} loadingText="Submitting..." className="btn-primary text-xs uppercase">
          Submit Privacy Request
        </ActionButton>
      </form>
    </div>
  );
}
