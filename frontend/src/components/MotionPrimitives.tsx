import React, { useEffect, useRef, useState } from 'react';

/**
 * Subtle warm parchment architectural hairlines inspired by Vestris & Ouro Labs.
 */
export function ArchitecturalGrid() {
  return (
    <div
      className="pointer-events-none fixed inset-0 z-0 mx-auto max-w-7xl px-4 sm:px-6 lg:px-8"
      aria-hidden="true"
    >
      <div className="grid h-full w-full grid-cols-2 sm:grid-cols-4 border-x border-[#2B2927]/[0.045] dark:border-white/[0.045]">
        <div className="border-r border-[#2B2927]/[0.045] dark:border-white/[0.045]" />
        <div className="hidden sm:block border-r border-[#2B2927]/[0.045] dark:border-white/[0.045]" />
        <div className="hidden sm:block border-r border-[#2B2927]/[0.045] dark:border-white/[0.045]" />
      </div>
    </div>
  );
}

/**
 * Smooth scroll-triggered reveal wrapper matching Vestris's calm vertical settle.
 */
export function RevealSection({
  children,
  className = '',
  delayMs = 0,
}: {
  children: React.ReactNode;
  className?: string;
  delayMs?: number;
}) {
  const ref = useRef<HTMLDivElement | null>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el || typeof IntersectionObserver === 'undefined') {
      setVisible(true);
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          setVisible(true);
          observer.disconnect();
        }
      },
      { threshold: 0.08, rootMargin: '0px 0px -24px 0px' }
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      ref={ref}
      style={{ transitionDelay: `${delayMs}ms` }}
      className={`reveal-block ${visible ? 'is-visible' : ''} ${className}`}
    >
      {children}
    </div>
  );
}

/**
 * Vestris-style scroll-scrubbed editorial word illumination (faded slate/moss ink -> crisp full ink).
 */
export function ScrollScrubText({
  text,
  className = '',
  lightOnDark = false,
}: {
  text: string;
  className?: string;
  lightOnDark?: boolean;
}) {
  const ref = useRef<HTMLParagraphElement | null>(null);
  const [progress, setProgress] = useState(0.42);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    const update = () => {
      const rect = el.getBoundingClientRect();
      const vh = window.innerHeight || 800;
      const raw = (vh * 0.9 - rect.top) / (vh * 0.56);
      setProgress(Math.max(0.22, Math.min(1, raw)));
    };

    update();
    window.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update);
    return () => {
      window.removeEventListener('scroll', update);
      window.removeEventListener('resize', update);
    };
  }, []);

  const words = text.split(' ');

  return (
    <p ref={ref} className={className}>
      {words.map((word, idx) => {
        const threshold = idx / Math.max(1, words.length - 1);
        const lit = progress >= threshold * 0.9;
        const litCls = lightOnDark
          ? 'text-[#FCFBF4]'
          : 'text-[#2B2927] dark:text-[#F2EFE5]';
        const dimCls = lightOnDark
          ? 'text-[#FCFBF4]/35'
          : 'text-[#2B2927]/25 dark:text-white/25';

        return (
          <span
            key={`${idx}-${word}`}
            className={`inline-block transition-colors duration-300 ${lit ? litCls : dimCls}`}
          >
            {word}
            {idx < words.length - 1 ? '\u00A0' : ''}
          </span>
        );
      })}
    </p>
  );
}
