import React, { useEffect, useState } from 'react';
import { Download } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { useAuth } from '../../hooks/useAuth';
import {
  Assignment, AssignmentEvaluation, AssignmentSubmission,
  CourseModule, InternshipTrack, ScoreSummary, StudentProfile,
} from '../../types';
import { formatDateIST, formatDateTimeIST } from '../../utils/format';
import { ActionButton, EmptyPanel, ErrorBanner, LoadingPanel, StatusBadge } from '../../components/UI';
import { ModuleContentEditor } from '../../components/ModuleContentEditor';

interface AssignedTrackView {
  track: InternshipTrack;
  can_edit_content: boolean;
  student_count: number;
  pending_evaluations: number;
}

export function EvaluatorOverviewPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks').then((d) => setTracks(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;

  const totalStudents = tracks.reduce((s, t) => s + t.student_count, 0);
  const pendingEvals = tracks.reduce((s, t) => s + t.pending_evaluations, 0);

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Evaluator Overview</h1>
      <div className="grid gap-4 sm:grid-cols-3">
        <div className="card-sharp p-5"><p className="text-xs uppercase font-bold text-charcoal/60 dark:text-white/60">Assigned Tracks</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{tracks.length}</p></div>
        <div className="card-sharp p-5"><p className="text-xs uppercase font-bold text-charcoal/60 dark:text-white/60">Assigned Students</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{totalStudents}</p></div>
        <div className="card-sharp p-5"><p className="text-xs uppercase font-bold text-charcoal/60 dark:text-white/60">Pending Evaluations</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{pendingEvals}</p></div>
      </div>

      {tracks.length === 0 ? (
        <EmptyPanel title="No tracks assigned yet" subtitle="An administrator must assign internship tracks to your evaluator account." />
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {tracks.map((tv) => (
            <div key={tv.track.id} className="card-sharp p-5 space-y-2">
              <div className="flex justify-between items-center">
                <h2 className="font-heading text-xl font-bold">{tv.track.title}</h2>
                <StatusBadge status={tv.can_edit_content ? 'CONTENT EDIT' : 'REVIEW ONLY'} />
              </div>
              <p className="text-xs text-charcoal/70 dark:text-white/70">Students: {tv.student_count} • Pending Submissions: {tv.pending_evaluations}</p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function EvaluatorTracksPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks').then((d) => setTracks(d || [])).finally(() => setLoading(false));
  }, []);
  if (loading) return <LoadingPanel />;
  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Assigned Tracks</h1>
      {tracks.length === 0 ? <EmptyPanel title="No assigned tracks" /> : (
        <div className="space-y-4">
          {tracks.map((tv) => (
            <div key={tv.track.id} className="card-sharp p-6">
              <div className="flex justify-between items-start">
                <div>
                  <p className="text-xs font-bold uppercase text-maroon dark:text-gold">{tv.track.domain}</p>
                  <h2 className="font-heading text-2xl font-bold">{tv.track.title}</h2>
                  <p className="mt-1 text-sm text-charcoal/75 dark:text-white/75">{tv.track.short_description}</p>
                </div>
                <StatusBadge status={tv.can_edit_content ? 'CAN EDIT CONTENT' : 'EVALUATE ONLY'} />
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function EvaluatorStudentsPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [trackId, setTrackId] = useState('');
  const [students, setStudents] = useState<Array<{ application: { id: string; student_email: string; status: string }; profile?: StudentProfile; progress?: ScoreSummary }>>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks')
      .then((d) => {
        setTracks(d || []);
        if (d && d.length > 0) setTrackId(d[0].track.id);
      })
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    if (!trackId) return;
    apiRequest<typeof students>(`/evaluator/tracks/${trackId}/students`).then((d) => setStudents(d || []));
  }, [trackId]);

  if (loading) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Track Students</h1>
        {tracks.length > 0 && (
          <select className="input-field max-w-xs" value={trackId} onChange={(e) => setTrackId(e.target.value)}>
            {tracks.map((tv) => <option key={tv.track.id} value={tv.track.id}>{tv.track.title}</option>)}
          </select>
        )}
      </div>
      {students.length === 0 ? <EmptyPanel title="No enrolled students in this track" /> : (
        <div className="card-sharp overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-charcoal/15 bg-neutral-bg text-xs uppercase dark:border-charcoal-border dark:bg-charcoal">
              <tr><th className="p-3">Student</th><th className="p-3">College</th><th className="p-3">Modules</th><th className="p-3">Score</th><th className="p-3">Tier</th></tr>
            </thead>
            <tbody className="divide-y divide-charcoal/10 dark:divide-charcoal-border">
              {students.map((st) => (
                <tr key={st.application.id}>
                  <td className="p-3 font-medium">{st.profile?.full_name || st.application.student_email}</td>
                  <td className="p-3 text-xs">{st.profile?.college || '—'}</td>
                  <td className="p-3 text-xs">{st.progress ? `${st.progress.completed_modules}/${st.progress.total_modules}` : '—'}</td>
                  <td className="p-3 font-semibold">{st.progress ? `${st.progress.final_percentage}%` : '—'}</td>
                  <td className="p-3">{st.progress && <StatusBadge status={st.progress.achievement_level} />}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

export function EvaluatorAssignmentsPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [trackId, setTrackId] = useState('');
  const [assignments, setAssignments] = useState<Assignment[]>([]);

  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks').then((d) => {
      setTracks(d || []);
      if (d && d.length > 0) setTrackId(d[0].track.id);
    });
  }, []);

  useEffect(() => {
    if (!trackId) return;
    apiRequest<Assignment[]>(`/evaluator/tracks/${trackId}/assignments`).then((d) => setAssignments(d || []));
  }, [trackId]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Assigned Track Assignments</h1>
        {tracks.length > 0 && (
          <select className="input-field max-w-xs" value={trackId} onChange={(e) => setTrackId(e.target.value)}>
            {tracks.map((tv) => <option key={tv.track.id} value={tv.track.id}>{tv.track.title}</option>)}
          </select>
        )}
      </div>
      <div className="space-y-4">
        {assignments.map((a) => (
          <div key={a.id} className="card-sharp p-5">
            <div className="flex justify-between">
              <h2 className="font-heading text-lg font-bold">#{a.assignment_number}: {a.title}</h2>
              <span className="text-xs font-bold text-maroon dark:text-gold">Max: {a.max_marks} | Pass: {a.passing_marks}</span>
            </div>
            <p className="mt-1 text-sm text-charcoal/75 dark:text-white/75">{a.instructions}</p>
            <p className="mt-2 text-xs text-charcoal/60 dark:text-white/60">Deadline: {formatDateIST(a.deadline)}</p>
          </div>
        ))}
        {assignments.length === 0 && <EmptyPanel title="No assignments configured" />}
      </div>
    </div>
  );
}

export function EvaluatorEvaluationsPage() {
  const [items, setItems] = useState<Array<{ submission: AssignmentSubmission; assignment: Assignment; evaluation?: AssignmentEvaluation }>>([]);
  const [loading, setLoading] = useState(true);
  const [marksMap, setMarksMap] = useState<Record<string, string>>({});
  const [fbMap, setFbMap] = useState<Record<string, string>>({});
  const [statusMap, setStatusMap] = useState<Record<string, string>>({});
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');
  const [gradingId, setGradingId] = useState<string | null>(null);

  async function load() {
    setLoading(true);
    try {
      const d = await apiRequest<typeof items>('/evaluator/submissions');
      setItems(d || []);
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    load();
  }, []);

  async function grade(subId: string) {
    if (gradingId) return;
    setErr('');
    setMsg('');
    setGradingId(subId);
    try {
      await apiRequest(`/evaluator/submissions/${subId}/evaluate`, {
        method: 'POST',
        body: JSON.stringify({
          marks_awarded: Number(marksMap[subId] || 0),
          feedback: fbMap[subId] || '',
          status: statusMap[subId] || 'EVALUATED',
        }),
      });
      setMsg('Evaluation recorded and student score recalculated.');
      await load();
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Evaluation failed');
    } finally {
      setGradingId(null);
    }
  }

  if (loading) return <LoadingPanel />;

  return (
    <div className="space-y-6">
      <h1 className="font-heading text-3xl font-bold">Submission Evaluations</h1>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm text-emerald-800 dark:text-emerald-300">{msg}</div>}
      {items.length === 0 ? <EmptyPanel title="No student submissions yet" /> : (
        <div className="space-y-4">
          {items.map(({ submission, assignment, evaluation }) => (
            <div key={submission.id} className="card-sharp p-6 space-y-4">
              <div className="flex flex-wrap justify-between gap-4">
                <div>
                  <p className="text-xs font-bold uppercase text-maroon dark:text-gold">{assignment?.title} (Max: {assignment?.max_marks})</p>
                  <h2 className="font-heading text-xl font-bold">{submission.student_name || submission.student_id} — v{submission.version}</h2>
                  <p className="text-xs text-charcoal/60 dark:text-white/60">Submitted {formatDateTimeIST(submission.submitted_at)}</p>
                </div>
                <StatusBadge status={submission.status} />
              </div>
              <p className="text-sm">{submission.description}</p>
              {submission.submission_url && (
                <a href={submission.submission_url} target="_blank" rel="noreferrer" className="text-xs underline text-maroon dark:text-gold">
                  {submission.submission_url}
                </a>
              )}
              {submission.files && submission.files.length > 0 && (
                <div className="flex flex-wrap gap-2">
                  {submission.files.map((f) => (
                    <a key={f.id} href={apiDownloadUrl(`/files/download?key=${encodeURIComponent(f.storage_key)}`)} className="btn-secondary px-3 py-1 text-xs">
                      <Download className="h-3.5 w-3.5" /> {f.original_filename}
                    </a>
                  ))}
                </div>
              )}
              {evaluation && (
                <p className="text-xs text-charcoal/70 dark:text-white/70">
                  Current Official Grade: <strong>{evaluation.marks_awarded}/{evaluation.max_marks_snapshot}</strong> — {evaluation.feedback}
                </p>
              )}
              <div className="grid gap-3 sm:grid-cols-3 border-t border-charcoal/10 pt-4 dark:border-charcoal-border">
                <input
                  type="number"
                  step="0.5"
                  min={0}
                  max={assignment?.max_marks || 100}
                  placeholder={`Marks (0-${assignment?.max_marks || 100})`}
                  className="input-field"
                  value={marksMap[submission.id] ?? ''}
                  onChange={(e) => setMarksMap({ ...marksMap, [submission.id]: e.target.value })}
                />
                <select className="input-field" value={statusMap[submission.id] || 'EVALUATED'} onChange={(e) => setStatusMap({ ...statusMap, [submission.id]: e.target.value })}>
                  <option value="EVALUATED">EVALUATED</option>
                  <option value="APPROVED">APPROVED</option>
                  <option value="RESUBMISSION_REQUIRED">RESUBMISSION REQUIRED</option>
                </select>
                <ActionButton
                  type="button"
                  loading={gradingId === submission.id}
                  loadingText="Submitting..."
                  onClick={() => grade(submission.id)}
                  className="btn-primary text-xs uppercase"
                >
                  Submit Evaluation
                </ActionButton>
              </div>
              <textarea
                rows={2}
                placeholder="Written feedback for the student..."
                className="input-field"
                value={fbMap[submission.id] ?? ''}
                onChange={(e) => setFbMap({ ...fbMap, [submission.id]: e.target.value })}
              />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export function EvaluatorContentPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [trackId, setTrackId] = useState('');
  const [modules, setModules] = useState<CourseModule[]>([]);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [title, setTitle] = useState('');
  const [desc, setDesc] = useState('');
  const [contentHtml, setContentHtml] = useState('');
  const [err, setErr] = useState('');
  const [msg, setMsg] = useState('');
  const [savingMod, setSavingMod] = useState(false);

  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks').then((d) => {
      setTracks(d || []);
      if (d && d.length > 0) setTrackId(d[0].track.id);
    });
  }, []);

  async function loadMods(tid: string) {
    if (!tid) return;
    const d = await apiRequest<CourseModule[]>(`/evaluator/tracks/${tid}/modules`);
    setModules(d || []);
  }
  useEffect(() => {
    loadMods(trackId);
  }, [trackId]);

  const currentTrack = tracks.find((t) => t.track.id === trackId);

  async function saveMod(e: React.FormEvent) {
    e.preventDefault();
    if (savingMod) return;
    setErr('');
    setMsg('');
    setSavingMod(true);
    try {
      if (editingId) {
        await apiRequest(`/evaluator/modules/${editingId}`, {
          method: 'PATCH',
          body: JSON.stringify({ title, description: desc, content_html: contentHtml, change_summary: 'Evaluator updated HTML content' }),
        });
        setMsg('Module updated.');
      } else {
        await apiRequest(`/evaluator/tracks/${trackId}/modules`, {
          method: 'POST',
          body: JSON.stringify({ title, description: desc, content_html: contentHtml, display_order: modules.length + 1, is_required: true, estimated_minutes: 60 }),
        });
        setMsg('Module added.');
      }
      setEditingId(null);
      setTitle('');
      setDesc('');
      setContentHtml('');
      loadMods(trackId);
    } catch (error) {
      setErr(error instanceof Error ? error.message : 'Unable to save module');
    } finally {
      setSavingMod(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Course Content Management</h1>
        {tracks.length > 0 && (
          <select className="input-field max-w-xs" value={trackId} onChange={(e) => { setTrackId(e.target.value); setEditingId(null); }}>
            {tracks.map((tv) => <option key={tv.track.id} value={tv.track.id}>{tv.track.title}</option>)}
          </select>
        )}
      </div>
      {err && <ErrorBanner message={err} />}
      {msg && <div className="border border-emerald-700/40 bg-emerald-700/10 p-3 text-sm">{msg}</div>}
      {currentTrack && !currentTrack.can_edit_content && (
        <div className="border border-amber-600/30 bg-amber-500/10 p-4 text-xs">
          Read-only: Administrator has not granted content-editing permission for this track.
        </div>
      )}
      {currentTrack?.can_edit_content && (
        <form onSubmit={saveMod} className="card-sharp p-6 space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="font-heading text-lg font-bold">{editingId ? 'Edit Module Content' : 'Add Course Module'}</h2>
            {editingId && (
              <button type="button" onClick={() => { setEditingId(null); setTitle(''); setDesc(''); setContentHtml(''); }} className="btn-secondary px-3 py-1 text-xs">
                Cancel
              </button>
            )}
          </div>
          <input required placeholder="Module title" className="input-field" value={title} onChange={(e) => setTitle(e.target.value)} />
          <textarea required rows={2} placeholder="Module summary" className="input-field" value={desc} onChange={(e) => setDesc(e.target.value)} />
          <ModuleContentEditor value={contentHtml} onChange={setContentHtml} />
          <ActionButton
            type="submit"
            loading={savingMod}
            loadingText={editingId ? 'Saving...' : 'Adding...'}
            className="btn-primary text-xs uppercase"
          >
            {editingId ? 'Save Module Content' : 'Add Module'}
          </ActionButton>
        </form>
      )}
      <div className="space-y-3">
        {modules.map((m) => (
          <div key={m.id} className="card-sharp p-4 flex flex-wrap items-center justify-between gap-3">
            <div>
              <p className="font-heading text-lg font-bold">{m.title} (v{m.version})</p>
              <p className="text-sm text-charcoal/75 dark:text-white/75">{m.description}</p>
            </div>
            {currentTrack?.can_edit_content && (
              <button
                type="button"
                onClick={() => { setEditingId(m.id); setTitle(m.title); setDesc(m.description); setContentHtml(m.content_html || ''); }}
                className="btn-secondary px-3 py-1 text-xs"
              >
                Edit Content
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

export function EvaluatorAnalyticsPage() {
  const [tracks, setTracks] = useState<AssignedTrackView[]>([]);
  const [trackId, setTrackId] = useState('');
  const [stats, setStats] = useState<{
    enrolled_students: number;
    pending_evaluations: number;
    average_score_pct: number;
    module_completion_pct: number;
    grade_distribution: Record<string, number>;
    students_needing_review?: string[];
  } | null>(null);

  useEffect(() => {
    apiRequest<AssignedTrackView[]>('/evaluator/tracks').then((d) => {
      setTracks(d || []);
      if (d && d.length > 0) setTrackId(d[0].track.id);
    });
  }, []);

  useEffect(() => {
    if (!trackId) return;
    apiRequest<typeof stats>(`/evaluator/tracks/${trackId}/analytics`).then(setStats);
  }, [trackId]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-heading text-3xl font-bold">Track Analytics</h1>
        {tracks.length > 0 && (
          <select className="input-field max-w-xs" value={trackId} onChange={(e) => setTrackId(e.target.value)}>
            {tracks.map((tv) => <option key={tv.track.id} value={tv.track.id}>{tv.track.title}</option>)}
          </select>
        )}
      </div>
      {stats ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="card-sharp p-5"><p className="text-xs uppercase font-bold">Enrolled</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{stats.enrolled_students}</p></div>
          <div className="card-sharp p-5"><p className="text-xs uppercase font-bold">Pending Evals</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{stats.pending_evaluations}</p></div>
          <div className="card-sharp p-5"><p className="text-xs uppercase font-bold">Avg Score</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{stats.average_score_pct.toFixed(1)}%</p></div>
          <div className="card-sharp p-5"><p className="text-xs uppercase font-bold">Module Completion</p><p className="mt-2 font-heading text-3xl font-bold text-maroon dark:text-gold">{stats.module_completion_pct.toFixed(1)}%</p></div>
        </div>
      ) : (
        <EmptyPanel title="No analytics available" />
      )}
    </div>
  );
}

export function EvaluatorProfilePage() {
  const { user, displayName, logoutAll } = useAuth();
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

  return (
    <div className="max-w-xl space-y-6">
      <h1 className="font-heading text-3xl font-bold">Officer Profile</h1>
      <div className="card-sharp p-6 space-y-2 text-sm">
        <p><strong>Name:</strong> {displayName}</p>
        <p><strong>Email:</strong> {user?.email}</p>
        <p><strong>Role:</strong> {user?.role}</p>
        <p><strong>Status:</strong> {user?.account_status}</p>
      </div>
      <ActionButton type="button" loading={loggingOut} loadingText="Logging out..." onClick={handleLogoutAll} className="btn-secondary text-xs uppercase">
        Log Out All Devices
      </ActionButton>
    </div>
  );
}
