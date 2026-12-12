import React, { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Award, Download, Search, ShieldAlert, ShieldCheck, XCircle } from 'lucide-react';
import { apiDownloadUrl, apiRequest } from '../../services/api';
import { PublicCertificateView } from '../../types';
import { formatDateIST } from '../../utils/format';
import { ActionButton, StatusBadge } from '../../components/UI';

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
        <ActionButton type="submit" loading={loading} loadingText="Verifying..." className="btn-primary px-8">
          Verify CID
        </ActionButton>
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

              {/* Portrait Ivory Parchment Certificate Preview matching official PDF layout */}
              <div className="mx-auto max-w-md border border-[#B8B4AC] bg-[#FAF8F3] p-3 text-center text-[#1F1E1C] shadow-sm">
                <div className="relative border border-[#B8B4AC]/80 px-6 py-9">
                  {/* Minimalist corner ornament markers */}
                  <span className="pointer-events-none absolute left-1.5 top-1.5 h-3 w-3 border-l border-t border-[#9D988E]" />
                  <span className="pointer-events-none absolute right-1.5 top-1.5 h-3 w-3 border-r border-t border-[#9D988E]" />
                  <span className="pointer-events-none absolute bottom-1.5 left-1.5 h-3 w-3 border-b border-l border-[#9D988E]" />
                  <span className="pointer-events-none absolute bottom-1.5 right-1.5 h-3 w-3 border-b border-r border-[#9D988E]" />

                  <p className="font-sans text-xs tracking-[0.14em] text-[#3F3D39]">TyloSolution</p>
                  <p className="mt-3 font-serif text-3xl leading-tight tracking-tight text-[#1F1E1C]">
                    Internship Completion
                    <br />
                    Certificate
                  </p>

                  <p className="mt-6 text-xs text-[#57534E]">Proudly presented to</p>
                  <p className="mt-2 font-serif text-4xl tracking-tight text-[#1A1917]">{result.student_name}</p>
                  <div className="mx-auto mt-2.5 w-3/4 border-b border-dotted border-[#B8B4AC]" />

                  <p className="mt-5 text-xs leading-relaxed text-[#44403C]">
                    For successfully completing the structured internship in{' '}
                    <strong className="font-semibold text-[#1F1E1C]">{result.track_title}</strong> at TyloSolution,
                    achieving <strong className="font-semibold text-[#1F1E1C]">{result.achievement_level}</strong> standing.
                  </p>

                  {result.duration && (
                    <p className="mt-4 text-[11px] font-semibold text-[#2B2927]">
                      Internship Duration: {result.duration}
                    </p>
                  )}

                  <div className="mt-8 grid grid-cols-2 gap-4 pt-3 text-[11px] text-[#44403C]">
                    <div>
                      <p className="font-semibold text-[#1F1E1C]">Director of Programmes</p>
                      <div className="my-1.5 border-b border-dotted border-[#B8B4AC]" />
                      <p className="text-[10px]">TyloSolution Board</p>
                    </div>
                    <div>
                      <p className="font-mono text-[10px] font-semibold text-[#1F1E1C]">Serial {result.cid}</p>
                      <div className="my-1.5 border-b border-dotted border-[#B8B4AC]" />
                      <p className="text-[10px]">Certified {formatDateIST(result.issue_date)}</p>
                    </div>
                  </div>
                </div>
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
