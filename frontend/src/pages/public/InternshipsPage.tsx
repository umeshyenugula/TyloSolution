import React, { useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { Search } from 'lucide-react';
import { apiRequest } from '../../services/api';
import { InternshipTrack } from '../../types';
import { formatCurrencyINR, formatDateIST } from '../../utils/format';
import { EmptyPanel, ErrorBanner, LoadingPanel } from '../../components/UI';
import { RevealSection } from '../../components/MotionPrimitives';

export function InternshipsPage() {
  const [searchParams] = useSearchParams();
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [search, setSearch] = useState(searchParams.get('search') || '');
  const [domain, setDomain] = useState('');
  const [availability, setAvailability] = useState('');
  const [maxWeeks, setMaxWeeks] = useState('');
  const [maxPrice, setMaxPrice] = useState('');

  async function fetchTracks(overrideSearch?: string) {
    setLoading(true);
    setError('');
    try {
      const q = overrideSearch !== undefined ? overrideSearch : search;
      const params = new URLSearchParams();
      if (q) params.set('search', q);
      if (domain) params.set('domain', domain);
      if (availability) params.set('availability', availability);
      if (maxWeeks) params.set('max_weeks', maxWeeks);
      if (maxPrice) params.set('max_price', String(Number(maxPrice) * 100));
      const data = await apiRequest<InternshipTrack[]>(`/internships?${params.toString()}`);
      setTracks(data || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load internship tracks');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    const q = searchParams.get('search') || '';
    if (q !== search) setSearch(q);
    fetchTracks(q);
  }, [searchParams, domain, availability, maxWeeks, maxPrice]);

  return (
    <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
      <div className="border-b border-black/15 pb-6 dark:border-white/15 hero-rise">
        <p className="eyebrow-mono"><span className="normal-case">TyloSolution</span> Programmes</p>
        <h1 className="mt-2 font-heading text-4xl sm:text-5xl font-medium tracking-[-0.03em]">Internship Tracks</h1>
        <p className="mt-2 text-sm sm:text-base text-black/65 dark:text-white/70">
          Explore structured industry-aligned tracks with evaluated assignments and verified achievement certification.
        </p>
      </div>

      {/* Filters */}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          fetchTracks();
        }}
        className="mt-6 grid gap-3 card-sharp p-4 sm:grid-cols-2 lg:grid-cols-6"
      >
        <div className="lg:col-span-2 relative">
          <Search className="absolute left-3 top-3 h-4 w-4 text-charcoal/40 dark:text-white/40" />
          <input
            placeholder="Search tracks or topics..."
            className="input-field pl-9"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <select className="input-field" value={domain} onChange={(e) => setDomain(e.target.value)}>
          <option value="">All Domains</option>
          <option value="Software Engineering">Software Engineering</option>
          <option value="Cloud & Infrastructure">Cloud & Infrastructure</option>
          <option value="Data & Analytics">Data & Analytics</option>
        </select>
        <select className="input-field" value={maxWeeks} onChange={(e) => setMaxWeeks(e.target.value)}>
          <option value="">Any Duration</option>
          <option value="6">Up to 6 Weeks</option>
          <option value="8">Up to 8 Weeks</option>
          <option value="12">Up to 12 Weeks</option>
        </select>
        <select className="input-field" value={maxPrice} onChange={(e) => setMaxPrice(e.target.value)}>
          <option value="">Any Fee</option>
          <option value="2500">Up to ₹2,500</option>
          <option value="3500">Up to ₹3,500</option>
          <option value="5000">Up to ₹5,000</option>
        </select>
        <div className="flex gap-2">
          <select className="input-field" value={availability} onChange={(e) => setAvailability(e.target.value)}>
            <option value="">All Status</option>
            <option value="open">Open Now</option>
          </select>
          <button type="submit" className="btn-primary shrink-0 px-4">Go</button>
        </div>
      </form>

      <div className="mt-8">
        {error && <ErrorBanner message={error} />}
        {loading ? (
          <LoadingPanel label="Fetching published internship tracks..." />
        ) : tracks.length === 0 ? (
          <EmptyPanel title="No matching internship tracks" subtitle="Try adjusting your search or filter criteria." />
        ) : (
          <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            {tracks.map((tr, idx) => (
              <RevealSection key={tr.id} delayMs={idx * 70}>
              <article className="card-sharp flex h-full flex-col justify-between p-6 hover:-translate-y-1 hover:shadow-[0_14px_34px_rgba(0,0,0,0.06)]">
                <div>
                  <div className="flex items-center justify-between gap-2">
                    <span className="eyebrow-mono">{tr.domain}</span>
                    <span className="font-mono text-[10px] uppercase tracking-wider text-[#2B2927]/55 dark:text-white/55">{tr.duration_label}</span>
                  </div>
                  <h2 className="mt-3 font-heading text-2xl font-medium tracking-[-0.025em]">{tr.title}</h2>
                  <p className="mt-2 text-sm text-black/65 dark:text-white/70">{tr.short_description}</p>
                  {tr.topics && tr.topics.length > 0 && (
                    <div className="mt-4 flex flex-wrap gap-1.5">
                      {tr.topics.slice(0, 3).map((tp) => (
                        <span key={tp.id} className="rounded-[4px] border border-black/15 px-2 py-0.5 font-mono text-[10px] dark:border-white/15">
                          {tp.title}
                        </span>
                      ))}
                    </div>
                  )}
                  <dl className="mt-5 grid grid-cols-2 gap-2 border-t border-black/10 pt-4 text-xs dark:border-white/10">
                    <div><dt className="font-mono text-[10px] uppercase text-black/50 dark:text-white/50">Duration</dt><dd className="mt-0.5 font-semibold">{tr.duration_label}</dd></div>
                    <div><dt className="font-mono text-[10px] uppercase text-black/50 dark:text-white/50">Fee</dt><dd className="mt-0.5 font-semibold">{formatCurrencyINR(tr.enrollment_price_paise, tr.currency)}</dd></div>
                    <div><dt className="font-mono text-[10px] uppercase text-black/50 dark:text-white/50">Start Date</dt><dd className="mt-0.5 font-semibold">{formatDateIST(tr.start_date)}</dd></div>
                    <div><dt className="font-mono text-[10px] uppercase text-black/50 dark:text-white/50">Deadline</dt><dd className="mt-0.5 font-semibold">{formatDateIST(tr.application_deadline)}</dd></div>
                  </dl>
                  <p className="mt-3 text-xs text-black/65 dark:text-white/65"><strong>Eligibility:</strong> {tr.eligibility}</p>
                </div>
                <Link to={`/internships/${tr.slug}`} className="btn-primary mt-6 w-full">
                  View Details
                </Link>
              </article>
              </RevealSection>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
