import React, { useState } from 'react';

export function BrandLogo({ compact = false, badgeText }: { compact?: boolean; badgeText?: string }) {
  const [imgError, setImgError] = useState(false);

  return (
    <div className="inline-flex items-center gap-2.5 select-none min-w-0">
      {/* Dedicated Website Logo Holder (loads /logo.png if present, or crisp architectural mark) */}
      <div className="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-[8px] border border-[#2B2927]/15 bg-[#FCFBF4] shadow-sm dark:border-white/15 dark:bg-[#22211E]">
        {!imgError ? (
          <img
            src="/logo.png"
            alt="TyloSolution Logo"
            className="h-full w-full object-contain p-1"
            onError={() => setImgError(true)}
          />
        ) : (
          <svg
            width="20"
            height="20"
            viewBox="0 0 28 28"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            className="h-5 w-5 text-[#2B2927] dark:text-[#F2EFE5]"
            aria-hidden="true"
          >
            <path d="M14 4.5L6 23.5M14 4.5L22 23.5" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" />
            <path d="M9 17C11.8 15.2 16.2 15.2 19 17" stroke="#62644E" strokeWidth="2" strokeLinecap="round" />
            <circle cx="14" cy="4.5" r="2" fill="#E8361E" />
          </svg>
        )}
      </div>
      {!compact && (
        <div className="flex items-center gap-2 min-w-0">
          <span className="font-serif italic text-xl sm:text-2xl tracking-[-0.02em] text-[#2B2927] dark:text-[#F2EFE5] truncate">
            TyloSolution
          </span>
          {badgeText && (
            <span className="hidden sm:inline-block rounded-full border border-[#2B2927]/20 px-2.5 py-0.5 font-sans text-[11px] font-medium text-[#2B2927]/75 dark:border-white/20 dark:text-white/75">
              {badgeText}
            </span>
          )}
        </div>
      )}
    </div>
  );
}

export function StatusBadge({ status }: { status: string }) {
  const s = (status || '').toUpperCase();
  let cls = 'bg-[#EBE7DA] text-[#2B2927] border border-[#2B2927]/15 dark:bg-white/10 dark:text-white dark:border-white/15';
  if (['ACCEPTED', 'ACTIVE', 'VALID', 'CAPTURED', 'COMPLETED', 'APPROVED', 'PROCESSED', 'PUBLISHED', 'RESOLVED', 'CLOSED', 'DIAMOND'].includes(s)) {
    cls = 'bg-[#62644E]/15 text-[#3F4231] border border-[#62644E]/30 dark:bg-[#7A7D62]/25 dark:text-[#DDE0CE] dark:border-[#7A7D62]/40';
  } else if (['REJECTED', 'REVOKED', 'FAILED', 'SUSPENDED', 'NOT_FOUND', 'NOT_QUALIFIED', 'DISPUTED'].includes(s)) {
    cls = 'bg-[#E8361E]/10 text-[#B32411] border border-[#E8361E]/25 dark:bg-[#E8361E]/20 dark:text-[#FF8A7A]';
  } else if (['OPEN', 'PAYMENT_PENDING', 'UNDER_REVIEW', 'SUBMITTED', 'RESUBMITTED', 'PENDING', 'IN_PROGRESS', 'GOLD'].includes(s)) {
    cls = 'bg-amber-600/10 text-amber-900 border border-amber-700/25 dark:bg-amber-500/20 dark:text-amber-300';
  } else if (['PAYMENT_SUCCESSFUL', 'EVALUATED', 'SILVER', 'BRONZE'].includes(s)) {
    cls = 'bg-[#2B2927]/10 text-[#2B2927] border border-[#2B2927]/20 dark:bg-white/15 dark:text-white';
  }
  return (
    <span className={`inline-block rounded-full px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-[0.06em] ${cls}`}>
      {s.replace(/_/g, ' ')}
    </span>
  );
}

export function LoadingPanel({ label = 'Loading records...' }: { label?: string }) {
  return (
    <div className="card-sharp p-8 text-center font-mono text-xs uppercase tracking-wider text-[#2B2927]/65 dark:text-white/65">
      <div className="mx-auto mb-3 h-5 w-5 animate-spin rounded-full border-2 border-[#62644E] border-t-transparent" />
      {label}
    </div>
  );
}

export function EmptyPanel({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div className="card-sharp p-8 text-center">
      <p className="font-serif text-2xl text-[#2B2927] dark:text-[#F2EFE5]">{title}</p>
      {subtitle && <p className="mt-1.5 text-sm text-[#2B2927]/65 dark:text-white/65">{subtitle}</p>}
    </div>
  );
}

export function ErrorBanner({ message }: { message: string }) {
  if (!message) return null;
  return (
    <div role="alert" className="rounded-[8px] border border-[#E8361E]/30 bg-[#E8361E]/10 px-4 py-3 text-sm text-[#A6210F] dark:text-[#FF8A7A]">
      {message}
    </div>
  );
}

export function PaginationBar({
  total,
  limit,
  offset,
  onOffsetChange,
}: {
  total: number;
  limit: number;
  offset: number;
  onOffsetChange: (nextOffset: number) => void;
}) {
  if (total <= 0) return null;
  const pageSize = Math.max(1, limit);
  const currentPage = Math.floor(offset / pageSize) + 1;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const start = offset + 1;
  const end = Math.min(total, offset + pageSize);

  return (
    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-charcoal/10 pt-3 text-xs dark:border-charcoal-border">
      <p className="font-mono text-[11px] text-charcoal/70 dark:text-white/70">
        Showing {start}–{end} of {total} (offset {offset}, limit {pageSize})
      </p>
      <div className="flex items-center gap-2">
        <button
          type="button"
          disabled={offset <= 0}
          onClick={() => onOffsetChange(Math.max(0, offset - pageSize))}
          className="btn-secondary px-3 py-1 text-xs disabled:opacity-40"
        >
          Previous
        </button>
        <span className="font-mono text-[11px]">
          Page {currentPage} / {totalPages}
        </span>
        <button
          type="button"
          disabled={offset + pageSize >= total}
          onClick={() => onOffsetChange(offset + pageSize)}
          className="btn-secondary px-3 py-1 text-xs disabled:opacity-40"
        >
          Next
        </button>
      </div>
    </div>
  );
}

export function ButtonSpinner({ className = 'h-3.5 w-3.5' }: { className?: string }) {
  return (
    <svg
      className={`animate-spin shrink-0 ${className}`}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" />
      <path
        className="opacity-90"
        fill="currentColor"
        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
      />
    </svg>
  );
}

interface ActionButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  loading?: boolean;
  loadingText?: string;
}

export function ActionButton({
  loading = false,
  loadingText,
  disabled,
  children,
  className = 'btn-primary',
  ...rest
}: ActionButtonProps) {
  return (
    <button
      disabled={loading || disabled}
      aria-busy={loading}
      className={`${className} ${loading ? 'cursor-wait' : ''}`}
      {...rest}
    >
      {loading && <ButtonSpinner />}
      <span>{loading && loadingText ? loadingText : children}</span>
    </button>
  );
}
