import React, { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowRight, ArrowUpRight, Search, ShieldCheck } from 'lucide-react';
import { apiRequest } from '../../services/api';
import { CMSContent, InternshipTrack } from '../../types';
import { formatCurrencyINR, formatDateIST } from '../../utils/format';
import { AmbientCanvas } from '../../components/AmbientCanvas';
import { RevealSection, ScrollScrubText } from '../../components/MotionPrimitives';
import { ActionButton, ErrorBanner } from '../../components/UI';

const SYNC_STAGES = [
  {
    idx: '01',
    word: 'CURRICULUM',
    tagline: 'Prerequisite-Gated Modules',
    summary:
      'Modules unlock sequentially with reading documentation, objectives, and server-verified completion milestones before assessment.',
  },
  {
    idx: '02',
    word: 'EVALUATION',
    tagline: 'Track-Isolated Officer Review',
    summary:
      'Evaluators review submissions strictly within their assigned cohorts, recording rubric marks, feedback, and resubmission history.',
  },
  {
    idx: '03',
    word: 'VERIFICATION',
    tagline: 'Tamper-Evident CID Registry',
    summary:
      'Aggregated marks determine Diamond through Bronze merit tiers anchored by a unique QR-linked TYLO Certificate ID.',
  },
];

export function HomePage() {
  const navigate = useNavigate();
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [announcement, setAnnouncement] = useState<{ enabled?: boolean; badge?: string; text?: string } | null>(null);
  const [faqs, setFaqs] = useState<Array<{ question: string; answer: string }>>([]);
  const [activeFaq, setActiveFaq] = useState<number>(0);
  const [activeStage, setActiveStage] = useState<number>(0);
  const [heroQuery, setHeroQuery] = useState('');
  const [contact, setContact] = useState({ full_name: '', email: '', phone: '', subject: '', message: '' });
  const [contactStatus, setContactStatus] = useState<{ type: 'ok' | 'err'; msg: string } | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    apiRequest<InternshipTrack[]>('/internships?availability=open')
      .then((d) => setTracks(d || []))
      .catch(() => {});
    apiRequest<CMSContent[]>('/public/cms')
      .then((items) => {
        for (const item of items || []) {
          if (item.section_key === 'announcement_banner') {
            setAnnouncement(item.content as { enabled?: boolean; badge?: string; text?: string });
          }
          if (item.section_key === 'faqs' && Array.isArray((item.content as { items?: unknown[] }).items)) {
            setFaqs((item.content as { items: Array<{ question: string; answer: string }> }).items);
          }
        }
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    const id = window.setInterval(() => {
      setActiveStage((prev) => (prev + 1) % SYNC_STAGES.length);
    }, 3800);
    return () => window.clearInterval(id);
  }, []);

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

  const currentFaq = faqs[activeFaq] || faqs[0];

  return (
    <div id="top" className="w-full overflow-x-hidden">
      {/* Announcement Strip */}
      {announcement?.enabled && announcement.text && (
        <div className="mx-auto mt-2 max-w-6xl px-3 sm:px-6">
          <div className="flex flex-wrap items-center justify-center gap-2 rounded-[10px] border border-[#2B2927]/10 bg-[#FCFBF4]/85 px-4 py-2 text-center text-xs backdrop-blur-sm dark:border-white/10 dark:bg-[#1D1C19]/85">
            <span className="rounded-full bg-[#62644E] px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.1em] text-white">
              {announcement.badge || 'Notice'}
            </span>
            <span className="text-[#2B2927]/85 dark:text-[#F2EFE5]/85">{announcement.text}</span>
          </div>
        </div>
      )}

      {/* Clean Editorial Hero with Minimal Fresh Ambient Background */}
      <section className="relative overflow-hidden pt-8 pb-14 sm:pt-18 sm:pb-24 lg:pt-24 lg:pb-32">
        <AmbientCanvas />

        <div className="relative z-10 mx-auto max-w-4xl px-4 text-center sm:px-6 hero-rise">
          <p className="font-certificate text-2xl sm:text-3xl text-[#762B42] dark:text-[#D8849F]">
            Proof in every deliverable
          </p>
          <h1 className="mt-1 font-serif text-[clamp(2.35rem,6.3vw,5.4rem)] font-normal leading-[1.03] tracking-[-0.025em] text-[#2B2927] dark:text-[#F2EFE5]">
            Know what&apos;s backed
            <br />
            <span className="italic">by real verified work.</span>
          </h1>

          <p className="mx-auto mt-5 max-w-xl text-sm sm:text-lg leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
            A structured internship ecosystem where learning modules, evaluator-scored deliverables, and
            publicly verifiable achievement credentials stay tied to official records.
          </p>

          {/* Centered Search / Verify Pill Bar */}
          <form
            onSubmit={handleHeroSearch}
            className="mx-auto mt-7 flex w-full max-w-xl items-center gap-2 rounded-[12px] border border-[#2B2927]/15 bg-[#FCFBF4] p-1.5 sm:p-2 shadow-[0_14px_38px_rgba(43,41,39,0.08)] dark:border-white/15 dark:bg-[#1D1C19]"
          >
            <Search className="ml-2 h-4 w-4 shrink-0 text-[#2B2927]/45 dark:text-white/45" />
            <input
              type="text"
              value={heroQuery}
              onChange={(e) => setHeroQuery(e.target.value)}
              placeholder="Search tracks or TYLO-2026-..."
              className="min-w-0 flex-1 bg-transparent px-1.5 py-2 text-sm text-[#2B2927] placeholder:text-[#2B2927]/45 focus:outline-none dark:text-white dark:placeholder:text-white/45"
            />
            <button
              type="submit"
              aria-label="Search tracks or verify CID"
              className="flex h-9 sm:h-10 shrink-0 items-center justify-center gap-1.5 rounded-[8px] bg-[#62644E] px-3.5 sm:px-4 text-xs font-medium text-white transition-colors hover:bg-[#4D4F3D]"
            >
              <Search className="h-3.5 w-3.5" />
              <span>Search</span>
            </button>
          </form>

          <p className="mt-3 text-xs text-[#2B2927]/60 dark:text-white/60">
            Instant track discovery &amp; zero-login certificate verification.
          </p>

          <div className="mt-7 flex flex-col sm:flex-row items-stretch sm:items-center justify-center gap-3">
            <Link to="/internships" className="btn-primary w-full sm:w-auto px-6 py-3">
              Explore internships <ArrowRight className="h-4 w-4" />
            </Link>
            <Link to="/verify" className="btn-secondary w-full sm:w-auto px-6 py-3">
              <ShieldCheck className="h-4 w-4 text-[#62644E] dark:text-[#A3A68B]" />
              Verify a certificate
            </Link>
          </div>
        </div>
      </section>

      {/* Editorial Atmospheric Panel + Tactile Scrapbook Archive Collage */}
      <section id="about" className="mx-auto w-full max-w-6xl px-4 pb-14 sm:px-6 sm:pb-24 space-y-10 sm:space-y-12">
        <RevealSection>
          <div className="relative overflow-hidden rounded-[16px] sm:rounded-[18px] bg-gradient-to-br from-[#241B20] via-[#1C1619] to-[#141113] px-5 py-14 sm:px-14 sm:py-24 lg:py-32 shadow-[0_24px_60px_rgba(20,17,19,0.22)]">
            {/* Soft Moody Dusty-Rose Ambient Glow */}
            <div
              className="pointer-events-none absolute -top-24 right-10 h-80 w-80 rounded-full bg-[#D8849F]/15 blur-3xl"
              aria-hidden="true"
            />
            <div
              className="pointer-events-none absolute -bottom-24 left-12 h-72 w-72 rounded-full bg-[#62644E]/15 blur-3xl"
              aria-hidden="true"
            />
            <div className="relative z-10 mx-auto max-w-3xl text-center">
              <p className="font-mono text-[11px] uppercase tracking-[0.18em] text-[#E8C5D1]/85">
                Institutional Thesis
              </p>
              <ScrollScrubText
                lightOnDark
                text="We organize your learning curriculum, score every practical submission, and tie every credential directly to the evaluator record it came from. So when teams evaluate your work, the proof is already there."
                className="mt-5 font-serif text-xl sm:text-4xl lg:text-[2.75rem] leading-[1.28] sm:leading-[1.22] tracking-[-0.015em]"
              />
            </div>
          </div>
        </RevealSection>

        {/* Asymmetrical Tactile Editorial Collage */}
        <RevealSection delayMs={90}>
          <div className="grid gap-6 md:grid-cols-12 items-center">
            <div className="md:col-span-5 space-y-3">
              <p className="font-certificate text-2xl text-[#762B42] dark:text-[#D8849F]">
                Tactile credentials, built to endure
              </p>
              <h2 className="font-serif text-3xl sm:text-4xl leading-[1.08] text-[#2B2927] dark:text-[#F2EFE5]">
                Every milestone leaves a{' '}
                <span className="italic">verifiable paper trail.</span>
              </h2>
              <p className="text-sm leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
                From signed cohort offer letters to archival ivory completion certificates, every student artifact
                is generated dynamically from immutable database evaluations.
              </p>
            </div>

            <div className="md:col-span-7 grid gap-4 sm:gap-5 sm:grid-cols-3 items-stretch pt-1">
              {/* Artifact 1: Ivory Certificate Clipping */}
              <Link
                to="/verify"
                className="group relative rounded-[12px] border border-[#B8B4AC] bg-[#FAF8F3] p-5 text-[#1F1E1C] shadow-[0_10px_24px_rgba(43,41,39,0.08)] transition-all duration-500 sm:-rotate-2 hover:rotate-0 hover:-translate-y-1"
              >
                <span className="mx-auto mb-3 block h-1.5 w-10 rounded-full bg-[#D8D3C8]" aria-hidden="true" />
                <p className="font-mono text-[9px] uppercase tracking-[0.16em] text-[#57534E]">Archival PDF</p>
                <p className="mt-1.5 font-serif text-xl leading-tight">Completion Certificate</p>
                <div className="my-3 border-b border-dotted border-[#B8B4AC]" />
                <p className="font-certificate text-2xl text-[#762B42]">Diamond Standing</p>
                <p className="mt-3 font-mono text-[10px] text-[#57534E]">TYLO-2026-QR · Portrait A4</p>
              </Link>

              {/* Artifact 2: Moody Plum/Rose Merit Card */}
              <Link
                to="/internships"
                className="group relative rounded-[12px] border border-[#3E2A33] bg-[#22191E] p-5 text-[#F8F3F5] shadow-[0_12px_28px_rgba(34,25,30,0.2)] transition-all duration-500 sm:translate-y-2 sm:rotate-1 hover:rotate-0 hover:-translate-y-1"
              >
                <span className="mx-auto mb-3 block h-1.5 w-10 rounded-full bg-[#D8849F]/40" aria-hidden="true" />
                <p className="font-mono text-[9px] uppercase tracking-[0.16em] text-[#D8849F]">Rubric Engine</p>
                <p className="mt-1.5 font-serif text-xl leading-tight">Four-Tier Merit Scale</p>
                <div className="my-3 border-b border-dotted border-white/20" />
                <ul className="space-y-1 font-mono text-[10px] text-[#F8F3F5]/85">
                  <li>90%+ · Diamond</li>
                  <li>80%+ · Gold</li>
                  <li>65%+ · Silver</li>
                  <li>40%+ · Bronze</li>
                </ul>
              </Link>

              {/* Artifact 3: Offer Letter Stationery Slip */}
              <Link
                to="/internships"
                className="group relative rounded-[12px] border border-[#2B2927]/15 bg-[#FCFBF4] p-5 text-[#2B2927] shadow-[0_10px_24px_rgba(43,41,39,0.07)] transition-all duration-500 sm:-rotate-1 hover:rotate-0 hover:-translate-y-1 dark:border-white/15 dark:bg-[#22211E] dark:text-[#F2EFE5]"
              >
                <span className="mx-auto mb-3 block h-1.5 w-10 rounded-full bg-[#62644E]/35" aria-hidden="true" />
                <p className="font-mono text-[9px] uppercase tracking-[0.16em] text-[#62644E] dark:text-[#A3A68B]">Admissions</p>
                <p className="mt-1.5 font-serif text-xl leading-tight">Cohort Offer Letter</p>
                <div className="my-3 border-b border-dotted border-[#2B2927]/20 dark:border-white/15" />
                <p className="text-xs leading-relaxed text-[#2B2927]/75 dark:text-white/75">
                  Issued automatically upon administrative review &amp; payment verification.
                </p>
                <p className="mt-3 font-mono text-[10px] font-medium text-[#62644E] dark:text-[#A3A68B]">Status: Confirmed →</p>
              </Link>
            </div>
          </div>
        </RevealSection>
      </section>

      {/* Architectural Contrast Showcase + Stage Switcher + Marquee */}
      <section className="border-y border-[#2B2927]/12 bg-[#EBE7DA]/75 py-14 sm:py-24 dark:border-white/10 dark:bg-[#191815]">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="grid gap-10 lg:grid-cols-12 lg:items-center">
            <div className="lg:col-span-7 space-y-5 sm:space-y-6">
              <div className="flex items-center justify-between border-b border-[#2B2927]/15 pb-3 dark:border-white/15">
                <span className="font-mono text-[11px] uppercase tracking-[0.14em] text-[#2B2927]/70 dark:text-white/70">
                  PLATFORM ARCHITECTURE
                </span>
                <span className="font-mono text-[11px] uppercase tracking-[0.14em] text-[#762B42] dark:text-[#D8849F]">
                  SYSTEMS · EVALUATION
                </span>
              </div>

              <h2 className="font-studio text-[clamp(2rem,5vw,4.3rem)] font-normal uppercase leading-[0.96] tracking-[-0.03em] text-[#1A1918] dark:text-[#F2EFE5]">
                LEARNING WITH
                <br />
                NEW RIGOUR OF{' '}
                <span className="text-[#762B42] dark:text-[#D8849F]">EXECUTION.</span>
              </h2>

              <p className="max-w-xl text-sm sm:text-base leading-relaxed text-[#2B2927]/75 dark:text-[#F2EFE5]/75">
                Designed around isolated workflows for students, domain evaluators, and admissions administrators —
                eliminating unverified participation certificates.
              </p>
            </div>

            {/* Interactive Stage Switcher */}
            <div className="lg:col-span-5 space-y-3">
              {SYNC_STAGES.map((stage, idx) => {
                const active = idx === activeStage;
                return (
                  <button
                    key={stage.word}
                    type="button"
                    onClick={() => setActiveStage(idx)}
                    className={`w-full rounded-[12px] border p-4 sm:p-5 text-left transition-all duration-300 ${
                      active
                        ? 'border-[#762B42] bg-[#FCFBF4] shadow-[0_10px_28px_rgba(43,41,39,0.08)] dark:border-[#D8849F] dark:bg-[#22211E]'
                        : 'border-[#2B2927]/12 bg-[#FCFBF4]/60 hover:bg-[#FCFBF4] dark:border-white/10 dark:bg-[#1D1C19]'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <p className="font-studio text-base sm:text-lg font-medium tracking-tight text-[#2B2927] dark:text-white">
                        {stage.idx}. {stage.word}
                      </p>
                      <span
                        className={`h-2 w-2 rounded-full transition-colors ${
                          active ? 'bg-[#762B42] dark:bg-[#D8849F]' : 'bg-[#2B2927]/20 dark:bg-white/20'
                        }`}
                      />
                    </div>
                    <p className="mt-2 text-sm leading-relaxed text-[#2B2927]/75 dark:text-white/75">
                      {stage.summary}
                    </p>
                  </button>
                );
              })}
            </div>
          </div>
        </div>

        {/* Ouro Kinetic Systems Marquee */}
        <div className="mt-14 overflow-hidden border-t border-[#2B2927]/12 pt-5 dark:border-white/10">
          <div className="flex w-max animate-marquee whitespace-nowrap font-studio text-sm sm:text-base uppercase tracking-[0.22em] text-[#2B2927]/55 dark:text-white/55">
            <span className="mx-6">CURRICULUM · EVALUATION · RUBRICS · OFFER LETTERS · CERTIFICATES · QR REGISTRY ·</span>
            <span className="mx-6">CURRICULUM · EVALUATION · RUBRICS · OFFER LETTERS · CERTIFICATES · QR REGISTRY ·</span>
            <span className="mx-6">CURRICULUM · EVALUATION · RUBRICS · OFFER LETTERS · CERTIFICATES · QR REGISTRY ·</span>
          </div>
        </div>
      </section>

      {/* Open Internship Programmes — Calm Elevated Cards */}
      <section id="programmes" className="mx-auto w-full max-w-7xl px-4 py-20 sm:px-6 sm:py-28 lg:px-8">
        <RevealSection>
          <div className="flex flex-col justify-between gap-6 sm:flex-row sm:items-end">
            <div>
              <p className="eyebrow-mono">Open Cohorts</p>
              <h2 className="mt-2 font-serif text-4xl sm:text-5xl font-normal text-[#2B2927] dark:text-[#F2EFE5]">
                Internship programmes
              </h2>
            </div>
            <Link to="/internships" className="btn-secondary">
              View complete catalog <ArrowUpRight className="h-4 w-4" />
            </Link>
          </div>
        </RevealSection>

        <div className="mt-12 grid gap-7 md:grid-cols-2 lg:grid-cols-3">
          {tracks.slice(0, 3).map((tr, idx) => (
            <RevealSection key={tr.id} delayMs={idx * 80} className="min-w-0">
              <article className="card-sharp group flex h-full flex-col justify-between p-5 hover:-translate-y-1 hover:shadow-[0_16px_40px_rgba(43,41,39,0.08)]">
                <div>
                  <div className="rounded-[10px] bg-[#EBE7DA] p-5 dark:bg-[#272522]">
                    <div className="flex items-center justify-between gap-2">
                      <span className="rounded-full bg-[#62644E] px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.08em] text-white">
                        {tr.domain}
                      </span>
                      <span className="font-mono text-[11px] uppercase tracking-wider text-[#2B2927]/70 dark:text-white/70">
                        {tr.duration_label}
                      </span>
                    </div>
                    <div className="mt-9 flex items-end justify-between">
                      <div>
                        <p className="font-mono text-[10px] uppercase tracking-[0.12em] text-[#2B2927]/55 dark:text-white/55">
                          Enrollment fee
                        </p>
                        <p className="mt-0.5 font-serif text-3xl text-[#2B2927] dark:text-white">
                          {formatCurrencyINR(tr.enrollment_price_paise, tr.currency)}
                        </p>
                      </div>
                      <span className="flex h-9 w-9 items-center justify-center rounded-full bg-[#FCFBF4] text-[#2B2927] transition-transform duration-300 group-hover:scale-110 group-hover:bg-[#62644E] group-hover:text-white">
                        <ArrowUpRight className="h-4 w-4" />
                      </span>
                    </div>
                  </div>

                  <div className="px-1 pt-5">
                    <h3 className="font-serif text-2xl text-[#2B2927] dark:text-[#F2EFE5]">{tr.title}</h3>
                    <p className="mt-2.5 text-sm leading-relaxed text-[#2B2927]/70 dark:text-white/70">
                      {tr.short_description}
                    </p>
                  </div>
                </div>

                <div className="mt-6 flex items-center justify-between border-t border-[#2B2927]/10 px-1 pt-4 text-xs dark:border-white/10">
                  <span className="text-[#2B2927]/55 dark:text-white/55">
                    Starts {formatDateIST(tr.start_date)}
                  </span>
                  <Link
                    to={`/internships/${tr.slug}`}
                    className="inline-flex items-center gap-1 font-medium text-[#62644E] hover:underline dark:text-[#A3A68B]"
                  >
                    View details <ArrowRight className="h-3.5 w-3.5" />
                  </Link>
                </div>
              </article>
            </RevealSection>
          ))}
        </div>
      </section>

      {/* Vestris Exact Split Interactive Serif FAQ (vestris_2.png) */}
      <section className="border-t border-[#2B2927]/10 py-20 sm:py-28 dark:border-white/10">
        <div className="mx-auto max-w-6xl px-4 sm:px-6 lg:px-8">
          <RevealSection>
            <h2 className="font-serif text-4xl sm:text-5xl font-normal text-[#2B2927] dark:text-[#F2EFE5]">
              Frequently asked questions
            </h2>
            <p className="mt-2 text-sm sm:text-base text-[#2B2927]/65 dark:text-white/65">
              What applicants and universities ask us.
            </p>
          </RevealSection>

          <div className="mt-12 grid gap-10 lg:grid-cols-12 lg:gap-16 items-start">
            {/* Left Clickable Serif Questions */}
            <div className="lg:col-span-6 space-y-4">
              {faqs.map((faq, idx) => {
                const isActive = idx === activeFaq;
                return (
                  <div key={faq.question}>
                    <button
                      type="button"
                      onClick={() => setActiveFaq(idx)}
                      className={`text-left font-serif text-2xl sm:text-3xl leading-[1.2] transition-colors duration-200 ${
                        isActive
                          ? 'text-[#2B2927] dark:text-white'
                          : 'text-[#2B2927]/35 hover:text-[#2B2927]/70 dark:text-white/30 dark:hover:text-white/65'
                      }`}
                    >
                      {faq.question}
                    </button>
                    {/* Mobile inline answer */}
                    {isActive && (
                      <div className="mt-3 rounded-[10px] bg-[#FCFBF4] p-4 text-sm leading-relaxed text-[#2B2927]/80 lg:hidden dark:bg-[#1D1C19] dark:text-white/80">
                        {faq.answer}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>

            {/* Right Calm Answer Column on Desktop */}
            <div className="hidden lg:block lg:col-span-6 lg:pt-2">
              {currentFaq && (
                <div className="rounded-[14px] border border-[#2B2927]/10 bg-[#FCFBF4] p-8 shadow-[0_10px_30px_rgba(43,41,39,0.04)] dark:border-white/10 dark:bg-[#1D1C19]">
                  <p className="eyebrow-mono">Answer</p>
                  <p className="mt-4 text-base sm:text-lg leading-relaxed text-[#2B2927]/85 dark:text-[#F2EFE5]/85">
                    {currentFaq.answer}
                  </p>
                  <Link
                    to="/verify"
                    className="mt-6 inline-flex items-center gap-1.5 text-sm font-medium text-[#62644E] hover:underline dark:text-[#A3A68B]"
                  >
                    See verification portal <ArrowRight className="h-3.5 w-3.5" />
                  </Link>
                </div>
              )}
            </div>
          </div>
        </div>
      </section>

      {/* Contact & Admissions Enquiry */}
      <section id="contact" className="mx-auto w-full max-w-6xl px-4 py-16 sm:px-6 sm:py-24 lg:px-8">
        <RevealSection className="grid gap-10 lg:grid-cols-12 lg:gap-16">
          <div className="min-w-0 lg:col-span-5">
            <p className="eyebrow-mono">Contact</p>
            <h2 className="mt-2 font-serif text-4xl sm:text-5xl text-[#2B2927] dark:text-[#F2EFE5]">
              Admissions &amp; institutional desk
            </h2>
            <p className="mt-4 text-sm sm:text-base leading-relaxed text-[#2B2927]/70 dark:text-white/70">
              Connect with our coordinators for cohort guidance, institutional partnerships, or credential lookup support.
            </p>
            <dl className="mt-8 space-y-4 border-t border-[#2B2927]/10 pt-6 text-sm dark:border-white/10">
              <div>
                <dt className="eyebrow-mono">Email</dt>
                <dd className="mt-0.5 font-medium">admissions@tylosolution.org</dd>
              </div>
              <div>
                <dt className="eyebrow-mono">Phone</dt>
                <dd className="mt-0.5 font-medium">+91 80 4120 8890</dd>
              </div>
              <div>
                <dt className="eyebrow-mono">Hours</dt>
                <dd className="mt-0.5 font-medium">Mon – Sat · 09:30 AM – 06:30 PM IST</dd>
              </div>
            </dl>
          </div>

          <form onSubmit={submitEnquiry} className="card-sharp min-w-0 p-6 sm:p-8 lg:col-span-7 space-y-5 shadow-[0_12px_36px_rgba(43,41,39,0.05)]">
            {contactStatus?.type === 'err' && <ErrorBanner message={contactStatus.msg} />}
            {contactStatus?.type === 'ok' && (
              <div className="rounded-[8px] border border-[#62644E]/40 bg-[#62644E]/10 px-4 py-3 text-sm text-[#3F4231] dark:text-[#DDE0CE]">
                {contactStatus.msg}
              </div>
            )}
            <div className="grid gap-5 sm:grid-cols-2">
              <div>
                <label className="block eyebrow-mono mb-1.5">Full Name *</label>
                <input required className="input-field" value={contact.full_name} onChange={(e) => setContact({ ...contact, full_name: e.target.value })} />
              </div>
              <div>
                <label className="block eyebrow-mono mb-1.5">Email *</label>
                <input required type="email" className="input-field" value={contact.email} onChange={(e) => setContact({ ...contact, email: e.target.value })} />
              </div>
            </div>
            <div className="grid gap-5 sm:grid-cols-2">
              <div>
                <label className="block eyebrow-mono mb-1.5">Phone</label>
                <input className="input-field" value={contact.phone} onChange={(e) => setContact({ ...contact, phone: e.target.value })} />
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
              Submit enquiry
            </ActionButton>
          </form>
        </RevealSection>
      </section>
    </div>
  );
}
