import React, { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Award, Download, Search, ShieldAlert, ShieldCheck, XCircle } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { PublicCertificateView } from '../../types';
import { formatDateIST } from '../../utils/format';
import { StatusBadge } from '../../components/UI';

export function VerifyCertificatePage() {
  const { cid: routeCid } = useParams<{ cid?: string }>();
  const navigate = useNavigate();
  const [cidInput, setCidInput] = useState(routeCid || '');
  const [result, setResult] = useState<PublicCertificateView | null>(null);
  const [loading, setLoading] = useState(false);

  async function runLookup(targetCid: string) {
    const clean = targetCid.trim().toUpperCase();
    if (!clean) return;
    setLoading(true);
    try {
      const data = await apiRequest<PublicCertificateView>(`/verify/${encodeURIComponent(clean)}`);
      setResult(data);
    } catch {
      setResult({
        cid: clean,
        status: 'NOT_FOUND',
        issuer: 'TyloSolution',
        verification_reference: 'NOT_FOUND',
      });
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (routeCid) {
      setCidInput(routeCid);
      runLookup(routeCid);
    }
  }, [routeCid]);

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    const clean = cidInput.trim().toUpperCase();
    if (!clean) return;
    navigate(`/verify/${encodeURIComponent(clean)}`);
  }

  return (
    <div className="mx-auto max-w-3xl px-4 py-16 sm:px-6 lg:px-8">
      <div className="text-center hero-rise">
        <p className="eyebrow-mono">Public Credential Verification</p>
        <h1 className="mt-2 font-heading text-4xl sm:text-5xl font-medium tracking-[-0.03em]">Verify a TyloSolution Certificate</h1>
        <p className="mt-3 text-sm sm:text-base text-black/65 dark:text-white/70">
          Enter the unique Certificate Identification Number (e.g., <code className="font-mono font-semibold">TYLO-2026-XXXXXXXX</code>)
          or scan the QR code on any issued credential. No login is required.
        </p>
      </div>

      <form onSubmit={handleSubmit} className="mt-8 flex flex-col gap-3 sm:flex-row">
        <div className="relative flex-1">
          <Search className="absolute left-3.5 top-3.5 h-4 w-4 text-charcoal/40 dark:text-white/40" />
          <input
            type="text"
            required
            placeholder="Enter Certificate ID (e.g. TYLO-2026-AB12CD34)"
            className="input-field pl-10 uppercase font-mono"
            value={cidInput}
            onChange={(e) => setCidInput(e.target.value)}
          />
        </div>
        <button type="submit" disabled={loading} className="btn-primary px-8">
          {loading ? 'Verifying...' : 'Verify CID'}
        </button>
      </form>

      {result && (
        <div className="mt-8 card-sharp border-t-4 border-t-maroon p-8">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b border-charcoal/10 pb-5 dark:border-charcoal-border">
            <div className="flex items-center gap-3">
              {result.status === 'VALID' && <ShieldCheck className="h-8 w-8 text-emerald-700 dark:text-emerald-400" />}
              {result.status === 'REVOKED' && <ShieldAlert className="h-8 w-8 text-red-700 dark:text-red-400" />}
              {result.status === 'NOT_FOUND' && <XCircle className="h-8 w-8 text-red-700 dark:text-red-400" />}
              {result.status === 'SUPERSEDED' && <Award className="h-8 w-8 text-amber-600" />}
              <div>
                <p className="text-xs font-bold uppercase tracking-widest text-charcoal/60 dark:text-white/60">Authenticity Status</p>
                <p className="font-mono text-lg font-bold">{result.cid}</p>
              </div>
            </div>
            <StatusBadge status={result.status} />
          </div>

          {result.status === 'NOT_FOUND' ? (
            <p className="mt-6 text-sm text-charcoal/75 dark:text-white/75">
              No certificate matches <strong>{result.cid}</strong>. Please verify the Certificate ID and try again.
            </p>
          ) : (
            <div className="mt-6 space-y-6">
              {result.status === 'REVOKED' && (
                <div className="border border-red-700/40 bg-red-700/10 p-4 text-sm text-red-800 dark:text-red-300">
                  <strong>This certificate has been REVOKED.</strong>
                  {result.revocation_reason && <p className="mt-1">Reason: {result.revocation_reason}</p>}
                  {result.revoked_at && <p className="mt-1 text-xs">Revoked On: {formatDateIST(result.revoked_at)}</p>}
                </div>
              )}

              <div className="border border-gold/60 bg-neutral-bg p-6 text-center dark:bg-charcoal">
                <p className="text-[11px] font-bold uppercase tracking-[0.2em] text-charcoal/60 dark:text-white/60">Awarded To</p>
                <p className="mt-1 font-certificate text-5xl text-maroon dark:text-gold-muted">{result.student_name}</p>
                <p className="mt-3 text-xs uppercase tracking-wider text-charcoal/60 dark:text-white/60">Internship Track</p>
                <p className="mt-1 font-certificate text-3xl text-charcoal dark:text-white">{result.track_title}</p>
              </div>

              <dl className="grid gap-4 sm:grid-cols-2 text-sm">
                <div className="border border-charcoal/10 p-3.5 dark:border-charcoal-border">
                  <dt className="text-xs uppercase tracking-wider text-charcoal/60 dark:text-white/60">Achievement Level</dt>
                  <dd className="mt-1 font-bold text-maroon dark:text-gold">{result.achievement_level}</dd>
                </div>
                <div className="border border-charcoal/10 p-3.5 dark:border-charcoal-border">
                  <dt className="text-xs uppercase tracking-wider text-charcoal/60 dark:text-white/60">Issue Date</dt>
                  <dd className="mt-1 font-semibold">{formatDateIST(result.issue_date)}</dd>
                </div>
                <div className="border border-charcoal/10 p-3.5 dark:border-charcoal-border">
                  <dt className="text-xs uppercase tracking-wider text-charcoal/60 dark:text-white/60">Certificate Issuer</dt>
                  <dd className="mt-1 font-semibold">{result.issuer}</dd>
                </div>
                <div className="border border-charcoal/10 p-3.5 dark:border-charcoal-border">
                  <dt className="text-xs uppercase tracking-wider text-charcoal/60 dark:text-white/60">Verification Reference</dt>
                  <dd className="mt-1 font-mono text-xs">{result.verification_reference}</dd>
                </div>
              </dl>

              <div className="flex justify-end">
                <a
                  href={apiDownloadUrl(`/verify/${encodeURIComponent(result.cid)}/pdf`)}
                  target="_blank"
                  rel="noreferrer"
                  className="btn-secondary text-xs uppercase tracking-wider"
                >
                  <Download className="h-4 w-4" /> View Official Verification PDF
                </a>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
