import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { ArrowRight, ArrowUpRight, Minus, Plus, ShieldCheck } from 'lucide-react';
import { apiRequest } from '../../services/api';
import { CMSContent, InternshipTrack } from '../../types';
import { formatCurrencyINR, formatDateIST } from '../../utils/format';
import { AmbientCanvas } from '../../components/AmbientCanvas';
import { RevealSection, ScrollScrubText } from '../../components/MotionPrimitives';
import { ErrorBanner } from '../../components/UI';

const SHOWCASE_TONES = [
  { bg: 'bg-[#FFD8BE]', badge: 'bg-black text-white', darkText: 'text-black' },
  { bg: 'bg-[#D8EDE2]', badge: 'bg-[#0009F2] text-white', darkText: 'text-black' },
  { bg: 'bg-[#DCE0FF]', badge: 'bg-black text-white', darkText: 'text-black' },
];

const SYNC_STAGES = [
  {
    word: 'CURRICULUM',
    tagline: 'Sequential Mastery',
    summary:
      'Prerequisites ensure every learner progresses through core engineering concepts and curated technical documentation before unlocking graded deliverables.',
  },
  {
    word: 'EVALUATION',
    tagline: 'Isolated Officer Grading',
    summary:
      'Domain-assigned evaluators score versioned submissions against explicit rubrics, maintaining immutable audit trails across every revision.',
  },
  {
    word: 'VERIFICATION',
    tagline: 'Cryptographic CIDs',
    summary:
      'Centralized score thresholds classify verified outcomes into Diamond through Bronze certificates anchored by QR-linked public registry lookups.',
  },
];

export function HomePage() {
  const [tracks, setTracks] = useState<InternshipTrack[]>([]);
  const [announcement, setAnnouncement] = useState<{ enabled?: boolean; badge?: string; text?: string } | null>(null);
  const [faqs, setFaqs] = useState<Array<{ question: string; answer: string }>>([]);
  const [openFaq, setOpenFaq] = useState<number>(0);
  const [activeStage, setActiveStage] = useState<number>(0);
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
    }, 3600);
    return () => window.clearInterval(id);
  }, []);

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

  return (
    <div id="top" className="w-full overflow-x-hidden">
      {/* Announcement Strip */}
      {announcement?.enabled && announcement.text && (
        <div className="mx-auto mt-2 max-w-6xl px-3 sm:px-6">
          <div className="flex flex-wrap items-center justify-center gap-2.5 rounded-[8px] border border-[#0009F2]/20 bg-white/85 px-4 py-2 text-center text-xs backdrop-blur-sm dark:border-[#3B44FF]/30 dark:bg-[#141414]/90">
            <span className="rounded-[4px] bg-[#0009F2] px-2 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.14em] text-white">
              {announcement.badge || 'Notice'}
            </span>
            <span className="text-black/80 dark:text-white/85">{announcement.text}</span>
          </div>
        </div>
      )}

      {/* Hero Section with Kinetic Canvas & Brikken Studio Air */}
      <section className="relative overflow-hidden border-b border-black/10 dark:border-white/10">
        <AmbientCanvas />

        <div className="relative z-10 mx-auto grid w-full max-w-7xl items-center gap-10 px-4 py-16 sm:gap-12 sm:px-6 sm:py-24 lg:grid-cols-12 lg:gap-16 lg:px-8 lg:py-28">
          <div className="min-w-0 lg:col-span-7 hero-rise">
            <p className="eyebrow-mono inline-flex items-center gap-2">
              <span className="inline-block h-2 w-2 bg-[#0009F2]" />
              <span className="normal-case">TyloSolution</span> Academic &amp; Industry Ecosystem
            </p>
            <h1 className="mt-5 font-heading text-[clamp(2.1rem,4.9vw,4.35rem)] font-medium leading-[1.03] tracking-[-0.035em] break-words text-black dark:text-white">
              Building skills, verified cohorts and credentials people trust.
            </h1>
            <p className="mt-6 max-w-xl text-base sm:text-lg leading-relaxed text-black/65 dark:text-white/70">
              A disciplined internship organization uniting prerequisite-gated modules, track-isolated evaluator reviews,
              and tamper-evident QR certificate verification.
            </p>
            <div className="mt-9 flex flex-wrap items-center gap-3 sm:gap-4">
              <Link to="/internships" className="btn-primary px-6 py-3.5">
                Explore Internships <ArrowRight className="h-3.5 w-3.5" />
              </Link>
              <a href="#about" className="btn-secondary px-6 py-3.5">
                About TyloSolution
              </a>
            </div>
          </div>

          {/* Minimalist Elevated Credential Standard Card */}
          <div className="min-w-0 lg:col-span-5 hero-rise" style={{ animationDelay: '140ms' }}>
            <div className="rounded-[10px] border border-black/10 bg-white/95 p-6 sm:p-8 shadow-[0_16px_44px_rgba(0,0,0,0.06)] backdrop-blur-md dark:border-white/15 dark:bg-[#141414]/95">
              <div className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
                <span className="font-mono text-[10px] uppercase tracking-[0.16em] text-black/50 dark:text-white/50">
                  Credential Standard
                </span>
                <span className="rounded-[4px] bg-[#0009F2]/10 px-2 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.12em] text-[#0009F2] dark:bg-[#0009F2]/25 dark:text-[#9AA1FF]">
                  TYLO-CID
                </span>
              </div>
              <div className="py-7">
                <p className="font-certificate text-4xl sm:text-5xl text-[#0009F2] dark:text-[#9AA1FF]">Merit Verified</p>
                <p className="mt-4 text-sm leading-relaxed text-black/65 dark:text-white/70">
                  Certificates are generated strictly upon verified module completion and evaluator-scored deliverables,
                  anchored by a unique cryptographically random Certificate ID.
                </p>
              </div>
              <div className="grid grid-cols-2 gap-4 border-t border-black/10 pt-5 dark:border-white/10">
                <div>
                  <p className="font-heading text-2xl font-semibold tracking-tight text-black dark:text-white">4 Tiers</p>
                  <p className="font-mono text-[10px] uppercase tracking-wider text-black/50 dark:text-white/50">Diamond · Bronze</p>
                </div>
                <div>
                  <p className="font-heading text-2xl font-semibold tracking-tight text-black dark:text-white">Zero-Trust</p>
                  <p className="font-mono text-[10px] uppercase tracking-wider text-black/50 dark:text-white/50">Public QR Lookup</p>
                </div>
              </div>
              <Link
                to="/verify"
                className="mt-6 flex w-full items-center justify-between rounded-[5px] border border-black/15 px-4 py-3 font-mono text-[11px] font-medium uppercase tracking-[0.1em] text-black transition-colors hover:border-[#0009F2] hover:text-[#0009F2] dark:border-white/15 dark:text-white"
              >
                <span>Open Verification Portal</span>
                <ShieldCheck className="h-4 w-4 text-[#0009F2] dark:text-[#9AA1FF]" />
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* About Us — Scroll-Scrubbed Typography + 2x2 Cobalt Square Indicators */}
      <section id="about" className="mx-auto w-full max-w-7xl px-4 py-20 sm:px-6 sm:py-28 lg:px-8">
        <RevealSection className="grid gap-10 lg:grid-cols-12 lg:gap-12">
          <div className="min-w-0 lg:col-span-3">
            <p className="eyebrow-mono">About Us</p>
            <p className="mt-2 font-mono text-[11px] uppercase tracking-wider text-black/45 dark:text-white/45">
              Mission &amp; Governance
            </p>
          </div>
          <div className="min-w-0 lg:col-span-9">
            <ScrollScrubText
              text="TyloSolution is a structured internship ecosystem connecting curriculum, evaluation and credential verification. We help ambitious engineering students turn practical coursework into verified credentials universities and teams trust."
              className="font-heading text-2xl sm:text-4xl lg:text-[2.65rem] font-normal leading-[1.18] tracking-[-0.025em]"
            />

            <div className="mt-12 grid gap-x-10 gap-y-5 border-t border-black/10 pt-8 sm:grid-cols-2 dark:border-white/10">
              {[
                'Dedicated track-isolated evaluation officers',
                'Prerequisite-ordered curriculum modules',
                'Automated Argon2id & session-hardened access',
                'No passive attendance — merit-graded deliverables only',
              ].map((point) => (
                <div key={point} className="flex items-start gap-3">
                  <span className="mt-2 h-2 w-2 shrink-0 bg-[#0009F2] dark:bg-[#3B44FF]" />
                  <p className="text-sm sm:text-base font-medium text-black/85 dark:text-white/85">{point}</p>
                </div>
              ))}
            </div>
          </div>
        </RevealSection>
      </section>

      {/* Open Cohort Programmes — Brikken "Our Work" Editorial Showcase */}
      <section id="programmes" className="mx-auto w-full max-w-7xl px-4 pb-20 sm:px-6 sm:pb-28 lg:px-8">
        <RevealSection>
          <div className="flex flex-col justify-between gap-6 border-t border-black/15 pt-12 sm:flex-row sm:items-end dark:border-white/15">
            <div>
              <p className="eyebrow-mono">Open Cohorts</p>
              <h2 className="mt-2 font-heading text-4xl sm:text-6xl font-medium tracking-[-0.035em] text-black dark:text-white">
                Internship Tracks
              </h2>
            </div>
            <Link to="/internships" className="btn-secondary">
              View All Tracks <ArrowUpRight className="h-3.5 w-3.5" />
            </Link>
          </div>
        </RevealSection>

        <div className="mt-12 grid gap-10 md:grid-cols-2 lg:grid-cols-3">
          {tracks.slice(0, 3).map((tr, idx) => {
            const tone = SHOWCASE_TONES[idx % SHOWCASE_TONES.length];
            return (
              <RevealSection key={tr.id} delayMs={idx * 90} className="min-w-0">
                <article className="group flex h-full flex-col justify-between rounded-[10px] border border-black/10 bg-white p-5 transition-all duration-300 hover:-translate-y-1 hover:shadow-[0_18px_40px_rgba(0,0,0,0.06)] dark:border-white/10 dark:bg-[#141414]">
                  <div>
                    {/* Editorial Visual Block mirroring Brikken Case Cards */}
                    <div className={`relative overflow-hidden rounded-[8px] ${tone.bg} p-6 sm:p-7 transition-transform duration-500`}>
                      <div className="flex items-center justify-between gap-2">
                        <span className={`rounded-[4px] px-2.5 py-1 font-mono text-[10px] font-medium uppercase tracking-[0.1em] ${tone.badge}`}>
                          {tr.domain}
                        </span>
                        <span className="font-mono text-[11px] font-medium uppercase tracking-wider text-black/70">
                          {tr.duration_label}
                        </span>
                      </div>
                      <div className="mt-12 flex items-end justify-between">
                        <div>
                          <p className="font-mono text-[10px] uppercase tracking-[0.14em] text-black/55">
                            Enrollment Fee
                          </p>
                          <p className="mt-0.5 font-heading text-2xl font-semibold tracking-tight text-black">
                            {formatCurrencyINR(tr.enrollment_price_paise, tr.currency)}
                          </p>
                        </div>
                        <span className="flex h-9 w-9 items-center justify-center rounded-full bg-white text-black transition-transform duration-300 group-hover:scale-110 group-hover:bg-[#0009F2] group-hover:text-white">
                          <ArrowUpRight className="h-4 w-4" />
                        </span>
                      </div>
                    </div>

                    <div className="px-1 pt-5">
                      <h3 className="font-heading text-2xl font-medium tracking-[-0.025em] text-black dark:text-white">
                        {tr.title}
                      </h3>
                      <p className="mt-2.5 text-sm leading-relaxed text-black/60 dark:text-white/65">
                        <span className="font-medium text-black dark:text-white">
                          Cohort begins {formatDateIST(tr.start_date)}.
                        </span>{' '}
                        {tr.short_description}
                      </p>
                    </div>
                  </div>

                  <div className="mt-6 flex items-center justify-between border-t border-black/10 px-1 pt-4 font-mono text-[11px] uppercase tracking-[0.08em] dark:border-white/10">
                    <span className="text-black/50 dark:text-white/50">
                      Deadline · {formatDateIST(tr.application_deadline)}
                    </span>
                    <Link
                      to={`/internships/${tr.slug}`}
                      className="inline-flex items-center gap-1 font-semibold text-[#0009F2] hover:underline dark:text-[#9AA1FF]"
                    >
                      Apply <ArrowRight className="h-3 w-3" />
                    </Link>
                  </div>
                </article>
              </RevealSection>
            );
          })}
        </div>
      </section>

      {/* Pitch-Black Orbital Contrast Showcase (Brikken STRATEGY / BRAND / PRODUCT Band) */}
      <section id="approach" className="relative overflow-hidden bg-[#050505] py-24 sm:py-32 text-white">
        {/* Animated Concentric SVG Orbital Rings */}
        <div className="pointer-events-none absolute inset-0 flex items-center justify-center overflow-hidden" aria-hidden="true">
          <div className="h-[340px] w-[340px] sm:h-[520px] sm:w-[520px] rounded-full border border-white/10 animate-spin-slow">
            <div className="h-2 w-2 rounded-full bg-[#0009F2] -mt-1 ml-1/2" />
          </div>
          <div className="absolute h-[500px] w-[500px] sm:h-[760px] sm:w-[760px] rounded-full border border-white/[0.07] animate-spin-reverse" />
          <div className="absolute h-full w-px bg-white/[0.06]" />
        </div>

        <div className="relative z-10 mx-auto max-w-5xl px-4 text-center sm:px-6 lg:px-8">
          <p className="font-mono text-[11px] uppercase tracking-[0.2em] text-[#9AA1FF]">
            Programme Delivery Architecture
          </p>

          <div className="mt-8 flex flex-col items-center space-y-1 sm:space-y-2 select-none">
            {SYNC_STAGES.map((stage, idx) => {
              const active = idx === activeStage;
              return (
                <button
                  key={stage.word}
                  type="button"
                  onClick={() => setActiveStage(idx)}
                  onMouseEnter={() => setActiveStage(idx)}
                  className={`font-display text-[clamp(3.25rem,11vw,7.5rem)] uppercase leading-[0.88] tracking-tight transition-all duration-500 ${
                    active ? 'text-white scale-[1.03]' : 'text-white/20 hover:text-white/45'
                  }`}
                >
                  {stage.word}
                </button>
              );
            })}
          </div>

          <div className="mt-8 flex flex-wrap items-center justify-center gap-2 text-xl sm:text-2xl font-normal tracking-tight">
            <span className="text-white/70">Each essential. Each</span>
            <span className="rounded-full border border-white/50 px-4 py-0.5 text-white">in sync</span>
          </div>

          <div className="mx-auto mt-8 max-w-xl rounded-[8px] border border-white/10 bg-white/[0.04] p-6 backdrop-blur-sm transition-all duration-500">
            <p className="font-mono text-[11px] uppercase tracking-[0.16em] text-[#9AA1FF]">
              0{activeStage + 1} · {SYNC_STAGES[activeStage].tagline}
            </p>
            <p className="mt-2.5 text-sm sm:text-base leading-relaxed text-white/80">
              {SYNC_STAGES[activeStage].summary}
            </p>
          </div>
        </div>
      </section>

      {/* Editorial Horizontal Credibility Rows (Brikken "New studio / Not new to this" Section) */}
      <section className="mx-auto w-full max-w-7xl px-4 py-20 sm:px-6 sm:py-28 lg:px-8">
        <RevealSection>
          <p className="eyebrow-mono">Institutional Standards</p>
          <h2 className="mt-3 max-w-2xl font-heading text-4xl sm:text-5xl font-medium tracking-[-0.035em] text-black dark:text-white">
            Engineered for accountability, not attendance certificates.
          </h2>
        </RevealSection>

        <div className="mt-14 divide-y divide-black/80 border-y border-black/80 dark:divide-white/20 dark:border-white/20">
          {[
            {
              heading: 'Prerequisite-gated learning',
              lead: 'Structured progression from core foundations to production deliverables.',
              detail:
                'Learners access curated modules, inspect reference architecture, and record explicit server-side completion milestones before unlocking final track assessments.',
            },
            {
              heading: 'Track-isolated officers',
              lead: 'Evaluators only see the cohorts and submissions assigned to them.',
              detail:
                'Every evaluation endpoint enforces database-level track authorization, preserving rubric marks, resubmission versions, and administrative override history.',
            },
            {
              heading: 'Audited payments & admissions',
              lead: 'Payment and admission remain independent, reconciled transactions.',
              detail:
                'Razorpay checkout orders are computed on the server, verified via HMAC signatures and webhooks, and administrative approval unlocks numbered PDF Offer Letters.',
            },
            {
              heading: 'Tamper-evident credentials',
              lead: 'Four transparent classification tiers backed by unique QR codes.',
              detail:
                'Diamond (90%+), Gold (80%+), Silver (65%+), and Bronze (40%+) certificates generate dynamically with unguessable CIDs verifiable zero-login at /verify.',
            },
          ].map((row, idx) => (
            <RevealSection key={row.heading} delayMs={idx * 70}>
              <div className="grid gap-4 py-9 sm:py-12 lg:grid-cols-12 lg:gap-12 items-start">
                <h3 className="lg:col-span-5 font-heading text-2xl sm:text-3xl font-medium tracking-[-0.025em] text-black dark:text-white">
                  {row.heading}
                </h3>
                <p className="lg:col-span-7 text-base sm:text-lg leading-relaxed text-black/50 dark:text-white/55">
                  <span className="font-medium text-black dark:text-white">{row.lead}</span> {row.detail}
                </p>
              </div>
            </RevealSection>
          ))}
        </div>
      </section>

      {/* Accordion FAQs (Brikken Plus/Minus Row Layout) */}
      <section className="mx-auto w-full max-w-5xl px-4 py-12 sm:px-6 sm:py-20 lg:px-8">
        <RevealSection>
          <h2 className="font-heading text-4xl sm:text-5xl font-medium tracking-[-0.035em] leading-[1.06] text-black dark:text-white">
            Questions worth asking before you enrol.
          </h2>
          <p className="mt-4 max-w-2xl text-base text-black/60 dark:text-white/65">
            Direct clarity on admissions, Razorpay checkout, evaluator grading, and certificate verification.
          </p>
        </RevealSection>

        <div className="mt-12 divide-y divide-black/75 border-y border-black/75 dark:divide-white/20 dark:border-white/20">
          {faqs.map((faq, idx) => {
            const isOpen = openFaq === idx;
            return (
              <div key={faq.question} className="py-6">
                <button
                  type="button"
                  onClick={() => setOpenFaq(isOpen ? -1 : idx)}
                  className="flex w-full items-center justify-between gap-6 text-left"
                  aria-expanded={isOpen}
                >
                  <span className="font-heading text-lg sm:text-2xl font-medium tracking-[-0.02em] text-black dark:text-white">
                    {faq.question}
                  </span>
                  <span className="shrink-0 text-black dark:text-white">
                    {isOpen ? <Minus className="h-5 w-5" /> : <Plus className="h-5 w-5" />}
                  </span>
                </button>
                <div
                  className={`grid transition-all duration-300 ease-out ${
                    isOpen ? 'grid-rows-[1fr] opacity-100 mt-4' : 'grid-rows-[0fr] opacity-0'
                  }`}
                >
                  <div className="overflow-hidden">
                    <p className="max-w-3xl text-sm sm:text-base leading-relaxed text-black/60 dark:text-white/65">
                      {faq.answer}
                    </p>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </section>

      {/* Contact & Institutional Enquiry */}
      <section id="contact" className="mx-auto w-full max-w-7xl px-4 py-20 sm:px-6 sm:py-28 lg:px-8">
        <RevealSection className="grid gap-10 sm:gap-12 lg:grid-cols-12 lg:gap-16">
          <div className="min-w-0 lg:col-span-5">
            <p className="eyebrow-mono">Admissions &amp; Institutional Desk</p>
            <h2 className="mt-3 font-heading text-3xl sm:text-5xl font-medium tracking-[-0.03em] text-black dark:text-white">
              Speak with our coordinators.
            </h2>
            <p className="mt-4 text-base leading-relaxed text-black/60 dark:text-white/65">
              Connect with TyloSolution for cohort guidance, university partnerships, or credential verification enquiries.
            </p>
            <dl className="mt-8 space-y-4 border-t border-black/15 pt-6 text-sm dark:border-white/15">
              <div>
                <dt className="font-mono text-[10px] uppercase tracking-[0.14em] text-black/50 dark:text-white/50">Email</dt>
                <dd className="mt-0.5 font-medium">admissions@tylosolution.org</dd>
              </div>
              <div>
                <dt className="font-mono text-[10px] uppercase tracking-[0.14em] text-black/50 dark:text-white/50">Phone</dt>
                <dd className="mt-0.5 font-medium">+91 80 4120 8890</dd>
              </div>
              <div>
                <dt className="font-mono text-[10px] uppercase tracking-[0.14em] text-black/50 dark:text-white/50">Hours</dt>
                <dd className="mt-0.5 font-medium">Mon – Sat · 09:30 AM – 06:30 PM IST</dd>
              </div>
            </dl>
          </div>

          <form onSubmit={submitEnquiry} className="card-sharp min-w-0 p-6 sm:p-8 lg:col-span-7 space-y-5 shadow-[0_12px_36px_rgba(0,0,0,0.04)]">
            {contactStatus?.type === 'err' && <ErrorBanner message={contactStatus.msg} />}
            {contactStatus?.type === 'ok' && (
              <div className="rounded-[6px] border border-emerald-700/35 bg-emerald-600/10 px-4 py-3 text-sm text-emerald-800 dark:text-emerald-300">
                {contactStatus.msg}
              </div>
            )}
            <div className="grid gap-5 sm:grid-cols-2">
              <div>
                <label className="block font-mono text-[10px] font-medium uppercase tracking-[0.14em] mb-1.5 text-black/70 dark:text-white/70">
                  Full Name *
                </label>
                <input required className="input-field" value={contact.full_name} onChange={(e) => setContact({ ...contact, full_name: e.target.value })} />
              </div>
              <div>
                <label className="block font-mono text-[10px] font-medium uppercase tracking-[0.14em] mb-1.5 text-black/70 dark:text-white/70">
                  Email *
                </label>
                <input required type="email" className="input-field" value={contact.email} onChange={(e) => setContact({ ...contact, email: e.target.value })} />
              </div>
            </div>
            <div className="grid gap-5 sm:grid-cols-2">
              <div>
                <label className="block font-mono text-[10px] font-medium uppercase tracking-[0.14em] mb-1.5 text-black/70 dark:text-white/70">
                  Phone
                </label>
                <input className="input-field" value={contact.phone} onChange={(e) => setContact({ ...contact, phone: e.target.value })} />
              </div>
              <div>
                <label className="block font-mono text-[10px] font-medium uppercase tracking-[0.14em] mb-1.5 text-black/70 dark:text-white/70">
                  Subject *
                </label>
                <input required className="input-field" value={contact.subject} onChange={(e) => setContact({ ...contact, subject: e.target.value })} />
              </div>
            </div>
            <div>
              <label className="block font-mono text-[10px] font-medium uppercase tracking-[0.14em] mb-1.5 text-black/70 dark:text-white/70">
                Message *
              </label>
              <textarea required rows={4} className="input-field" value={contact.message} onChange={(e) => setContact({ ...contact, message: e.target.value })} />
            </div>
            <button type="submit" disabled={submitting} className="btn-primary px-7 py-3.5">
              {submitting ? 'Submitting...' : 'Submit Enquiry'}
            </button>
          </form>
        </RevealSection>
      </section>
    </div>
  );
}
