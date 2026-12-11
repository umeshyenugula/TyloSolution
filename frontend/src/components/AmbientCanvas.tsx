import React from 'react';

/**
 * Clean, minimal ambient backdrop maintaining calm parchment freshness
 * with barely-perceptible warm lighting depth and zero visual noise.
 */
export function AmbientCanvas({ className = '' }: { className?: string }) {
  return (
    <div className={`pointer-events-none absolute inset-0 overflow-hidden ${className}`} aria-hidden="true">
      <div
        className="absolute -top-32 left-1/2 h-[420px] w-[760px] -translate-x-1/2 rounded-full opacity-55 blur-3xl dark:opacity-25"
        style={{
          background:
            'radial-gradient(ellipse at center, rgba(235, 231, 218, 0.9) 0%, rgba(242, 239, 229, 0) 72%)',
        }}
      />
      <div
        className="absolute bottom-0 right-1/4 h-[260px] w-[520px] rounded-full opacity-35 blur-3xl dark:opacity-15"
        style={{
          background:
            'radial-gradient(ellipse at center, rgba(98, 100, 78, 0.14) 0%, rgba(98, 100, 78, 0) 72%)',
        }}
      />
    </div>
  );
}
