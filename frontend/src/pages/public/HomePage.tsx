import React, { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  ArrowRight,
  ArrowUpRight,
  Award,
  BookOpen,
  CheckCircle2,
  ChevronDown,
  FileCheck2,
  GraduationCap,
  Layers,
  Search,
  ShieldCheck,
  Sparkles,
  Users,
} from 'lucide-react';
import { apiRequest } from '../../services/api';
import { CMSContent, InternshipTrack } from '../../types';
import { formatCurrencyINR, formatDateIST } from '../../utils/format';
import { AmbientCanvas } from '../../components/AmbientCanvas';
import { RevealSection } from '../../components/MotionPrimitives';
import { ActionButton, ErrorBanner } from '../../components/UI';

const VALUE_PILLARS = [
  {
    idx: '01',
    title: 'Structured Practical Curriculum',
    desc: 'Prerequisite-gated HTML learning modules with real-world documentation, objectives, and server-verified completion milestones.',
    icon: BookOpen,
  },
  {
    idx: '02',
    title: 'Dedicated Officer Evaluation',
    desc: 'Track-isolated evaluators review your submitted deliverables against transparent rubrics and provide actionable written feedback.',
    icon: FileCheck2,
  },
  {
    idx: '03',
    title: 'Official Offer & Receipts',
    desc: 'Admissions acceptance issues a dynamic PDF Internship Offer Letter alongside Razorpay-verified payment receipts.',
    icon: Layers,
  },
  {
    idx: '04',
    title: 'QR & CID Merit Registry',
    desc: 'Cumulative scores earn Diamond, Gold, Silver, or Bronze achievement credentials anchored by a unique TYLO Certificate ID.',
    icon: ShieldCheck,
  },
];

const HOW_IT_WORKS = [
  {
    step: 'Step 01',
    title: 'Register & Verify Account',
    desc: 'Create your student profile with academic details, accept consent policies, and verify your email.',
  },
  {
    step: 'Step 02',
    title: 'Apply & Pay via Razorpay',
    desc: 'Select an open internship cohort, review refund terms, and complete secure Razorpay checkout.',
  },
  {
    step: 'Step 03',
    title: 'Learn & Submit Work',
    desc: 'Unlock modules sequentially, complete practical assignments, and track evaluator marks in real time.',
  },
  {
    step: 'Step 04',
    title: 'Earn Verified Certificate',
    desc: 'Meet completion and passing thresholds to receive a QR-coded PDF certificate verifiable publicly.',
  },
];

const AUDIENCE_GROUPS = [
  {
    tag: 'College Students',
    title: 'Undergraduate & Postgrad Learners',
    desc: 'Bridge classroom theory with evaluated project deliverables and official internship documentation.',
  },
  {
    tag: 'Aspiring Engineers',
    title: 'Technical Builders & Developers',
    desc: 'Follow structured engineering tracks with versioned submissions, resubmission feedback, and rubric scoring.',
  },
  {
    tag: 'Career Switchers',
    title: 'Domain Upskillers',
    desc: 'Transition into software, data, or product tracks with verifiable proof of work rather than passive videos.',
  },
  {
    tag: 'Recruiters & Institutions',
    title: 'Independent Verifiers',
    desc: 'Validate any candidate credential in seconds using its unique TYLO-2026 CID or embedded QR code.',
  },
];

const DEFAULT_FAQS = [
  {
    question: 'What happens after I apply and pay for an internship track?',
    answer:
      'Your Razorpay transaction is verified server-side and recorded immediately. An admissions administrator then reviews your application and issues your downloadable PDF Offer Letter upon acceptance.',
  },
  {
    question: 'Are certificates awarded automatically just for enrolling?',
    answer:
      'No. Certificates are strictly merit-based. You must complete all mandatory modules, submit all required assignments, pass evaluator grading, and meet the passing threshold (Bronze 40%+ through Diamond 90%+).',
  },
  {
    question: 'How does TyloSolution differ from ordinary video courses?',
    answer:
      'Every submission is reviewed by a track-assigned evaluator with rubric marks and written feedback. Your final achievement tier and QR-verified Certificate ID are tied directly to those official records.',
  },
  {
    question: 'Can I manage this alongside college classes or a full-time schedule?',
    answer:
      'Yes. Modules are self-paced within your cohort window, and you can track your module progress, assignment deadlines, and evaluation scores directly from your Student Dashboard.',
  },
  {
    question: 'How can employers verify my TyloSolution certificate?',
    answer:
      'Every issued PDF certificate carries a unique non-sequential CID (for example, TYLO-2026-XXXXXXXX) and a QR code linking directly to the public verification portal at /verify.',
  },
];

export function HomePage() {
  const navigate = useNavigate();
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [tracksLoaded, setTracksLoaded] = useState(false);
  const [selectedDomain, setSelectedDomain] = useState<string>('ALL');
  const [announcement, setAnnouncement] = useState<{ enabled?: boolean; badge?: string; text?: string } | null>(null);
  const [faqs, setFaqs] = useState<Array<{ question: string; answer: string }>>(DEFAULT_FAQS);
  const [activeFaq, setActiveFaq] = useState<number>(0);
  const [heroQuery, setHeroQuery] = useState('');
  const [contact, setContact] = useState({ full_name: '', email: '', phone: '', subject: '', message: '' });
  const [contactStatus, setContactStatus] = useState<{ type: 'ok' | 'err'; msg: string } | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    apiRequest<InternshipTrack[]>('/internships?availability=open')
      .then((d) => setTracks(d || []))
      .catch(() => {})
      .finally(() => setTracksLoaded(true));

    apiRequest<CMSContent[]>('/public/cms')
      .then((items) => {
        for (const item of items || []) {
          if (item.section_key === 'announcement_banner') {
            setAnnouncement(item.content as { enabled?: boolean; badge?: string; text?: string });
          }
          if (
            item.section_key === 'faqs' &&
            Array.isArray((item.content as { items?: unknown[] }).items) &&
            (item.content as { items: unknown[] }).items.length > 0
          ) {
            setFaqs((item.content as { items: Array<{ question: string; answer: string }> }).items);
          }
        }
      })
      .catch(() => {});
  }, []);

  const domains = useMemo(() => {
    const uniq = Array.from(new Set(tracks.map((t) => t.domain).filter(Boolean)));
    return ['ALL', ...uniq];
  }, [tracks]);

  const visibleTracks = useMemo(() => {
    if (selectedDomain === 'ALL') return tracks;
    return tracks.filter((t) => t.domain === selectedDomain);
  }, [tracks, selectedDomain]);

  function handleHeroSearch(e: React.FormEvent) {
    e.preventDefault();
    const q = heroQuery.trim();
    if (!q) {
      navigate('/internships');
      return;
    }
    if (q.toUpperCase().startsWith('TYLO-')) {
      navigate(`/verify/${encodeURIComponent(q.toUpperCase())}`);
      return;
    }
    navigate(`/internships?search=${encodeURIComponent(q)}`);
  }

  async function submitEnquiry(e: React.FormEvent) {
    e.preventDefault();
    if (submitting) return;
    setSubmitting(true);
    setContactStatus(null);
    try {
      await apiRequest('/public/contact', { method: 'POST', body: JSON.stringify(contact) });
      setContactStatus({ type: 'ok', msg: 'Your enquiry has been received by our admissions team.' });
      setContact({ full_name: '', email: '', phone: '', subject: '', message: '' });
    } catch (err) {
      setContactStatus({ type: 'err', msg: err instanceof Error ? err.message : 'Unable to send enquiry.' });
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div id="top" className="w-full overflow-x-hidden">
      {/* Live CMS Announcement Strip */}
      {announcement?.enabled && announcement.text && (
        <div className="mx-auto mt-2 max-w-7xl px-3 sm:px-6 lg:px-8">
          <div className="flex flex-wrap items-center justify-center gap-2 rounded-[10px] border border-[#762B42]/20 bg-[#FCFBF4]/90 px-4 py-2 text-center text-xs backdrop-blur-sm dark:border-white/10 dark:bg-[#1D1C19]/90">
            <span className="rounded-full bg-[#762B42] px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.1em] text-white">
              {announcement.badge || 'Admissions Open'}
            </span>
            <span className="text-[#2B2927]/85 dark:text-[#F2EFE5]/85">{announcement.text}</span>
          </div>
        </div>
      )}

      {/* 1. Split Hero Section (iDigitalPreneur Conversion Structure + TyloSolution Editorial Theme) */}
      <section className="relative overflow-hidden pt-8 pb-14 sm:pt-14 sm:pb-20 lg:pt-20 lg:pb-24">
        <AmbientCanvas />
        <div className="relative z-10 mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="grid items-center gap-10 lg:grid-cols-12">
            {/* Left Hero Column */}
            <div className="lg:col-span-7 hero-rise">
              <div className="inline-flex items-center gap-2 rounded-full border border-[#762B42]/25 bg-[#FCFBF4]/90 px-3.5 py-1 text-xs font-medium text-[#762B42] dark:border-[#D8849F]/30 dark:bg-[#1D1C19] dark:text-[#D8849F]">
                <Sparkles className="h-3.5 w-3.5" />
                <span>Building Skills. Creating Opportunities. Shaping the Future.</span>
              </div>

              <h1 className="mt-5 font-serif text-[clamp(2.35rem,5.4vw,4.6rem)] font-normal leading-[1.04] tracking-[-0.025em] text-[#2B2927] dark:text-[#F2EFE5]">
                Learn Industry Skills.
                <br />
                <span className="italic text-[#762B42] dark:text-[#D8849F]">Prove Every Deliverable.</span>
              </h1>

              <p className="mt-5 max-w-xl text-sm sm:text-base lg:text-lg leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
                TyloSolution is a structured internship ecosystem uniting prerequisite-gated learning modules,
                track-isolated officer evaluations, Razorpay-secured enrollment, and QR-verified merit credentials.
              </p>

              {/* Search Tracks or Verify CID Bar */}
              <form
                onSubmit={handleHeroSearch}
                className="mt-7 flex w-full max-w-xl items-center gap-2 rounded-[12px] border border-[#2B2927]/15 bg-[#FCFBF4] p-1.5 sm:p-2 shadow-[0_14px_38px_rgba(43,41,39,0.08)] dark:border-white/15 dark:bg-[#1D1C19]"
              >
                <Search className="ml-2 h-4 w-4 shrink-0 text-[#2B2927]/45 dark:text-white/45" />
                <input
                  type="text"
                  aria-label="Search internship tracks or Certificate ID"
                  placeholder="Search tracks or TYLO-2026-..."
                  className="w-full min-w-0 bg-transparent px-1.5 py-2 text-xs sm:text-sm text-[#2B2927] placeholder:text-[#2B2927]/45 focus:outline-none dark:text-[#F2EFE5] dark:placeholder:text-white/45"
                  value={heroQuery}
                  onChange={(e) => setHeroQuery(e.target.value)}
                />
                <button
                  type="submit"
                  className="inline-flex shrink-0 items-center gap-1.5 rounded-[8px] bg-[#762B42] px-3.5 py-2.5 text-xs sm:text-sm font-medium text-white transition hover:bg-[#5E2134]"
                >
                  <span>Search</span>
                  <ArrowRight className="h-3.5 w-3.5" />
                </button>
              </form>

              <div className="mt-6 flex flex-col sm:flex-row flex-wrap items-stretch sm:items-center gap-3">
                <Link to="/internships" className="btn-primary w-full sm:w-auto px-6 py-3">
                  Explore Internship Tracks
                </Link>
                <Link to="/student/register" className="btn-secondary w-full sm:w-auto px-6 py-3">
                  Create Student Account
                </Link>
                <Link
                  to="/verify"
                  className="inline-flex items-center justify-center gap-1.5 px-3 py-2 text-xs font-semibold uppercase tracking-wider text-[#762B42] hover:underline dark:text-[#D8849F]"
                >
                  <ShieldCheck className="h-4 w-4" /> Verify Certificate
                </Link>
              </div>
            </div>

            {/* Right Hero Package / Merit Snapshot Card */}
            <div className="lg:col-span-5">
              <div className="card-sharp border-t-4 border-t-[#762B42] p-6 sm:p-7 shadow-[0_24px_60px_rgba(43,41,39,0.1)]">
                <div className="flex items-center justify-between border-b border-[#2B2927]/10 pb-4 dark:border-white/10">
                  <div>
                    <p className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Platform Architecture</p>
                    <h2 className="mt-1 font-serif text-2xl text-[#2B2927] dark:text-[#F2EFE5]">
                      Merit-Tiered Certification
                    </h2>
                  </div>
                  <Award className="h-7 w-7 text-[#C6A46A]" />
                </div>

                <div className="mt-5 grid grid-cols-2 gap-3">
                  {[
                    { tier: 'Diamond', range: '90% – 100%', accent: 'border-[#762B42]/40 bg-[#762B42]/10 text-[#762B42] dark:text-[#D8849F]' },
                    { tier: 'Gold', range: '80% – 89.9%', accent: 'border-[#C6A46A]/50 bg-[#C6A46A]/15 text-[#7A5E2A] dark:text-[#E5C98E]' },
                    { tier: 'Silver', range: '65% – 79.9%', accent: 'border-[#2B2927]/20 bg-[#EBE7DA]/70 text-[#2B2927] dark:bg-white/10 dark:text-[#F2EFE5]' },
                    { tier: 'Bronze', range: '40% – 64.9%', accent: 'border-[#62644E]/30 bg-[#62644E]/10 text-[#4D4F3D] dark:text-[#A3A68B]' },
                  ].map((b) => (
                    <div key={b.tier} className={`rounded-[10px] border p-3.5 ${b.accent}`}>
                      <p className="font-mono text-[10px] uppercase tracking-[0.12em] opacity-80">Achievement Tier</p>
                      <p className="mt-1 font-serif text-xl font-normal">{b.tier}</p>
                      <p className="mt-0.5 font-mono text-xs">{b.range}</p>
                    </div>
                  ))}
                </div>

                <ul className="mt-5 space-y-2.5 border-t border-[#2B2927]/10 pt-4 text-xs text-[#2B2927]/80 dark:border-white/10 dark:text-[#F2EFE5]/80">
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-[#62644E] dark:text-[#A3A68B]" />
                    <span>Razorpay-verified enrollment &amp; dynamic PDF Offer Letter</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-[#62644E] dark:text-[#A3A68B]" />
                    <span>Track-isolated human evaluators with rubric feedback</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-[#62644E] dark:text-[#A3A68B]" />
                    <span>Instant public QR &amp; TYLO-CID credential verification</span>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* 2. Value Proposition Grid (Why TyloSolution) */}
      <section id="about" className="border-y border-[#2B2927]/10 bg-[#FCFBF4]/75 py-16 sm:py-20 dark:border-white/10 dark:bg-[#191815]">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <RevealSection className="max-w-2xl">
            <span className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Why TyloSolution</span>
            <h2 className="mt-2 font-serif text-3xl sm:text-5xl leading-[1.08] text-[#2B2927] dark:text-[#F2EFE5]">
              Bridging academic learning with verified industry execution.
            </h2>
          </RevealSection>

          <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {VALUE_PILLARS.map((item) => {
              const Icon = item.icon;
              return (
                <RevealSection key={item.idx} className="card-sharp p-6 flex flex-col justify-between hover:-translate-y-0.5">
                  <div>
                    <div className="flex items-center justify-between">
                      <span className="font-mono text-xs text-[#762B42] dark:text-[#D8849F]">{item.idx}</span>
                      <Icon className="h-5 w-5 text-[#62644E] dark:text-[#A3A68B]" />
                    </div>
                    <h3 className="mt-5 font-sans text-lg font-semibold text-[#2B2927] dark:text-[#F2EFE5]">
                      {item.title}
                    </h3>
                    <p className="mt-2.5 text-sm leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
                      {item.desc}
                    </p>
                  </div>
                </RevealSection>
              );
            })}
          </div>
        </div>
      </section>

      {/* 3. Open Internship Tracks / Packages with Domain Tabs */}
      <section id="programmes" className="mx-auto max-w-7xl px-4 py-16 sm:px-6 sm:py-24 lg:px-8">
        <RevealSection className="flex flex-wrap items-end justify-between gap-6">
          <div>
            <span className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Internship Packages &amp; Cohorts</span>
            <h2 className="mt-2 font-serif text-3xl sm:text-5xl text-[#2B2927] dark:text-[#F2EFE5]">
              Open Internship Tracks
            </h2>
          </div>
          <Link to="/internships" className="btn-secondary">
            <span>Browse Full Catalog</span>
            <ArrowRight className="h-4 w-4" />
          </Link>
        </RevealSection>

        {/* Domain Filter Tabs */}
        {domains.length > 1 && (
          <div className="mt-8 flex flex-wrap gap-2">
            {domains.map((dom) => (
              <button
                key={dom}
                type="button"
                onClick={() => setSelectedDomain(dom)}
                className={`rounded-full px-4 py-1.5 font-mono text-xs uppercase tracking-[0.08em] transition ${
                  selectedDomain === dom
                    ? 'bg-[#762B42] text-white'
                    : 'border border-[#2B2927]/15 bg-[#FCFBF4] text-[#2B2927]/75 hover:border-[#762B42] dark:border-white/15 dark:bg-[#1D1C19] dark:text-[#F2EFE5]/75'
                }`}
              >
                {dom === 'ALL' ? 'All Tracks' : dom}
              </button>
            ))}
          </div>
        )}

        <div className="mt-8 grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {!tracksLoaded ? (
            <div className="col-span-full card-sharp p-10 text-center font-mono text-xs uppercase tracking-wider text-[#2B2927]/60 dark:text-white/60">
              Loading open internship tracks...
            </div>
          ) : visibleTracks.length === 0 ? (
            <div className="col-span-full card-sharp p-10 text-center text-sm text-[#2B2927]/65 dark:text-[#F2EFE5]/65">
              Published internship tracks appear here as admissions open.
            </div>
          ) : (
            visibleTracks.slice(0, 6).map((tr) => (
              <RevealSection key={tr.id} className="card-sharp group flex flex-col justify-between p-6 hover:-translate-y-0.5 hover:border-[#762B42]/45">
                <div>
                  <div className="flex items-center justify-between gap-2">
                    <span className="rounded-full bg-[#762B42]/10 px-3 py-1 font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-[#762B42] dark:bg-[#D8849F]/15 dark:text-[#D8849F]">
                      {tr.domain}
                    </span>
                    <span className="font-mono text-xs text-[#2B2927]/60 dark:text-white/60">{tr.duration_label}</span>
                  </div>
                  <h3 className="mt-4 font-serif text-2xl sm:text-3xl leading-tight text-[#2B2927] dark:text-[#F2EFE5]">
                    {tr.title}
                  </h3>
                  <p className="mt-2.5 text-sm leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75 line-clamp-3">
                    {tr.short_description}
                  </p>
                  {tr.eligibility && (
                    <p className="mt-3 text-xs text-[#62644E] dark:text-[#A3A68B]">
                      Eligibility: {tr.eligibility}
                    </p>
                  )}
                </div>

                <div className="mt-6 flex items-end justify-between border-t border-[#2B2927]/10 pt-4 dark:border-white/10">
                  <div>
                    <p className="font-mono text-[10px] uppercase tracking-[0.12em] text-[#2B2927]/55 dark:text-white/55">
                      Apply by {formatDateIST(tr.application_deadline)}
                    </p>
                    <p className="mt-0.5 font-sans text-xl font-bold text-[#2B2927] dark:text-[#F2EFE5]">
                      {formatCurrencyINR(tr.enrollment_price_paise, tr.currency)}
                    </p>
                  </div>
                  <Link
                    to={`/internships/${tr.slug}`}
                    className="inline-flex items-center gap-1.5 rounded-[8px] bg-[#2B2927] px-4 py-2 text-xs font-medium text-[#FCFBF4] transition group-hover:bg-[#762B42] dark:bg-[#F2EFE5] dark:text-[#191815]"
                  >
                    <span>View &amp; Apply</span>
                    <ArrowUpRight className="h-3.5 w-3.5" />
                  </Link>
                </div>
              </RevealSection>
            ))
          )}
        </div>
      </section>

      {/* 4. How It Works (4-Step Ecosystem Strip) */}
      <section className="bg-[#2B2927] py-16 sm:py-20 text-[#FCFBF4]">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <RevealSection className="max-w-2xl">
            <span className="font-mono text-[11px] uppercase tracking-[0.14em] text-[#D8849F]">
              How TyloSolution Works
            </span>
            <h2 className="mt-2 font-serif text-3xl sm:text-5xl text-[#FCFBF4]">
              From enrollment to verified credential in four clear steps.
            </h2>
          </RevealSection>

          <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {HOW_IT_WORKS.map((item) => (
              <RevealSection key={item.step} className="rounded-[12px] border border-white/12 bg-white/[0.04] p-6">
                <p className="font-mono text-[11px] uppercase tracking-[0.14em] text-[#C6A46A]">{item.step}</p>
                <h3 className="mt-3 font-sans text-lg font-semibold text-[#FCFBF4]">{item.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-[#FCFBF4]/75">{item.desc}</p>
              </RevealSection>
            ))}
          </div>
        </div>
      </section>

      {/* 5. Who Is This Built For (Target Audience Grid) */}
      <section className="mx-auto max-w-7xl px-4 py-16 sm:px-6 sm:py-20 lg:px-8">
        <RevealSection className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <span className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Who Can Join</span>
            <h2 className="mt-2 font-serif text-3xl sm:text-5xl text-[#2B2927] dark:text-[#F2EFE5]">
              Built for ambitious learners &amp; verifiers.
            </h2>
          </div>
          <div className="flex items-center gap-2 text-xs font-mono text-[#62644E] dark:text-[#A3A68B]">
            <Users className="h-4 w-4" />
            <span>Isolated Student • Evaluator • Admin Portals</span>
          </div>
        </RevealSection>

        <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
          {AUDIENCE_GROUPS.map((g) => (
            <RevealSection key={g.tag} className="card-sharp p-6">
              <div className="inline-flex items-center gap-1.5 rounded-full bg-[#EBE7DA] px-3 py-1 font-mono text-[10px] uppercase tracking-[0.1em] text-[#2B2927] dark:bg-white/10 dark:text-[#F2EFE5]">
                <GraduationCap className="h-3.5 w-3.5 text-[#762B42] dark:text-[#D8849F]" />
                <span>{g.tag}</span>
              </div>
              <h3 className="mt-4 font-sans text-base font-semibold text-[#2B2927] dark:text-[#F2EFE5]">
                {g.title}
              </h3>
              <p className="mt-2 text-sm leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
                {g.desc}
              </p>
            </RevealSection>
          ))}
        </div>
      </section>

      {/* 6. Interactive FAQ Accordion */}
      <section className="border-y border-[#2B2927]/10 bg-[#EBE7DA]/60 py-16 sm:py-20 dark:border-white/10 dark:bg-[#191815]">
        <div className="mx-auto max-w-4xl px-4 sm:px-6 lg:px-8">
          <RevealSection className="text-center">
            <span className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Frequently Asked Questions</span>
            <h2 className="mt-2 font-serif text-3xl sm:text-5xl text-[#2B2927] dark:text-[#F2EFE5]">
              What would you like to know about us?
            </h2>
          </RevealSection>

          <div className="mt-10 space-y-3">
            {faqs.map((f, idx) => {
              const open = activeFaq === idx;
              return (
                <div key={f.question} className="card-sharp overflow-hidden">
                  <button
                    type="button"
                    aria-expanded={open}
                    onClick={() => setActiveFaq(open ? -1 : idx)}
                    className="flex w-full items-center justify-between gap-4 px-5 py-4 text-left"
                  >
                    <span className="font-sans text-sm sm:text-base font-semibold text-[#2B2927] dark:text-[#F2EFE5]">
                      {f.question}
                    </span>
                    <ChevronDown
                      className={`h-4 w-4 shrink-0 text-[#762B42] transition-transform duration-200 dark:text-[#D8849F] ${
                        open ? 'rotate-180' : ''
                      }`}
                    />
                  </button>
                  {open && (
                    <div className="border-t border-[#2B2927]/10 px-5 py-4 text-sm leading-relaxed text-[#2B2927]/80 dark:border-white/10 dark:text-[#F2EFE5]/80">
                      {f.answer}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        </div>
      </section>

      {/* 7. Admissions Contact & Enquiry Form */}
      <section id="contact" className="mx-auto max-w-4xl px-4 py-16 sm:px-6 sm:py-24 lg:px-8">
        <RevealSection className="card-sharp border-t-4 border-t-[#762B42] p-6 sm:p-10">
          <span className="eyebrow-mono text-[#762B42] dark:text-[#D8849F]">Admissions Desk</span>
          <h2 className="mt-2 font-serif text-3xl sm:text-5xl text-[#2B2927] dark:text-[#F2EFE5]">
            Have questions before applying?
          </h2>
          <p className="mt-2 text-sm text-[#2B2927]/70 dark:text-[#F2EFE5]/70">
            Reach out to our admissions &amp; academic verification team for programme guidance or institutional queries.
          </p>

          <form onSubmit={submitEnquiry} className="mt-7 space-y-4">
            {contactStatus?.type === 'err' && <ErrorBanner message={contactStatus.msg} />}
            {contactStatus?.type === 'ok' && (
              <div className="rounded-[8px] border border-[#62644E]/40 bg-[#62644E]/10 px-4 py-3 text-sm text-[#3F4231] dark:text-[#DDE0CE]">
                {contactStatus.msg}
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="block eyebrow-mono mb-1.5">Full Name *</label>
                <input required className="input-field" autoComplete="name" value={contact.full_name} onChange={(e) => setContact({ ...contact, full_name: e.target.value })} />
              </div>
              <div>
                <label className="block eyebrow-mono mb-1.5">Email Address *</label>
                <input required type="email" className="input-field" autoComplete="email" value={contact.email} onChange={(e) => setContact({ ...contact, email: e.target.value })} />
              </div>
              <div>
                <label className="block eyebrow-mono mb-1.5">Phone</label>
                <input className="input-field" autoComplete="tel" value={contact.phone} onChange={(e) => setContact({ ...contact, phone: e.target.value })} />
              </div>
              <div>
                <label className="block eyebrow-mono mb-1.5">Subject *</label>
                <input required className="input-field" value={contact.subject} onChange={(e) => setContact({ ...contact, subject: e.target.value })} />
              </div>
            </div>
            <div>
              <label className="block eyebrow-mono mb-1.5">Message *</label>
              <textarea required rows={4} className="input-field" value={contact.message} onChange={(e) => setContact({ ...contact, message: e.target.value })} />
            </div>
            <ActionButton type="submit" loading={submitting} loadingText="Submitting..." className="btn-primary px-7 py-3">
              Submit Enquiry
            </ActionButton>
          </form>
        </RevealSection>
      </section>
    </div>
  );
}
