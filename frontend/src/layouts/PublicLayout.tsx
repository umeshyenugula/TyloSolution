import React, { useEffect, useState } from 'react';
import { Link, Outlet } from 'react-router-dom';
import { ArrowUpRight, Menu, Moon, Sun, X } from 'lucide-react';
import { BrandLogo } from '../components/UI';
import { ArchitecturalGrid } from '../components/MotionPrimitives';
import { useTheme } from '../hooks/useTheme';

const NAV_LINKS = [
  { label: 'Programmes', to: '/#programmes' },
  { label: 'Tracks', to: '/internships' },
  { label: 'Approach', to: '/#approach' },
  { label: 'Verify', to: '/verify' },
  { label: 'Contact', to: '/#contact' },
];

const ALL_MOBILE_LINKS = [
  { label: 'Home', to: '/#top' },
  { label: 'About Us', to: '/#about' },
  { label: 'Programmes', to: '/#programmes' },
  { label: 'Internship Tracks', to: '/internships' },
  { label: 'Our Approach', to: '/#approach' },
  { label: 'Verify Certificate', to: '/verify' },
  { label: 'Contact & Enquiry', to: '/#contact' },
];

function NavItemLink({ label, to }: { label: string; to: string }) {
  const cls =
    'whitespace-nowrap text-sm font-medium text-[#2B2927]/75 transition-colors hover:text-[#2B2927] dark:text-[#F2EFE5]/75 dark:hover:text-white';
  if (to.startsWith('/#')) {
    return (
      <a href={to} className={cls}>
        {label}
      </a>
    );
  }
  return (
    <Link to={to} className={cls}>
      {label}
    </Link>
  );
}

export function PublicLayout() {
  const { dark, toggle } = useTheme();
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMenuOpen(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  useEffect(() => {
    document.body.style.overflow = menuOpen ? 'hidden' : '';
    return () => {
      document.body.style.overflow = '';
    };
  }, [menuOpen]);

  return (
    <div className="relative min-h-screen w-full overflow-x-hidden flex flex-col bg-[#F2EFE5] text-[#2B2927] dark:bg-[#141412] dark:text-[#F2EFE5]">
      <ArchitecturalGrid />

      {/* Vestris-inspired Calm Ivory Pill Header */}
      <header className="sticky top-3 z-40 w-full px-3 sm:px-6">
        <div className="mx-auto flex h-14 sm:h-16 w-full max-w-6xl items-center justify-between gap-4 rounded-[12px] border border-[#2B2927]/10 bg-[#FCFBF4]/92 px-4 sm:px-6 shadow-[0_6px_28px_rgba(43,41,39,0.06)] backdrop-blur-md dark:border-white/10 dark:bg-[#1D1C19]/92">
          <Link to="/" aria-label="TyloSolution Home" className="shrink-0">
            <BrandLogo badgeText="Portal" />
          </Link>

          {/* Center Clean Navigation */}
          <nav className="hidden items-center gap-7 xl:flex" aria-label="Primary Navigation">
            {NAV_LINKS.map((item) => (
              <NavItemLink key={item.label} {...item} />
            ))}
          </nav>

          {/* Right Actions */}
          <div className="hidden items-center gap-3 xl:flex shrink-0">
            <button
              type="button"
              onClick={toggle}
              aria-label="Toggle theme"
              className="rounded-[8px] border border-[#2B2927]/15 p-2 text-[#2B2927]/80 transition-colors hover:border-[#62644E] hover:text-[#62644E] dark:border-white/15 dark:text-white/80"
            >
              {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
            <Link
              to="/officer/login"
              className="whitespace-nowrap px-2.5 py-1.5 text-sm font-medium text-[#2B2927]/75 transition-colors hover:text-[#2B2927] dark:text-white/75 dark:hover:text-white"
            >
              Officer login
            </Link>
            <Link
              to="/student/login"
              className="btn-primary whitespace-nowrap px-4 py-2 text-sm"
            >
              Student portal
            </Link>
          </div>

          {/* Mobile & Tablet Hamburger Trigger */}
          <div className="flex items-center gap-2 xl:hidden shrink-0">
            <button
              type="button"
              onClick={toggle}
              aria-label="Toggle theme"
              className="rounded-[8px] border border-[#2B2927]/15 p-2 text-[#2B2927] dark:border-white/15 dark:text-white"
            >
              {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
            <button
              type="button"
              onClick={() => setMenuOpen(true)}
              className="inline-flex items-center gap-1.5 rounded-[8px] border border-[#2B2927]/15 bg-white px-3 py-2 text-xs font-medium text-[#2B2927] dark:border-white/15 dark:bg-[#22211E] dark:text-white"
              aria-label="Open navigation menu"
              aria-expanded={menuOpen}
            >
              <Menu className="h-4 w-4" />
              <span className="hidden sm:inline">Menu</span>
            </button>
          </div>
        </div>
      </header>

      {/* Mobile / Tablet Slide-Over Drawer */}
      {menuOpen && (
        <div className="fixed inset-0 z-50 xl:hidden" role="dialog" aria-modal="true" aria-label="Mobile Navigation">
          <div
            className="fixed inset-0 bg-[#2B2927]/60 backdrop-blur-sm transition-opacity"
            onClick={() => setMenuOpen(false)}
          />
          <aside className="fixed inset-y-0 right-0 flex w-full max-w-xs sm:max-w-sm flex-col border-l border-[#2B2927]/10 bg-[#F2EFE5] shadow-2xl dark:border-white/15 dark:bg-[#141412]">
            <div className="flex h-16 items-center justify-between border-b border-[#2B2927]/10 px-5 dark:border-white/15">
              <BrandLogo />
              <button
                type="button"
                onClick={() => setMenuOpen(false)}
                className="rounded-[8px] border border-[#2B2927]/15 bg-[#FCFBF4] p-2 text-[#2B2927] hover:border-[#62644E] dark:border-white/15 dark:bg-[#22211E] dark:text-white"
                aria-label="Close navigation menu"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <nav className="flex-1 overflow-y-auto px-5 py-6">
              <p className="mb-3 eyebrow-mono">Navigation</p>
              <div className="divide-y divide-[#2B2927]/10 dark:divide-white/10">
                {ALL_MOBILE_LINKS.map((item) =>
                  item.to.startsWith('/#') ? (
                    <a
                      key={item.label}
                      href={item.to}
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center justify-between py-3.5 text-sm font-medium text-[#2B2927] transition-colors hover:text-[#62644E] dark:text-[#F2EFE5] dark:hover:text-[#A3A68B]"
                    >
                      <span>{item.label}</span>
                      <ArrowUpRight className="h-3.5 w-3.5 opacity-45" />
                    </a>
                  ) : (
                    <Link
                      key={item.label}
                      to={item.to}
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center justify-between py-3.5 text-sm font-medium text-[#2B2927] transition-colors hover:text-[#62644E] dark:text-[#F2EFE5] dark:hover:text-[#A3A68B]"
                    >
                      <span>{item.label}</span>
                      <ArrowUpRight className="h-3.5 w-3.5 opacity-45" />
                    </Link>
                  )
                )}
              </div>
            </nav>

            <div className="space-y-3 border-t border-[#2B2927]/10 bg-[#FCFBF4] p-5 dark:border-white/15 dark:bg-[#1D1C19]">
              <p className="eyebrow-mono">Account Portals</p>
              <Link to="/student/login" onClick={() => setMenuOpen(false)} className="btn-primary w-full py-3">
                Student Portal
              </Link>
              <Link to="/officer/login" onClick={() => setMenuOpen(false)} className="btn-secondary w-full py-3">
                Officer Login
              </Link>
            </div>
          </aside>
        </div>
      )}

      <main className="relative z-10 flex-1 w-full min-w-0 pt-2">
        <Outlet />
      </main>

      {/* Attractive Classical Architectural Footer inspired by Ouro Labs */}
      <footer className="relative z-10 mt-16 w-full border-t border-[#2B2927]/15 bg-[#1B1A18] text-[#F2EFE5]">
        <div className="mx-auto max-w-7xl px-4 pt-16 pb-12 sm:px-6 sm:pt-20 lg:px-8">
          {/* Upper Classical 2-Column Statement */}
          <div className="grid gap-10 pb-14 lg:grid-cols-12 lg:items-end">
            <div className="lg:col-span-5 space-y-5">
              <div className="inline-flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-[8px] border border-white/15 bg-white/[0.06] text-white">
                  <span className="font-serif italic text-xl">T</span>
                </div>
                <div>
                  <span className="block font-serif italic text-2xl text-white">TyloSolution</span>
                  <span className="block font-mono text-[10px] uppercase tracking-[0.16em] text-[#A3A68B]">
                    Bengaluru · India
                  </span>
                </div>
              </div>
              <p className="max-w-sm text-sm leading-relaxed text-white/65">
                Structured engineering internships anchored by rubric-scored deliverables, isolated evaluation officers,
                and public QR credential verification.
              </p>
            </div>

            <div className="lg:col-span-7 lg:pl-12">
              <p className="font-serif text-3xl sm:text-4xl lg:text-5xl font-normal leading-[1.1] tracking-[-0.02em] text-white">
                Cultivating verifiable engineering talent through structured rigour.
              </p>
              <div className="mt-7 flex flex-wrap gap-3">
                <Link
                  to="/internships"
                  className="inline-flex items-center gap-2 rounded-[8px] bg-[#62644E] px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[#7A7D62]"
                >
                  Explore internship tracks <ArrowUpRight className="h-4 w-4" />
                </Link>
                <Link
                  to="/verify"
                  className="inline-flex items-center gap-2 rounded-[8px] border border-white/20 px-5 py-2.5 text-sm font-medium text-white/90 transition-colors hover:border-white/50 hover:text-white"
                >
                  Verify a credential
                </Link>
              </div>
            </div>
          </div>

          {/* Classical Horizontal Index Grid */}
          <div className="grid gap-10 border-y border-white/15 py-12 sm:grid-cols-2 lg:grid-cols-4 lg:gap-12">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.16em] text-[#E8361E]">01 · Programmes</p>
              <ul className="mt-5 space-y-2.5 text-sm text-white/80">
                <li><Link to="/internships" className="transition-colors hover:text-white">Open Cohort Tracks</Link></li>
                <li><Link to="/verify" className="transition-colors hover:text-white">Public CID Lookup</Link></li>
                <li><Link to="/student/register" className="transition-colors hover:text-white">Student Registration</Link></li>
                <li><Link to="/student/login" className="transition-colors hover:text-white">Student Dashboard</Link></li>
              </ul>
            </div>

            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.16em] text-[#E8361E]">02 · Governance</p>
              <ul className="mt-5 space-y-2.5 text-sm text-white/80">
                <li><Link to="/privacy-policy" className="transition-colors hover:text-white">Privacy Policy</Link></li>
                <li><Link to="/terms" className="transition-colors hover:text-white">Terms of Service</Link></li>
                <li><Link to="/refund-policy" className="transition-colors hover:text-white">Refund Policy</Link></li>
                <li><Link to="/data-protection" className="transition-colors hover:text-white">Data Protection Notice</Link></li>
              </ul>
            </div>

            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.16em] text-[#E8361E]">03 · Evaluation</p>
              <p className="mt-5 text-sm leading-relaxed text-white/65">
                Track evaluation officers operate within administrator-assigned cohorts with complete rubric auditability.
              </p>
              <Link
                to="/officer/login"
                className="mt-4 inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-[0.1em] text-[#E5E8CF] hover:text-white hover:underline"
              >
                Officer Portal <ArrowUpRight className="h-3.5 w-3.5" />
              </Link>
            </div>

            <div>
              <p className="font-mono text-[10px] uppercase tracking-[0.16em] text-[#E8361E]">04 · Admissions</p>
              <ul className="mt-5 space-y-2.5 text-sm text-white/80">
                <li>admissions@tylosolution.org</li>
                <li>+91 80 4120 8890</li>
                <li className="text-white/55">Mon – Sat · 09:30 AM – 06:30 PM IST</li>
              </ul>
            </div>
          </div>

          <div className="flex flex-col items-start justify-between gap-4 pt-8 text-xs text-white/50 sm:flex-row sm:items-center">
            <p>© {new Date().getFullYear()} TyloSolution. All rights reserved.</p>
            <div className="flex flex-wrap gap-6 font-mono text-[11px] uppercase tracking-[0.08em]">
              <Link to="/verify" className="hover:text-white">Verification Registry</Link>
              <Link to="/terms" className="hover:text-white">Terms</Link>
              <Link to="/privacy-policy" className="hover:text-white">Privacy</Link>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}
