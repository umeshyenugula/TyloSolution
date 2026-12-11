import React from 'react';

export function BrandLogo({ compact = false, showSub = false }: { compact?: boolean; showSub?: boolean }) {
  return (
    <div className="inline-flex items-center gap-2 select-none min-w-0">
      <div className="flex h-7 w-7 sm:h-8 sm:w-8 shrink-0 items-center justify-center rounded-[5px] bg-[#0009F2] text-white">
        <span className="font-sans text-sm sm:text-base font-bold tracking-tight">T</span>
      </div>
      {!compact && (
        <div className="leading-none min-w-0">
          <span className="block font-sans text-base sm:text-lg font-bold tracking-[-0.03em] text-black dark:text-white truncate">
            TyloSolution
          </span>
          {showSub && (
            <span className="hidden sm:block font-mono text-[9px] uppercase tracking-[0.14em] text-black/50 dark:text-white/50">
              Internship Ecosystem
            </span>
          )}
        </div>
      )}
    </div>
  );
}

export function StatusBadge({ status }: { status: string }) {
  const s = (status || '').toUpperCase();
  let cls = 'bg-black/[0.06] text-black dark:bg-white/10 dark:text-white border border-black/10 dark:border-white/10';
  if (['ACCEPTED', 'ACTIVE', 'VALID', 'CAPTURED', 'COMPLETED', 'APPROVED', 'PROCESSED', 'PUBLISHED', 'DIAMOND'].includes(s)) {
    cls = 'bg-emerald-600/10 text-emerald-800 dark:bg-emerald-500/20 dark:text-emerald-300 border border-emerald-700/25';
  } else if (['REJECTED', 'REVOKED', 'FAILED', 'SUSPENDED', 'NOT_FOUND', 'NOT_QUALIFIED'].includes(s)) {
    cls = 'bg-red-600/10 text-red-800 dark:bg-red-500/20 dark:text-red-300 border border-red-700/25';
  } else if (['PAYMENT_PENDING', 'UNDER_REVIEW', 'SUBMITTED', 'RESUBMITTED', 'PENDING', 'IN_PROGRESS', 'GOLD'].includes(s)) {
    cls = 'bg-amber-500/15 text-amber-900 dark:bg-amber-400/20 dark:text-amber-300 border border-amber-600/30';
  } else if (['PAYMENT_SUCCESSFUL', 'EVALUATED', 'SILVER', 'BRONZE'].includes(s)) {
    cls = 'bg-[#0009F2]/10 text-[#0009F2] dark:bg-[#0009F2]/25 dark:text-[#9AA1FF] border border-[#0009F2]/25';
  }
  return (
    <span className={`inline-block rounded-[4px] px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.08em] ${cls}`}>
      {s.replace(/_/g, ' ')}
    </span>
  );
}

export function LoadingPanel({ label = 'Loading records...' }: { label?: string }) {
  return (
    <div className="card-sharp p-8 text-center font-mono text-xs uppercase tracking-wider text-black/65 dark:text-white/65">
      <div className="mx-auto mb-3 h-5 w-5 animate-spin rounded-full border-2 border-[#0009F2] border-t-transparent" />
      {label}
    </div>
  );
}

export function EmptyPanel({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div className="card-sharp p-8 text-center">
      <p className="font-heading text-lg font-semibold text-black dark:text-white">{title}</p>
      {subtitle && <p className="mt-1.5 text-sm text-black/60 dark:text-white/60">{subtitle}</p>}
    </div>
  );
}

export function ErrorBanner({ message }: { message: string }) {
  if (!message) return null;
  return (
    <div role="alert" className="rounded-[6px] border border-red-700/35 bg-red-600/10 px-4 py-3 text-sm text-red-800 dark:text-red-300">
      {message}
    </div>
  );
}
