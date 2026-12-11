import React, { useEffect, useState } from 'react';
import { Link, Outlet } from 'react-router-dom';
import { ArrowUpRight, Menu, Moon, Sun, X } from 'lucide-react';
import { BrandLogo } from '../components/UI';
import { ArchitecturalGrid } from '../components/MotionPrimitives';
import { useTheme } from '../hooks/useTheme';

const LEFT_LINKS = [
  { label: 'About', to: '/#about' },
  { label: 'Tracks', to: '/internships' },
  { label: 'Approach', to: '/#approach' },
];

const RIGHT_LINKS = [
  { label: 'Verify', to: '/verify' },
  { label: 'Contact', to: '/#contact' },
];

const ALL_MOBILE_LINKS = [
  { label: 'Home', to: '/#top' },
  { label: 'About Us', to: '/#about' },
  { label: 'Programmes', to: '/#programmes' },
  { label: 'Internships', to: '/internships' },
  { label: 'Approach', to: '/#approach' },
  { label: 'Verify Certificate', to: '/verify' },
  { label: 'Contact', to: '/#contact' },
];

function NavItemLink({ label, to }: { label: string; to: string }) {
  const cls =
    'whitespace-nowrap font-mono text-[11px] font-medium uppercase tracking-[0.1em] text-black/70 transition-colors hover:text-[#0009F2] dark:text-white/75 dark:hover:text-[#9AA1FF]';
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
    <div className="relative min-h-screen w-full overflow-x-hidden flex flex-col bg-[#EEECE9] text-black dark:bg-[#0A0A0A] dark:text-[#F5F4F0]">
      <ArchitecturalGrid />

      {/* Brikken-inspired Centered Floating Capsule Header */}
      <header className="sticky top-3 z-40 w-full px-3 sm:px-6">
        <div className="mx-auto flex h-14 sm:h-16 w-full max-w-6xl items-center justify-between gap-3 rounded-[10px] border border-black/10 bg-white/95 px-4 sm:px-6 shadow-[0_8px_30px_rgba(0,0,0,0.06)] backdrop-blur-md dark:border-white/15 dark:bg-[#141414]/95">
          {/* Desktop Left Mono Links */}
          <nav className="hidden items-center gap-5 xl:flex" aria-label="Primary Navigation Left">
            {LEFT_LINKS.map((item) => (
              <NavItemLink key={item.label} {...item} />
            ))}
          </nav>

          {/* Center Brand Mark on Desktop, Left on Mobile/Tablet */}
          <Link to="/" aria-label="TyloSolution Home" className="shrink-0">
            <BrandLogo />
          </Link>

          {/* Desktop Right Mono Links & Actions */}
          <div className="hidden items-center gap-4 xl:flex shrink-0">
            {RIGHT_LINKS.map((item) => (
              <NavItemLink key={item.label} {...item} />
            ))}
            <span className="h-4 w-px bg-black/10 dark:bg-white/15" aria-hidden="true" />
            <button
              type="button"
              onClick={toggle}
              aria-label="Toggle theme"
              className="rounded-[5px] border border-black/15 p-1.5 text-black transition-colors hover:border-[#0009F2] hover:text-[#0009F2] dark:border-white/15 dark:text-white"
            >
              {dark ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
            </button>
            <Link
              to="/officer/login"
              className="whitespace-nowrap rounded-[5px] border border-black/20 px-3 py-1.5 font-mono text-[11px] font-medium uppercase tracking-[0.08em] text-black transition-colors hover:border-[#0009F2] hover:text-[#0009F2] dark:border-white/20 dark:text-white"
            >
              Officer
            </Link>
            <Link
              to="/student/login"
              className="btn-primary whitespace-nowrap px-3.5 py-1.5 text-[11px]"
            >
              Student Login
            </Link>
          </div>

          {/* Mobile & Tablet Hamburger Trigger */}
          <div className="flex items-center gap-2 xl:hidden shrink-0">
            <button
              type="button"
              onClick={toggle}
              aria-label="Toggle theme"
              className="rounded-[5px] border border-black/15 p-2 text-black dark:border-white/15 dark:text-white"
            >
              {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
            <button
              type="button"
              onClick={() => setMenuOpen(true)}
              className="inline-flex items-center gap-1.5 rounded-[5px] border border-black/20 bg-white px-3 py-2 font-mono text-[11px] font-medium uppercase tracking-wider text-black dark:border-white/20 dark:bg-[#141414] dark:text-white"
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
            className="fixed inset-0 bg-black/60 backdrop-blur-sm transition-opacity"
            onClick={() => setMenuOpen(false)}
          />
          <aside className="fixed inset-y-0 right-0 flex w-full max-w-xs sm:max-w-sm flex-col border-l border-black/10 bg-[#EEECE9] shadow-2xl dark:border-white/15 dark:bg-[#0A0A0A]">
            <div className="flex h-16 items-center justify-between border-b border-black/10 px-5 dark:border-white/15">
              <BrandLogo />
              <button
                type="button"
                onClick={() => setMenuOpen(false)}
                className="rounded-[5px] border border-black/15 bg-white p-2 text-black hover:border-[#0009F2] dark:border-white/15 dark:bg-[#141414] dark:text-white"
                aria-label="Close navigation menu"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <nav className="flex-1 overflow-y-auto px-5 py-6">
              <p className="mb-3 font-mono text-[10px] font-semibold uppercase tracking-[0.2em] text-black/45 dark:text-white/45">
                Navigation
              </p>
              <div className="divide-y divide-black/10 dark:divide-white/10">
                {ALL_MOBILE_LINKS.map((item) =>
                  item.to.startsWith('/#') ? (
                    <a
                      key={item.label}
                      href={item.to}
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center justify-between py-3.5 text-sm font-medium text-black transition-colors hover:text-[#0009F2] dark:text-white dark:hover:text-[#9AA1FF]"
                    >
                      <span>{item.label}</span>
                      <ArrowUpRight className="h-3.5 w-3.5 opacity-45" />
                    </a>
                  ) : (
                    <Link
                      key={item.label}
                      to={item.to}
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center justify-between py-3.5 text-sm font-medium text-black transition-colors hover:text-[#0009F2] dark:text-white dark:hover:text-[#9AA1FF]"
                    >
                      <span>{item.label}</span>
                      <ArrowUpRight className="h-3.5 w-3.5 opacity-45" />
                    </Link>
                  )
                )}
              </div>
            </nav>

            <div className="space-y-3 border-t border-black/10 bg-white p-5 dark:border-white/15 dark:bg-[#141414]">
              <p className="font-mono text-[10px] font-semibold uppercase tracking-[0.2em] text-black/50 dark:text-white/50">
                Portals
              </p>
              <Link
                to="/student/login"
                onClick={() => setMenuOpen(false)}
                className="btn-primary w-full py-3"
              >
                Student Login
              </Link>
              <Link
                to="/officer/login"
                onClick={() => setMenuOpen(false)}
                className="btn-secondary w-full py-3"
              >
                Officer Login
              </Link>
            </div>
          </aside>
        </div>
      )}

      <main className="relative z-10 flex-1 w-full min-w-0 pt-3">
        <Outlet />
      </main>

      {/* Brikken-inspired Full-Bleed Electric Cobalt Footer */}
      <footer className="relative z-10 w-full overflow-hidden bg-[#0009F2] text-white">
        <div className="h-px w-full bg-white/30 cobalt-sweep-line" />

        <div className="mx-auto max-w-7xl px-4 pt-16 pb-10 sm:px-6 sm:pt-24 lg:px-8">
          {/* Top Signature Split Statement */}
          <div className="grid gap-10 border-b border-white/20 pb-14 lg:grid-cols-12 lg:items-end">
            <div className="lg:col-span-5">
              <p className="font-mono text-[11px] uppercase tracking-[0.18em] text-white/70">
                Ready when you are
              </p>
              <p className="mt-3 font-heading text-3xl sm:text-4xl lg:text-5xl font-medium tracking-[-0.03em] leading-[1.05]">
                Have skills worth building? Let&apos;s certify them properly.
              </p>
            </div>
            <div className="lg:col-span-7 lg:pl-12">
              <p className="max-w-xl text-base leading-relaxed text-white/85">
                Whether you are enrolling in an engineering cohort, coordinating university outcomes, or verifying an
                academic achievement ID, every record runs on isolated governance and cryptographic integrity.
              </p>
              <div className="mt-7 flex flex-wrap gap-3">
                <Link
                  to="/internships"
                  className="inline-flex items-center gap-2 rounded-[5px] bg-white px-5 py-3 font-mono text-xs font-medium uppercase tracking-[0.1em] text-[#0009F2] transition-transform duration-200 hover:-translate-y-0.5"
                >
                  Explore Tracks <ArrowUpRight className="h-3.5 w-3.5" />
                </Link>
                <Link
                  to="/verify"
                  className="inline-flex items-center gap-2 rounded-[5px] border border-white/35 px-5 py-3 font-mono text-xs font-medium uppercase tracking-[0.1em] text-white transition-colors hover:bg-white/10"
                >
                  Verify a Credential
                </Link>
              </div>
            </div>
          </div>

          {/* 4-Column Architectural Links */}
          <div className="grid gap-10 py-14 sm:grid-cols-2 lg:grid-cols-4 lg:gap-12">
            <div>
              <h4 className="font-mono text-[11px] uppercase tracking-[0.18em] text-white/65">Programmes</h4>
              <ul className="mt-5 space-y-3 text-sm text-white/90">
                <li><Link to="/internships" className="transition-opacity hover:opacity-70">Internship Tracks</Link></li>
                <li><Link to="/verify" className="transition-opacity hover:opacity-70">Certificate Verification</Link></li>
                <li><Link to="/student/register" className="transition-opacity hover:opacity-70">Student Registration</Link></li>
                <li><Link to="/student/login" className="transition-opacity hover:opacity-70">Student Portal</Link></li>
              </ul>
            </div>

            <div>
              <h4 className="font-mono text-[11px] uppercase tracking-[0.18em] text-white/65">Governance &amp; Legal</h4>
              <ul className="mt-5 space-y-3 text-sm text-white/90">
                <li><Link to="/privacy-policy" className="transition-opacity hover:opacity-70">Privacy Policy</Link></li>
                <li><Link to="/terms" className="transition-opacity hover:opacity-70">Terms and Conditions</Link></li>
                <li><Link to="/refund-policy" className="transition-opacity hover:opacity-70">Refund Policy</Link></li>
                <li><Link to="/data-protection" className="transition-opacity hover:opacity-70">Data Protection</Link></li>
              </ul>
            </div>

            <div>
              <h4 className="font-mono text-[11px] uppercase tracking-[0.18em] text-white/65">Admissions Office</h4>
              <ul className="mt-5 space-y-3 text-sm text-white/90">
                <li>admissions@tylosolution.org</li>
                <li>+91 80 4120 8890</li>
                <li className="text-white/70">Mon – Sat · 09:30 AM – 06:30 PM IST</li>
                <li className="text-white/70">Bengaluru, Karnataka, India</li>
              </ul>
            </div>

            <div>
              <h4 className="font-mono text-[11px] uppercase tracking-[0.18em] text-white/65">Evaluator Access</h4>
              <p className="mt-5 text-sm leading-relaxed text-white/80">
                Evaluator accounts are issued exclusively by administrators with strict track-level authorization.
              </p>
              <Link
                to="/officer/login"
                className="mt-4 inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-[0.12em] text-white underline underline-offset-4 hover:opacity-80"
              >
                Officer Portal <ArrowUpRight className="h-3.5 w-3.5" />
              </Link>
            </div>
          </div>

          {/* Signature Giant Mixed-Case Brand Wordmark */}
          <div className="pt-4 pb-6 select-none overflow-hidden">
            <p className="font-sans font-medium tracking-[-0.045em] leading-[0.9] text-[clamp(3.25rem,13.5vw,12rem)] text-white">
              TyloSolution
            </p>
          </div>

          <div className="flex flex-col items-start justify-between gap-4 border-t border-white/25 pt-6 font-mono text-[11px] uppercase tracking-[0.1em] text-white/75 sm:flex-row sm:items-center">
            <p>© {new Date().getFullYear()} <span className="normal-case">TyloSolution</span> · All Rights Reserved</p>
            <p>Argon2id · Server Sessions · Tamper-Evident Credentials</p>
          </div>
        </div>
      </footer>
    </div>
  );
}
