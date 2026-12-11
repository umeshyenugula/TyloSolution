import React, { useEffect, useRef, useState } from 'react';

/**
 * Architectural vertical hairline overlay spanning the warm stone canvas,
 * mirroring brikken.co's 5-column Swiss studio structural guides.
 */
export function ArchitecturalGrid() {
  return (
    <div
      className="pointer-events-none fixed inset-0 z-0 mx-auto max-w-7xl px-4 sm:px-6 lg:px-8"
      aria-hidden="true"
    >
      <div className="grid h-full w-full grid-cols-2 sm:grid-cols-4 lg:grid-cols-5 border-x border-black/[0.05] dark:border-white/[0.05]">
        <div className="border-r border-black/[0.05] dark:border-white/[0.05]" />
        <div className="hidden sm:block border-r border-black/[0.05] dark:border-white/[0.05]" />
        <div className="hidden sm:block border-r border-black/[0.05] dark:border-white/[0.05]" />
        <div className="hidden lg:block border-r border-black/[0.05] dark:border-white/[0.05]" />
      </div>
    </div>
  );
}

/**
 * Scroll-triggered smooth reveal block matching brikken.co's eased upward rise.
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
      { threshold: 0.08, rootMargin: '0px 0px -32px 0px' }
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
 * Progressive scroll-scrubbed word illumination where editorial copy transitions
 * from muted ink to crisp full ink as the element traverses the viewport.
 */
export function ScrollScrubText({
  text,
  className = '',
}: {
  text: string;
  className?: string;
}) {
  const ref = useRef<HTMLParagraphElement | null>(null);
  const [progress, setProgress] = useState(0.35);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    const update = () => {
      const rect = el.getBoundingClientRect();
      const vh = window.innerHeight || 800;
      // Start illuminating as it enters lower 88%, complete near upper 32%
      const raw = (vh * 0.88 - rect.top) / (vh * 0.56);
      setProgress(Math.max(0.18, Math.min(1, raw)));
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
        const lit = progress >= threshold * 0.92;
        return (
          <span
            key={`${idx}-${word}`}
            className={`inline-block transition-colors duration-300 ${
              lit ? 'text-black dark:text-white' : 'text-black/25 dark:text-white/25'
            }`}
          >
            {word}
            {idx < words.length - 1 ? '\u00A0' : ''}
          </span>
        );
      })}
    </p>
  );
}
