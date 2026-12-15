import React, { useEffect, useState } from 'react';
import { Eye, MessageSquareWarning, X } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import {
  Certificate, CMSContent, InternshipTrack, PagedResponse, PaymentComplaint, PaymentDetail, PolicyVersion,
} from '../../types';
import { formatCurrencyINR, formatDateIST, formatDateTimeIST } from '../../utils/format';
import { ActionButton, EmptyPanel, ErrorBanner, LoadingPanel, PaginationBar, StatusBadge } from '../../components/UI';

const PAGE_LIMIT = 10;

export function AdminStudentsPage() {
  const [students, setStudents] = useState<Array<{ user: { id: string; email: string; account_status: string }; profile: { full_name: string; college: string; degree: string }; applications_count: number; certificates_count: number }>>([]);
  const [studentsTotal, setStudentsTotal] = useState(0);
  const [studentOffset, setStudentOffset] = useState(0);
  const [search, setSearch] = useState('');
  const [submissions, setSubmissions] = useState<Array<{ track: string; submission: { id: string; student_name: string; assignment_title: string; version: number }; evaluation?: { id: string; marks_awarded: number; max_marks_snapshot: number; feedback: string } }>>([]);
  const [submissionsTotal, setSubmissionsTotal] = useState(0);
  const [submissionOffset, setSubmissionOffset] = useState(0);
  const [searching, setSearching] = useState(false);
  const [togglingId, setTogglingId] = useState<string | null>(null);
  const [overridingId, setOverridingId] = useState<string | null>(null);

  async function loadStudents(off = studentOffset, q = search) {
    const d = await apiRequest<PagedResponse<(typeof students)[number]>>(
      `/admin/students?paged=1&limit=${PAGE_LIMIT}&offset=${off}&search=${encodeURIComponent(q)}`,
    );
    setStudents(d?.items || []);
    setStudentsTotal(d?.total || 0);
  }

  async function loadSubmissions(off = submissionOffset) {
    const d = await apiRequest<PagedResponse<(typeof submissions)[number]>>(
      `/admin/submissions?paged=1&limit=${PAGE_LIMIT}&offset=${off}`,
    );
    setSubmissions(d?.items || []);
    setSubmissionsTotal(d?.total || 0);
  }

  useEffect(() => {
    loadStudents(studentOffset, search);
  }, [studentOffset]);

  useEffect(() => {
    loadSubmissions(submissionOffset);
  }, [submissionOffset]);

  async function runSearch() {
    if (searching) return;
    setSearching(true);
    try {
      if (studentOffset !== 0) {
        setStudentOffset(0);
      } else {
        await loadStudents(0, search);
      }
    } finally {
      setSearching(false);
    }
  }

  async function toggleStatus(id: string, current: string) {
    if (togglingId) return;
    const next = current === 'ACTIVE' ? 'SUSPENDED' : 'ACTIVE';
    const reason = window.prompt(`Reason to set account ${next}:`) || 'Administrative review';
    setTogglingId(id);
    try {
      await apiRequest(`/admin/students/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status: next, reason }) });
      await loadStudents(studentOffset, search);
    } finally {
      setTogglingId(null);
    }
  }

  async function overrideEval(evalId: string) {
    if (overridingId) return;
    const newMarks = window.prompt('Enter updated official marks:');
    if (newMarks === null) return;
    const reason = window.prompt('Enter mandatory reason for marks override:');
    if (!reason) return;
    setOverridingId(evalId);
    try {
      await apiRequest(`/admin/evaluations/${evalId}/override`, {
        method: 'PATCH',
        body: JSON.stringify({ new_marks: Number(newMarks), reason }),
      });
      await loadSubmissions(submissionOffset);
    } finally {
      setOverridingId(null);
    }
  }

  return (
    <div className="space-y-8">
      <div className="space-y-4">
        <div className="flex flex-wrap justify-between gap-4">
          <h1 className="font-heading text-3xl font-bold">Student Management</h1>
          <div className="flex gap-2">
            <input placeholder="Search name, email, college..." className="input-field" value={search} onChange={(e) => setSearch(e.target.value)} />
            <ActionButton type="button" loading={searching} loadingText="Searching..." onClick={runSearch} className="btn-primary text-xs uppercase">
              Search
            </ActionButton>
          </div>
        </div>
        <div className="card-sharp overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-charcoal/15 bg-neutral-bg text-xs uppercase dark:border-charcoal-border dark:bg-charcoal">
              <tr><th className="p-3">Student</th><th className="p-3">College</th><th className="p-3">Apps / Certs</th><th className="p-3">Status</th><th className="p-3">Action</th></tr>
            </thead>
            <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
              {students.map((s) => (
                <tr key={s.user.id}>
                  <td className="p-3"><p className="font-semibold">{s.profile.full_name}</p><p className="text-xs text-charcoal/60 dark:text-white/60">{s.user.email}</p></td>
                  <td className="p-3 text-xs">{s.profile.college} ({s.profile.degree})</td>
                  <td className="p-3 text-xs">{s.applications_count} / {s.certificates_count}</td>
                  <td className="p-3"><StatusBadge status={s.user.account_status} /></td>
                  <td className="p-3">
                    <ActionButton
                      type="button"
                      loading={togglingId === s.user.id}
                      loadingText="Updating..."
                      onClick={() => toggleStatus(s.user.id, s.user.account_status)}
                      className="btn-secondary px-3 py-1 text-xs"
                    >
                      {s.user.account_status === 'ACTIVE' ? 'Suspend' : 'Reactivate'}
                    </ActionButton>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <div className="px-4 pb-3">
            <PaginationBar total={studentsTotal} limit={PAGE_LIMIT} offset={studentOffset} onOffsetChange={setStudentOffset} />
          </div>
        </div>
      </div>

      <div className="space-y-4">
        <h2 className="font-heading text-2xl font-bold">Marks Review & Administrative Override</h2>
        {submissions.length === 0 ? <EmptyPanel title="No evaluated submissions yet" /> : (
          <div className="space-y-3">
            {submissions.map((item) => (
              <div key={item.submission.id} className="card-sharp p-4 flex flex-wrap justify-between items-center gap-4">
                <div>
                  <p className="text-xs font-bold uppercase text-maroon dark:text-gold">{item.track} — {item.submission.assignment_title}</p>
                  <p className="font-semibold">{item.submission.student_name} (v{item.submission.version})</p>
                  {item.evaluation && <p className="text-xs">Official Marks: <strong>{item.evaluation.marks_awarded}/{item.evaluation.max_marks_snapshot}</strong> — {item.evaluation.feedback}</p>}
                </div>
                {item.evaluation && (
                  <ActionButton
                    type="button"
                    loading={overridingId === item.evaluation.id}
                    loadingText="Saving..."
                    onClick={() => overrideEval(item.evaluation!.id)}
                    className="btn-secondary text-xs uppercase"
                  >
                    Override Marks
                  </ActionButton>
                )}
              </div>
            ))}
            <PaginationBar total={submissionsTotal} limit={PAGE_LIMIT} offset={submissionOffset} onOffsetChange={setSubmissionOffset} />
          </div>
        )}
      </div>
    </div>
  );
}

export function AdminPaymentsPage() {
  const [payments, setPayments] = useState<PaymentDetail[]>([]);
  const [paymentsTotal, setPaymentsTotal] = useState(0);
  const [payOffset, setPayOffset] = useState(0);
  const [complaints, setComplaints] = useState<PaymentComplaint[]>([]);
  const [complaintsTotal, setComplaintsTotal] = useState(0);
  const [cmpOffset, setCmpOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState<'ledger' | 'complaints'>('ledger');
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [complaintFilter, setComplaintFilter] = useState('ALL');
  const [selectedDetail, setSelectedDetail] = useState<PaymentDetail | null>(null);
  const [editingComplaint, setEditingComplaint] = useState<PaymentComplaint | null>(null);
  const [complaintUpdate, setComplaintUpdate] = useState({ status: 'UNDER_REVIEW', admin_notes: '', resolution_summary: '' });
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  async function load(pOff = payOffset, cOff = cmpOffset, cStatus = complaintFilter) {
    try {
      const statusParam = cStatus === 'ALL' ? '' : `&status=${encodeURIComponent(cStatus)}`;
      const [payPage, cmpPage] = await Promise.all([
        apiRequest<PagedResponse<PaymentDetail>>(`/admin/payments?paged=1&limit=${PAGE_LIMIT}&offset=${pOff}`),
        apiRequest<PagedResponse<PaymentComplaint>>(`/admin/payment-complaints?paged=1&limit=${PAGE_LIMIT}&offset=${cOff}${statusParam}`),
      ]);
      setPayments(payPage?.items || []);
      setPaymentsTotal(payPage?.total || 0);
      setComplaints(cmpPage?.items || []);
      setComplaintsTotal(cmpPage?.total || 0);
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Failed to load payment records');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load(payOffset, cmpOffset, complaintFilter);
  }, [payOffset, cmpOffset, complaintFilter]);

  function startEditComplaint(c: PaymentComplaint) {
    setErr('');
    setMsg('');
    setEditingComplaint(c);
    setComplaintUpdate({
      status: c.status,
      admin_notes: c.admin_notes || '',
      resolution_summary: c.resolution_summary || '',
    });
  }

  const [savingComplaint, setSavingComplaint] = useState(false);

  async function saveComplaintUpdate(e: React.FormEvent) {
    e.preventDefault();
    if (!editingComplaint || savingComplaint) return;
    setErr('');
    setMsg('');
    setSavingComplaint(true);
    try {
      await apiRequest(`/admin/payment-complaints/${editingComplaint.id}`, {
        method: 'PATCH',
        body: JSON.stringify(complaintUpdate),
      });
      setMsg(`Updated complaint ${editingComplaint.complaint_ref} to ${complaintUpdate.status}.`);
      setEditingComplaint(null);
      await load();
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Failed to update complaint');
    } finally {
      setSavingComplaint(false);
    }
  }

  if (loading) return <LoadingPanel />;

  const capturedRevenue = payments
    .filter((p) => p.order.status === 'CAPTURED')
    .reduce((sum, p) => sum + (p.order.amount_paise || 0), 0);
  const pendingOrFailed = payments.filter((p) => ['CREATED', 'PENDING', 'FAILED', 'DISPUTED'].includes(p.order.status)).length;
  const openComplaints = complaints.filter((c) => ['OPEN', 'UNDER_REVIEW'].includes(c.status)).length;

  const q = search.trim().toLowerCase();
  const filteredPayments = payments.filter((p) => {
    if (statusFilter !== 'ALL' && p.order.status !== statusFilter) return false;
    if (!q) return true;
    return [
      p.student_name,
      p.student_email,
      p.track_title,
      p.order.razorpay_order_id,
      p.order.receipt_number,
      p.transaction?.razorpay_payment_id,
    ].some((v) => (v || '').toLowerCase().includes(q));
  });

  const filteredComplaints = complaints.filter((c) => (
    complaintFilter === 'ALL' ? true : c.status === complaintFilter
  ));

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="font-heading text-3xl font-bold">Payment Management</h1>
          <p className="mt-1 text-sm text-charcoal/70 dark:text-white/70">
            Monitor full gateway payment details, inspect linked refund/application state, and resolve student payment complaints.
          </p>
        </div>
        <div className="flex gap-2">
          <button
            type="button"
            onClick={() => setTab('ledger')}
            className={tab === 'ledger' ? 'btn-primary text-xs uppercase' : 'btn-secondary text-xs uppercase'}
          >
            Payments Ledger ({payments.length})
          </button>
          <button
            type="button"
            onClick={() => setTab('complaints')}
            className={tab === 'complaints' ? 'btn-primary text-xs uppercase' : 'btn-secondary text-xs uppercase'}
          >
            <MessageSquareWarning className="h-3.5 w-3.5" /> Complaints ({openComplaints} Open)
          </button>
        </div>
      </div>

      {msg && (
        <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">
          {msg}
        </div>
      )}
      <ErrorBanner message={err} />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Captured Revenue</p>
          <p className="mt-1 font-heading text-2xl font-bold text-maroon dark:text-gold">{formatCurrencyINR(capturedRevenue)}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Total Orders</p>
          <p className="mt-1 font-heading text-2xl font-bold">{payments.length}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Pending / Failed</p>
          <p className="mt-1 font-heading text-2xl font-bold">{pendingOrFailed}</p>
        </div>
        <div className="card-sharp p-4">
          <p className="text-xs font-bold uppercase tracking-wider text-charcoal/60 dark:text-white/60">Open Complaints</p>
          <p className="mt-1 font-heading text-2xl font-bold">{openComplaints}</p>
        </div>
      </div>

      {selectedDetail && (
        <div className="card-sharp border-2 border-maroon/40 p-6 space-y-5">
          <div className="flex flex-wrap items-start justify-between gap-4 border-b border-charcoal/10 pb-4 dark:border-charcoal-border">
            <div>
              <p className="font-mono text-xs uppercase tracking-wider text-maroon dark:text-gold">Detailed Payment Record</p>
              <h2 className="font-heading text-2xl font-bold">{selectedDetail.student_name || 'Student'} — {selectedDetail.track_title}</h2>
              <p className="text-xs text-charcoal/70 dark:text-white/70">
                {selectedDetail.student_email || '—'} • Receipt <span className="font-mono font-semibold">{selectedDetail.order.receipt_number}</span>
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
              <p className="mt-0.5 font-mono text-xs break-all">{selectedDetail.transaction?.razorpay_payment_id || '—'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Gateway Method</p>
              <p className="mt-0.5 text-xs uppercase">{selectedDetail.transaction?.gateway_method ? selectedDetail.transaction.gateway_method.replace(/_/g, ' ') : 'Awaiting payment'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Created At (IST)</p>
              <p className="mt-0.5 text-xs">{formatDateTimeIST(selectedDetail.order.created_at)}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Verified At (IST)</p>
              <p className="mt-0.5 text-xs">{selectedDetail.transaction?.verified_at ? formatDateTimeIST(selectedDetail.transaction.verified_at) : 'Not verified'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Application Status</p>
              <div className="mt-1">{selectedDetail.application_status ? <StatusBadge status={selectedDetail.application_status} /> : <span className="text-xs">—</span>}</div>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Checkout Consent</p>
              <p className="mt-0.5 text-xs">{selectedDetail.order.consent_accepted ? `Accepted (${selectedDetail.order.consent_version || 'v1.0'})` : 'Not recorded'}</p>
            </div>
            <div>
              <p className="text-[11px] font-bold uppercase tracking-wider text-charcoal/55 dark:text-white/55">Complaints Linked</p>
              <p className="mt-0.5 text-xs font-semibold">{selectedDetail.complaints_count || 0}</p>
            </div>
          </div>

          {selectedDetail.refund_request && (
            <div className="border border-charcoal/15 bg-neutral-bg/60 p-4 dark:border-charcoal-border dark:bg-charcoal/40 space-y-1">
              <div className="flex items-center justify-between">
                <p className="text-xs font-bold uppercase tracking-wider">Refund Details</p>
                <StatusBadge status={selectedDetail.refund_request.status} />
              </div>
              <p className="text-xs">Requested {formatCurrencyINR(selectedDetail.refund_request.requested_amount_paise)} — Reason: {selectedDetail.refund_request.reason}</p>
              {selectedDetail.refund_transaction && (
                  <p className="font-mono text-xs">
                    Razorpay Refund ID: {selectedDetail.refund_transaction.razorpay_refund_id} •
                    {selectedDetail.refund_transaction.processed_at
                      ? ` Processed ${formatDateTimeIST(selectedDetail.refund_transaction.processed_at)}`
                      : ` Status ${selectedDetail.refund_transaction.status}`}
                  </p>
              )}
            </div>
          )}
        </div>
      )}

      {tab === 'ledger' ? (
        <div className="space-y-4">
          <div className="flex flex-wrap gap-3">
            <input
              placeholder="Search student, email, order ID, payment ID, receipt #, track..."
              className="input-field max-w-md"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <select className="input-field w-48" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
              <option value="ALL">All Statuses</option>
              <option value="CAPTURED">CAPTURED</option>
              <option value="CREATED">CREATED</option>
              <option value="PENDING">PENDING</option>
              <option value="FAILED">FAILED</option>
              <option value="REFUNDED">REFUNDED</option>
              <option value="DISPUTED">DISPUTED</option>
            </select>
          </div>

          {filteredPayments.length === 0 ? <EmptyPanel title="No matching payment orders" /> : (
            <div className="card-sharp overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="border-b border-charcoal/15 bg-neutral-bg text-xs uppercase dark:border-charcoal-border dark:bg-charcoal">
                  <tr>
                    <th className="p-3">Student</th>
                    <th className="p-3">Track & Receipt</th>
                    <th className="p-3">Order / Payment ID</th>
                    <th className="p-3">Amount</th>
                    <th className="p-3">Created / Verified (IST)</th>
                    <th className="p-3">Status</th>
                    <th className="p-3">Details</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
                  {filteredPayments.map((p) => (
                    <tr key={p.order.id}>
                      <td className="p-3">
                        <p className="font-medium">{p.student_name || '—'}</p>
                        <p className="text-xs text-charcoal/65 dark:text-white/65">{p.student_email || '—'}</p>
                      </td>
                      <td className="p-3">
                        <p className="text-xs font-medium">{p.track_title}</p>
                        <p className="font-mono text-[11px] text-charcoal/65 dark:text-white/65">{p.order.receipt_number}</p>
                      </td>
                      <td className="p-3 font-mono text-xs">
                        <p>{p.order.razorpay_order_id}</p>
                        <p className="text-[11px] text-charcoal/65 dark:text-white/65">{p.transaction?.razorpay_payment_id || '—'}</p>
                      </td>
                      <td className="p-3 font-semibold">{formatCurrencyINR(p.order.amount_paise, p.order.currency)}</td>
                      <td className="p-3 text-xs">
                        <p>{formatDateTimeIST(p.transaction?.verified_at || p.order.created_at)}</p>
                        {p.transaction?.gateway_method && (
                          <p className="text-[11px] uppercase text-charcoal/60 dark:text-white/60">{p.transaction.gateway_method.replace(/_/g, ' ')}</p>
                        )}
                      </td>
                      <td className="p-3 space-y-1">
                        <div><StatusBadge status={p.order.status} /></div>
                        {p.refund_request && (
                          <p className="font-mono text-[10px] uppercase text-charcoal/70 dark:text-white/70">Refund: {p.refund_request.status}</p>
                        )}
                        {(p.complaints_count || 0) > 0 && (
                          <p className="font-mono text-[10px] uppercase text-maroon dark:text-gold">{p.complaints_count} Complaint(s)</p>
                        )}
                      </td>
                      <td className="p-3">
                        <button type="button" onClick={() => setSelectedDetail(p)} className="btn-secondary px-2.5 py-1 text-xs">
                          <Eye className="h-3.5 w-3.5" /> Inspect
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <div className="px-4 pb-3">
                <PaginationBar total={paymentsTotal} limit={PAGE_LIMIT} offset={payOffset} onOffsetChange={setPayOffset} />
              </div>
            </div>
          )}
        </div>
      ) : (
        <div className="space-y-4">
          <div className="flex flex-wrap gap-2">
            {['ALL', 'OPEN', 'UNDER_REVIEW', 'RESOLVED', 'REJECTED', 'CLOSED'].map((st) => (
              <button
                key={st}
                type="button"
                onClick={() => { setCmpOffset(0); setComplaintFilter(st); }}
                className={complaintFilter === st ? 'btn-primary px-3 py-1.5 text-xs uppercase' : 'btn-secondary px-3 py-1.5 text-xs uppercase'}
              >
                {st.replace(/_/g, ' ')}
              </button>
            ))}
          </div>

          {editingComplaint && (
            <form onSubmit={saveComplaintUpdate} className="card-sharp border-l-4 border-l-maroon p-6 space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="font-mono text-xs text-maroon dark:text-gold">{editingComplaint.complaint_ref}</p>
                  <h2 className="font-heading text-xl font-bold">Review & Resolve Complaint</h2>
                </div>
                <button type="button" onClick={() => setEditingComplaint(null)} className="text-charcoal/60">
                  <X className="h-5 w-5" />
                </button>
              </div>
              <div className="grid gap-4 md:grid-cols-2">
                <div>
                  <label className="block text-xs font-bold uppercase tracking-wider mb-1">Complaint Status</label>
                  <select
                    className="input-field"
                    value={complaintUpdate.status}
                    onChange={(e) => setComplaintUpdate({ ...complaintUpdate, status: e.target.value })}
                  >
                    <option value="OPEN">OPEN</option>
                    <option value="UNDER_REVIEW">UNDER REVIEW</option>
                    <option value="RESOLVED">RESOLVED</option>
                    <option value="REJECTED">REJECTED</option>
                    <option value="CLOSED">CLOSED</option>
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-bold uppercase tracking-wider mb-1">Internal Admin Notes</label>
                  <input
                    placeholder="Internal reconciliation note (not emailed)"
                    className="input-field"
                    value={complaintUpdate.admin_notes}
                    onChange={(e) => setComplaintUpdate({ ...complaintUpdate, admin_notes: e.target.value })}
                  />
                </div>
              </div>
              <div>
                <label className="block text-xs font-bold uppercase tracking-wider mb-1">
                  Resolution Summary (Visible to student & sent via email)
                </label>
                <textarea
                  rows={3}
                  required={complaintUpdate.status === 'RESOLVED' || complaintUpdate.status === 'REJECTED'}
                  placeholder="Provide clear resolution findings, gateway settlement status, or next steps..."
                  className="input-field"
                  value={complaintUpdate.resolution_summary}
                  onChange={(e) => setComplaintUpdate({ ...complaintUpdate, resolution_summary: e.target.value })}
                />
              </div>
              <div className="flex gap-2">
                <ActionButton type="submit" loading={savingComplaint} loadingText="Saving..." className="btn-primary text-xs uppercase">
                  Save Complaint Update
                </ActionButton>
                <button type="button" onClick={() => setEditingComplaint(null)} className="btn-secondary text-xs uppercase">Cancel</button>
              </div>
            </form>
          )}

          {filteredComplaints.length === 0 ? (
            <EmptyPanel title="No payment complaints in this filter" />
          ) : (
            <div className="space-y-3">
              {filteredComplaints.map((c) => (
                <div key={c.id} className="card-sharp p-5 space-y-3">
                  <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-mono text-xs font-bold text-maroon dark:text-gold">{c.complaint_ref}</span>
                        <StatusBadge status={c.status} />
                        <span className="rounded bg-neutral-bg px-2 py-0.5 font-mono text-[10px] uppercase dark:bg-white/10">
                          {c.category.replace(/_/g, ' ')}
                        </span>
                      </div>
                      <h3 className="mt-1 font-heading text-lg font-bold">{c.subject}</h3>
                      <p className="text-xs text-charcoal/70 dark:text-white/70">
                        Student: <span className="font-semibold">{c.student_name || '—'}</span> ({c.student_email || '—'})
                      </p>
                    </div>
                    <div className="flex flex-col items-end gap-2">
                      <button type="button" onClick={() => startEditComplaint(c)} className="btn-secondary px-3 py-1.5 text-xs uppercase">
                        Update / Resolve
                      </button>
                      <span className="font-mono text-[11px] text-charcoal/60 dark:text-white/60">
                        Raised {formatDateTimeIST(c.created_at)}
                      </span>
                    </div>
                  </div>
                  <p className="text-sm text-charcoal/85 dark:text-white/85 whitespace-pre-wrap">{c.description}</p>
                  <div className="flex flex-wrap gap-x-5 gap-y-1 font-mono text-xs text-charcoal/65 dark:text-white/65">
                    {c.track_title && <span>Track: {c.track_title}</span>}
                    {c.receipt_number && <span>Receipt: {c.receipt_number}</span>}
                    {c.razorpay_order_id && <span>Order: {c.razorpay_order_id}</span>}
                    {c.gateway_reference && <span>UTR/Ref: {c.gateway_reference}</span>}
                    {c.amount_disputed_paise > 0 && <span>Amount: {formatCurrencyINR(c.amount_disputed_paise)}</span>}
                  </div>
                  {(c.resolution_summary || c.admin_notes) && (
                    <div className="border-t border-charcoal/10 pt-2 text-xs space-y-1 dark:border-charcoal-border">
                      {c.admin_notes && <p><span className="font-bold">Internal Notes:</span> {c.admin_notes}</p>}
                      {c.resolution_summary && <p><span className="font-bold text-maroon dark:text-gold">Resolution Sent:</span> {c.resolution_summary}</p>}
                    </div>
                  )}
                </div>
              ))}
              <PaginationBar total={complaintsTotal} limit={PAGE_LIMIT} offset={cmpOffset} onOffsetChange={setCmpOffset} />
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export function AdminRefundsPage() {
  const [refunds, setRefunds] = useState<Array<{ id: string; transaction_id: string; requested_amount_paise: number; reason: string; status: string; created_at: string }>>([]);
  const [reviewingAction, setReviewingAction] = useState<string | null>(null);
  async function load() {
    const d = await apiRequest<typeof refunds>('/admin/refunds');
    setRefunds(d || []);
  }
  useEffect(() => { load(); }, []);

  async function review(id: string, approve: boolean) {
    if (reviewingAction) return;
    const reason = window.prompt(approve ? 'Approval reason:' : 'Rejection reason:');
    if (!reason) return;
    setReviewingAction(`${id}:${approve ? 'approve' : 'reject'}`);
    try {
      await apiRequest(`/admin/refunds/${id}/review`, { method: 'POST', body: JSON.stringify({ approve, reason }) });
      await load();
    } finally {
      setReviewingAction(null);
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Refund Management</h1>
      {refunds.length === 0 ? <EmptyPanel title="No refund requests" /> : (
        <div className="space-y-3">
          {refunds.map((r) => (
            <div key={r.id} className="card-sharp p-5 flex flex-wrap justify-between items-center gap-4">
              <div>
                <div className="flex items-center gap-3">
                  <p className="font-bold">{formatCurrencyINR(r.requested_amount_paise)}</p>
                  <StatusBadge status={r.status} />
                </div>
                <p className="text-xs text-charcoal/70 dark:text-white/70">{r.reason} • {formatDateTimeIST(r.created_at)}</p>
              </div>
              {r.status === 'PENDING' && (
                <div className="flex gap-2">
                  <ActionButton
                    type="button"
                    disabled={!!reviewingAction}
                    loading={reviewingAction === `${r.id}:approve`}
                    loadingText="Approving..."
                    onClick={() => review(r.id, true)}
                    className="btn-primary px-3 py-1.5 text-xs"
                  >
                    Approve via Razorpay
                  </ActionButton>
                  <ActionButton
                    type="button"
                    disabled={!!reviewingAction}
                    loading={reviewingAction === `${r.id}:reject`}
                    loadingText="Rejecting..."
                    onClick={() => review(r.id, false)}
                    className="btn-secondary px-3 py-1.5 text-xs"
                  >
                    Reject
                  </ActionButton>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function AdminCertificatesPage() {
  const [certs, setCerts] = useState<Certificate[]>([]);
  const [students, setStudents] = useState<Array<{ user: { id: string; email: string }; profile: { full_name: string } }>>([]);
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [cfg, setCfg] = useState({ diamond_min: 90, gold_min: 80, silver_min: 65, bronze_min: 40, min_passing_percentage: 40, require_all_mandatory_modules: true, require_all_mandatory_assignments: true });
  const [issueForm, setIssueForm] = useState({ student_id: '', track_id: '', early_override: false, reason: '' });
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [issuing, setIssuing] = useState(false);
  const [savingCfg, setSavingCfg] = useState(false);
  const [revokingId, setRevokingId] = useState<string | null>(null);

  async function load() {
    const [cs, st, tr, c] = await Promise.all([
      apiRequest<Certificate[]>('/admin/certificates'),
      apiRequest<typeof students>('/admin/students?limit=50'),
      apiRequest<InternshipTrack[]>('/admin/internships'),
      apiRequest<typeof cfg>('/admin/certificates/config'),
    ]);
    setCerts(cs || []);
    setStudents(st || []);
    setTracks(tr || []);
    if (c) setCfg(c);
    if (st && st.length > 0 && !issueForm.student_id) setIssueForm((f) => ({ ...f, student_id: st[0].user.id }));
    if (tr && tr.length > 0 && !issueForm.track_id) setIssueForm((f) => ({ ...f, track_id: tr[0].id }));
  }
  useEffect(() => { load(); }, []);

  async function saveCfg(e: React.FormEvent) {
    e.preventDefault();
    if (savingCfg) return;
    setErr(''); setMsg('');
    setSavingCfg(true);
    try {
      await apiRequest('/admin/certificates/config', {
        method: 'PUT',
        body: JSON.stringify({
          ...cfg,
          diamond_min: Number(cfg.diamond_min), gold_min: Number(cfg.gold_min),
          silver_min: Number(cfg.silver_min), bronze_min: Number(cfg.bronze_min),
          min_passing_percentage: Number(cfg.min_passing_percentage),
        }),
      });
      setMsg('Achievement thresholds saved.');
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Save failed');
    } finally {
      setSavingCfg(false);
    }
  }

  async function issueCert(e: React.FormEvent) {
    e.preventDefault();
    if (issuing) return;
    setErr(''); setMsg('');
    setIssuing(true);
    try {
      await apiRequest('/admin/certificates/issue', { method: 'POST', body: JSON.stringify(issueForm) });
      setMsg('Certificate issued with unique CID & QR code.');
      load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Issuance failed');
    } finally {
      setIssuing(false);
    }
  }

  async function revokeCert(id: string) {
    if (revokingId) return;
    const reason = window.prompt('Enter mandatory revocation reason:');
    if (!reason) return;
    setRevokingId(id);
    try {
      await apiRequest(`/admin/certificates/${id}/revoke`, { method: 'POST', body: JSON.stringify({ reason }) });
      await load();
    } finally {
      setRevokingId(null);
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Certificate Management</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}

      <div className="grid gap-6 lg:grid-cols-2">
        <form onSubmit={issueCert} className="card-sharp p-6 space-y-3">
          <h2 className="font-heading text-xl font-bold">Issue Certificate</h2>
          <select className="input-field" value={issueForm.student_id} onChange={(e) => setIssueForm({ ...issueForm, student_id: e.target.value })}>
            {students.map((s) => <option key={s.user.id} value={s.user.id}>{s.profile.full_name} ({s.user.email})</option>)}
          </select>
          <select className="input-field" value={issueForm.track_id} onChange={(e) => setIssueForm({ ...issueForm, track_id: e.target.value })}>
            {tracks.map((t) => <option key={t.id} value={t.id}>{t.title}</option>)}
          </select>
          <label className="flex items-center gap-2 text-xs">
            <input type="checkbox" checked={issueForm.early_override} onChange={(e) => setIssueForm({ ...issueForm, early_override: e.target.checked })} />
            <span>Early / Exceptional Override (requires mandatory reason)</span>
          </label>
          <input placeholder="Issuance / Override reason" className="input-field" value={issueForm.reason} onChange={(e) => setIssueForm({ ...issueForm, reason: e.target.value })} />
          <ActionButton type="submit" loading={issuing} loadingText="Issuing..." className="btn-primary text-xs uppercase">
            Issue Certificate PDF + QR
          </ActionButton>
        </form>

        <form onSubmit={saveCfg} className="card-sharp p-6 space-y-3">
          <h2 className="font-heading text-xl font-bold">Achievement Thresholds (%)</h2>
          <div className="grid grid-cols-2 gap-3 text-xs">
            <div><label>Diamond Min %</label><input type="number" className="input-field mt-1" value={cfg.diamond_min} onChange={(e) => setCfg({ ...cfg, diamond_min: Number(e.target.value) })} /></div>
            <div><label>Gold Min %</label><input type="number" className="input-field mt-1" value={cfg.gold_min} onChange={(e) => setCfg({ ...cfg, gold_min: Number(e.target.value) })} /></div>
            <div><label>Silver Min %</label><input type="number" className="input-field mt-1" value={cfg.silver_min} onChange={(e) => setCfg({ ...cfg, silver_min: Number(e.target.value) })} /></div>
            <div><label>Bronze Min %</label><input type="number" className="input-field mt-1" value={cfg.bronze_min} onChange={(e) => setCfg({ ...cfg, bronze_min: Number(e.target.value) })} /></div>
          </div>
          <ActionButton type="submit" loading={savingCfg} loadingText="Saving..." className="btn-secondary text-xs uppercase">
            Save Thresholds
          </ActionButton>
        </form>
      </div>

      <div className="space-y-3">
        {certs.map((c) => (
          <div key={c.id} className="card-sharp p-4 flex flex-wrap justify-between items-center gap-4">
            <div>
              <div className="flex items-center gap-3">
                <span className="font-mono font-bold text-maroon dark:text-gold">{c.cid}</span>
                <StatusBadge status={c.status} />
                <StatusBadge status={c.achievement_level} />
              </div>
              <p className="text-sm font-semibold mt-1">{c.student_name_snapshot} — {c.track_title_snapshot} ({c.final_percentage}%)</p>
              <p className="text-xs text-charcoal/60 dark:text-white/60">Issued {formatDateIST(c.issued_at)}</p>
            </div>
            <div className="flex gap-2">
              <a href={apiDownloadUrl(`/admin/certificates/${c.id}/download`)} className="btn-secondary px-3 py-1.5 text-xs">PDF</a>
              {c.status === 'VALID' && (
                <ActionButton
                  type="button"
                  loading={revokingId === c.id}
                  loadingText="Revoking..."
                  onClick={() => revokeCert(c.id)}
                  className="btn-secondary px-3 py-1.5 text-xs text-red-700"
                >
                  Revoke
                </ActionButton>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminContentPage() {
  const [cmsList, setCmsList] = useState<CMSContent[]>([]);
  const [enquiries, setEnquiries] = useState<Array<{ id: string; full_name: string; email: string; subject: string; message: string; created_at: string }>>([]);
  const [bannerText, setBannerText] = useState('');
  const [msg, setMsg] = useState('');
  const [savingBanner, setSavingBanner] = useState(false);

  async function load() {
    const [c, eq] = await Promise.all([
      apiRequest<CMSContent[]>('/public/cms'),
      apiRequest<typeof enquiries>('/admin/enquiries'),
    ]);
    setCmsList(c || []);
    setEnquiries(eq || []);
    const ann = (c || []).find((x) => x.section_key === 'announcement_banner');
    if (ann) setBannerText(String((ann.content as { text?: string }).text || ''));
  }
  useEffect(() => { load(); }, []);

  async function saveBanner(e: React.FormEvent) {
    e.preventDefault();
    if (savingBanner) return;
    setSavingBanner(true);
    try {
      await apiRequest('/admin/cms', {
        method: 'PUT',
        body: JSON.stringify({
          section_key: 'announcement_banner',
          title: 'Platform Announcement',
          is_published: true,
          content: { enabled: true, badge: 'Admissions Open 2026', text: bannerText },
        }),
      });
      setMsg('Homepage announcement updated.');
      load();
    } finally {
      setSavingBanner(false);
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Website Content & Enquiries</h1>
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      <form onSubmit={saveBanner} className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">Homepage Announcement Banner</h2>
        <input className="input-field" value={bannerText} onChange={(e) => setBannerText(e.target.value)} />
        <ActionButton type="submit" loading={savingBanner} loadingText="Publishing..." className="btn-primary text-xs uppercase">
          Publish Announcement
        </ActionButton>
      </form>
      <div className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">Public Contact Enquiries ({enquiries.length})</h2>
        {enquiries.map((e) => (
          <div key={e.id} className="border border-charcoal/10 p-3 text-xs dark:border-charcoal-border">
            <p className="font-bold">{e.subject} — {e.full_name} ({e.email})</p>
            <p className="mt-1">{e.message}</p>
          </div>
        ))}
        {cmsList.length === 0 && <p className="text-xs">No CMS blocks</p>}
      </div>
    </div>
  );
}

export function AdminPoliciesPage() {
  const [policies, setPolicies] = useState<PolicyVersion[]>([]);
  const [form, setForm] = useState({ policy_type: 'REFUND_POLICY', version: 'v1.1', content_markdown: '' });
  const [msg, setMsg] = useState('');
  const [publishing, setPublishing] = useState(false);

  async function load() {
    const d = await apiRequest<PolicyVersion[]>('/public/policies');
    setPolicies(d || []);
  }
  useEffect(() => { load(); }, []);

  async function publish(e: React.FormEvent) {
    e.preventDefault();
    if (publishing) return;
    setPublishing(true);
    try {
      await apiRequest('/admin/policies', { method: 'PUT', body: JSON.stringify(form) });
      setMsg('New legal policy version published.');
      load();
    } finally {
      setPublishing(false);
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Legal Policies & Consent Versions</h1>
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      <form onSubmit={publish} className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">Publish Updated Policy Version</h2>
        <div className="grid gap-3 sm:grid-cols-2">
          <select className="input-field" value={form.policy_type} onChange={(e) => setForm({ ...form, policy_type: e.target.value })}>
            <option value="PRIVACY_POLICY">PRIVACY_POLICY</option>
            <option value="TERMS">TERMS</option>
            <option value="REFUND_POLICY">REFUND_POLICY</option>
            <option value="DATA_PROTECTION">DATA_PROTECTION</option>
          </select>
          <input required placeholder="Version (e.g. v1.1)" className="input-field" value={form.version} onChange={(e) => setForm({ ...form, version: e.target.value })} />
        </div>
        <textarea required rows={4} placeholder="Policy markdown content..." className="input-field" value={form.content_markdown} onChange={(e) => setForm({ ...form, content_markdown: e.target.value })} />
        <ActionButton type="submit" loading={publishing} loadingText="Publishing..." className="btn-primary text-xs uppercase">
          Publish Policy Version
        </ActionButton>
      </form>
      <div className="space-y-3">
        {policies.map((p) => (
          <div key={p.id} className="card-sharp p-4">
            <p className="font-bold">{p.title} ({p.version})</p>
            <p className="mt-1 text-xs text-charcoal/75 dark:text-white/75">{p.content_markdown}</p>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminAuditLogsPage() {
  const [logs, setLogs] = useState<Array<{ id: string; actor_role: string; action: string; entity_type: string; entity_id: string; reason: string; created_at: string }>>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    apiRequest<PagedResponse<(typeof logs)[number]>>(`/admin/audit-logs?paged=1&limit=${PAGE_LIMIT}&offset=${offset}`)
      .then((d) => {
        setLogs(d?.items || []);
        setTotal(d?.total || 0);
      })
      .finally(() => setLoading(false));
  }, [offset]);

  if (loading && logs.length === 0) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Immutable Audit Logs</h1>
        <span className="font-mono text-xs text-charcoal/65 dark:text-white/65">
          10 records / query (SQL OFFSET {offset})
        </span>
      </div>
      <div className="card-sharp overflow-x-auto">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-charcoal/15 bg-neutral-bg uppercase dark:border-charcoal-border dark:bg-charcoal">
            <tr><th className="p-3">Time (IST)</th><th className="p-3">Role</th><th className="p-3">Action</th><th className="p-3">Entity</th><th className="p-3">Reason</th></tr>
          </thead>
          <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
            {logs.map((l) => (
              <tr key={l.id}>
                <td className="p-3 whitespace-nowrap">{formatDateTimeIST(l.created_at)}</td>
                <td className="p-3 font-semibold">{l.actor_role}</td>
                <td className="p-3 font-mono">{l.action}</td>
                <td className="p-3">{l.entity_type}</td>
                <td className="p-3">{l.reason || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <div className="px-4 pb-3">
          <PaginationBar total={total} limit={PAGE_LIMIT} offset={offset} onOffsetChange={setOffset} />
        </div>
      </div>
    </div>
  );
}

export function AdminSettingsPage() {
  const { user, logoutAll } = useAuth();
  const [requests, setRequests] = useState<Array<{ id: string; user_id: string; request_type: string; details: string; status: string }>>([]);
  const [loggingOut, setLoggingOut] = useState(false);
  useEffect(() => {
    apiRequest<typeof requests>('/admin/data-requests').then((d) => setRequests(d || []));
  }, []);
  async function handleLogoutAll() {
    if (loggingOut) return;
    setLoggingOut(true);
    try {
      await logoutAll();
    } finally {
      setLoggingOut(false);
    }
  }
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">System & Compliance Settings</h1>
      <div className="card-sharp p-6 space-y-3 text-sm">
        <p><strong>Administrator:</strong> {user?.email}</p>
        <ActionButton type="button" loading={loggingOut} loadingText="Revoking..." onClick={handleLogoutAll} className="btn-secondary text-xs uppercase">
          Revoke All Admin Sessions
        </ActionButton>
      </div>
      <div className="card-sharp p-6 space-y-3">
        <h2 className="font-heading text-xl font-bold">User Data Access / Deletion Requests ({requests.length})</h2>
        {requests.map((r) => (
          <div key={r.id} className="border border-charcoal/10 p-3 text-xs flex justify-between dark:border-charcoal-border">
            <div><p className="font-bold">{r.request_type}</p><p>{r.details}</p></div>
            <StatusBadge status={r.status} />
          </div>
        ))}
      </div>
    </div>
  );
}
