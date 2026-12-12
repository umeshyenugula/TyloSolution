import React, { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { ArrowLeft, CheckCircle2 } from 'lucide-react';
import { apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import { Assignment, CourseModule, InternshipTrack } from '../../types';
import { formatCurrencyINR, formatDateIST } from '../../utils/format';
import { ActionButton, ErrorBanner, LoadingPanel } from '../../components/UI';

export function InternshipDetailPage() {
  const { slug } = useParams<{ slug: string }>();
  const { user } = useAuth();
  const navigate = useNavigate();

  const [data, setData] = useState<{ track: InternshipTrack; modules: CourseModule[]; assignments: Assignment[] } | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [applying, setApplying] = useState(false);
  const [eligibleOk, setEligibleOk] = useState(false);
  const [termsOk, setTermsOk] = useState(false);
  const [sop, setSop] = useState('');
  const [applyMsg, setApplyMsg] = useState('');

  useEffect(() => {
    setLoading(true);
    apiRequest<{ track: InternshipTrack; modules: CourseModule[]; assignments: Assignment[] }>(`/internships/${slug}`)
      .then((res) => setData(res))
      .catch((err) => setError(err instanceof Error ? err.message : 'Track not found'))
      .finally(() => setLoading(false));
  }, [slug]);

  async function handleApply(e: React.FormEvent) {
    e.preventDefault();
    if (!user) {
      navigate(`/student/login?redirect=${encodeURIComponent(`/internships/${slug}`)}`);
      return;
    }
    if (!data) return;
    setApplying(true);
    setError('');
    try {
      await apiRequest(`/internships/${data.track.id}/apply`, {
        method: 'POST',
        body: JSON.stringify({
          eligibility_confirmed: eligibleOk,
          accept_terms: termsOk,
          statement_of_purpose: sop,
        }),
      });
      setApplyMsg('Application submitted! Redirecting to My Applications for payment & status tracking...');
      setTimeout(() => navigate('/student/dashboard/applications'), 1200);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not apply');
    } finally {
      setApplying(false);
    }
  }

  if (loading) return <div className="mx-auto max-w-5xl px-4 py-12"><LoadingPanel /></div>;
  if (!data) return <div className="mx-auto max-w-5xl px-4 py-12"><ErrorBanner message={error || 'Internship not found'} /></div>;

  const { track } = data;
  const modules = data.modules || [];
  const assignments = data.assignments || [];
  const learningOutcomes = track.learning_outcomes || [];

  return (
    <div className="mx-auto max-w-6xl px-4 py-12 sm:px-6 lg:px-8">
      <Link to="/internships" className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-maroon hover:underline dark:text-gold">
        <ArrowLeft className="h-3.5 w-3.5" /> Back to Internship Tracks
      </Link>

      <div className="mt-6 grid gap-8 lg:grid-cols-12">
        <div className="lg:col-span-8 space-y-8">
          <div className="card-sharp p-8">
            <div className="flex flex-wrap items-center gap-3">
              <span className="text-xs font-bold uppercase tracking-widest text-maroon dark:text-gold">{track.domain}</span>
              <span className="rounded-full bg-[#EBE7DA] px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-wider text-[#2B2927]/75 dark:bg-white/10 dark:text-white/75">{track.duration_label}</span>
            </div>
            <h1 className="mt-3 font-heading text-3xl font-bold sm:text-4xl">{track.title}</h1>
            <p className="mt-4 text-sm leading-relaxed text-charcoal/80 dark:text-white/80">{track.description}</p>

            {learningOutcomes.length > 0 && (
              <div className="mt-6 border-t border-charcoal/10 pt-5 dark:border-charcoal-border">
                <h2 className="font-heading text-lg font-bold">Learning Outcomes</h2>
                <ul className="mt-3 space-y-2">
                  {learningOutcomes.map((o) => (
                    <li key={o} className="flex items-start gap-2 text-sm">
                      <CheckCircle2 className="mt-0.5 h-4 w-4 text-maroon dark:text-gold shrink-0" />
                      <span>{o}</span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </div>

          <div className="card-sharp p-6">
            <h2 className="font-heading text-xl font-bold">Curriculum Modules ({modules.length})</h2>
            <div className="mt-4 space-y-3">
              {modules.map((m) => (
                <div key={m.id} className="border border-charcoal/10 p-4 dark:border-charcoal-border">
                  <p className="text-sm font-bold">{m.title}</p>
                  <p className="mt-1 text-xs text-charcoal/70 dark:text-white/70">{m.description}</p>
                </div>
              ))}
              {modules.length === 0 && <p className="text-sm text-charcoal/60">Modules will be published before cohort start.</p>}
            </div>
          </div>

          <div className="card-sharp p-6">
            <h2 className="font-heading text-xl font-bold">Graded Assignments ({assignments.length})</h2>
            <div className="mt-4 space-y-3">
              {assignments.map((a) => (
                <div key={a.id} className="flex items-center justify-between border border-charcoal/10 p-4 dark:border-charcoal-border">
                  <div>
                    <p className="text-sm font-bold">#{a.assignment_number}: {a.title}</p>
                    <p className="text-xs text-charcoal/70 dark:text-white/70">{a.description}</p>
                  </div>
                  <span className="shrink-0 text-xs font-bold text-maroon dark:text-gold">{a.max_marks} Marks</span>
                </div>
              ))}
              {assignments.length === 0 && <p className="text-sm text-charcoal/60">Assignments will be published with your cohort schedule.</p>}
            </div>
          </div>
        </div>

        <aside className="lg:col-span-4 space-y-6">
          <div className="card-sharp border-t-4 border-t-maroon p-6">
            <p className="text-xs font-bold uppercase tracking-widest text-charcoal/60 dark:text-white/60">Enrollment Fee</p>
            <p className="mt-1 font-heading text-3xl font-bold text-maroon dark:text-gold">
              {formatCurrencyINR(track.enrollment_price_paise, track.currency)}
            </p>
            <dl className="mt-5 space-y-2.5 border-t border-charcoal/10 pt-4 text-xs dark:border-charcoal-border">
              <div className="flex justify-between"><dt>Duration</dt><dd className="font-semibold">{track.duration_label}</dd></div>
              <div className="flex justify-between"><dt>Start Date</dt><dd className="font-semibold">{formatDateIST(track.start_date)}</dd></div>
              <div className="flex justify-between"><dt>End Date</dt><dd className="font-semibold">{formatDateIST(track.end_date)}</dd></div>
              <div className="flex justify-between"><dt>Apply Deadline</dt><dd className="font-semibold">{formatDateIST(track.application_deadline)}</dd></div>
              {track.available_seats != null && (
                <div className="flex justify-between"><dt>Available Seats</dt><dd className="font-semibold">{track.available_seats}</dd></div>
              )}
            </dl>

            <div className="mt-4 border-t border-charcoal/10 pt-4 text-xs space-y-2 dark:border-charcoal-border">
              <p><strong>Eligibility:</strong> {track.eligibility}</p>
              <p><strong>Prerequisites:</strong> {track.prerequisites || 'None'}</p>
              <p><strong>Refund Policy:</strong> {track.refund_policy_summary}</p>
              <p><strong>Certification:</strong> Complete mandatory modules & assignments with ≥ 40% score.</p>
            </div>

            {error && <div className="mt-4"><ErrorBanner message={error} /></div>}
            {applyMsg && <div className="mt-4 border border-emerald-700/40 bg-emerald-700/10 p-3 text-xs text-emerald-800 dark:text-emerald-300">{applyMsg}</div>}

            {!user ? (
              <div className="mt-6 space-y-2">
                <Link to={`/student/login?redirect=${encodeURIComponent(`/internships/${track.slug}`)}`} className="btn-primary w-full text-xs uppercase tracking-wider">
                  Apply Now (Student Login)
                </Link>
                <Link to={`/student/register?redirect=${encodeURIComponent(`/internships/${track.slug}`)}`} className="btn-secondary w-full text-xs uppercase tracking-wider">
                  New Student? Register
                </Link>
              </div>
            ) : user.role === 'STUDENT' ? (
              <form onSubmit={handleApply} className="mt-6 space-y-3 border-t border-charcoal/10 pt-4 dark:border-charcoal-border">
                <textarea
                  rows={3}
                  placeholder="Brief statement of interest (optional)"
                  className="input-field"
                  value={sop}
                  onChange={(e) => setSop(e.target.value)}
                />
                <label className="flex items-start gap-2 text-xs">
                  <input type="checkbox" required checked={eligibleOk} onChange={(e) => setEligibleOk(e.target.checked)} className="mt-0.5" />
                  <span>I confirm I meet the eligibility criteria for this track.</span>
                </label>
                <label className="flex items-start gap-2 text-xs">
                  <input type="checkbox" required checked={termsOk} onChange={(e) => setTermsOk(e.target.checked)} className="mt-0.5" />
                  <span>
                    I accept the <Link to="/terms" className="underline text-maroon dark:text-gold">Terms</Link>,{' '}
                    <Link to="/privacy-policy" className="underline text-maroon dark:text-gold">Privacy Policy</Link>, and{' '}
                    <Link to="/refund-policy" className="underline text-maroon dark:text-gold">Refund Policy</Link>.
                  </span>
                </label>
                <ActionButton type="submit" loading={applying} loadingText="Submitting..." className="btn-primary w-full text-xs uppercase tracking-wider">
                  Submit Application
                </ActionButton>
              </form>
            ) : (
              <p className="mt-4 text-xs text-charcoal/60">Applications are restricted to Student accounts.</p>
            )}
          </div>
        </aside>
      </div>
    </div>
  );
}
