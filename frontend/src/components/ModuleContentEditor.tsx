import React, { useState } from 'react';
import { Code2, Eye } from 'lucide-react';

/** Lightweight client defense-in-depth sanitizer (backend SanitizeHTML already enforces security). */
export function sanitizeClientHTML(raw: string): string {
  return (raw || '')
    .replace(/<\s*(script|style|iframe|object|embed|form|meta|link)\b[^>]*>[\s\S]*?<\s*\/\s*\1\s*>/gi, '')
    .replace(/<\s*(script|style|iframe|object|embed|form|meta|link)\b[^>]*\/?>/gi, '')
    .replace(/\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '')
    .replace(/javascript:/gi, '#');
}

export function ModuleContentRenderer({ html, fallbackText }: { html?: string; fallbackText?: string }) {
  const content = (html || '').trim();
  if (!content) {
    return <p className="text-sm leading-relaxed whitespace-pre-line">{fallbackText || 'No learning content added yet.'}</p>;
  }
  return (
    <div
      className="module-prose text-sm leading-relaxed"
      dangerouslySetInnerHTML={{ __html: sanitizeClientHTML(content) }}
    />
  );
}

const SNIPPETS: Array<{ label: string; snippet: string }> = [
  { label: 'H2', snippet: '\n<h2>Section Heading</h2>\n' },
  { label: 'H3', snippet: '\n<h3>Subheading</h3>\n' },
  { label: 'Paragraph', snippet: '<p>Write lesson explanation here...</p>\n' },
  { label: 'Bold', snippet: '<strong>important concept</strong>' },
  { label: 'Bullets', snippet: '\n<ul>\n  <li>Key point 1</li>\n  <li>Key point 2</li>\n</ul>\n' },
  { label: 'Code', snippet: '\n<pre><code>// example snippet</code></pre>\n' },
  { label: 'Callout', snippet: '\n<blockquote><strong>Note:</strong> Important guidance for learners.</blockquote>\n' },
];

export function ModuleContentEditor({
  value,
  onChange,
}: {
  value: string;
  onChange: (next: string) => void;
}) {
  const [preview, setPreview] = useState(false);

  return (
    <div className="space-y-2 border border-charcoal/15 p-3 dark:border-charcoal-border">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-charcoal/10 pb-2 dark:border-charcoal-border">
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="text-[11px] font-bold uppercase tracking-wider text-maroon dark:text-gold mr-1">
            HTML / Text Content
          </span>
          {!preview &&
            SNIPPETS.map((s) => (
              <button
                key={s.label}
                type="button"
                onClick={() => onChange(value + s.snippet)}
                className="border border-charcoal/20 px-2 py-0.5 text-[11px] font-semibold hover:border-maroon dark:border-charcoal-border"
              >
                +{s.label}
              </button>
            ))}
        </div>
        <button
          type="button"
          onClick={() => setPreview((p) => !p)}
          className="inline-flex items-center gap-1.5 border border-maroon px-2.5 py-1 text-[11px] font-semibold text-maroon hover:bg-maroon hover:text-white dark:text-gold dark:border-gold"
        >
          {preview ? <><Code2 className="h-3.5 w-3.5" /> Edit HTML</> : <><Eye className="h-3.5 w-3.5" /> Preview</>}
        </button>
      </div>

      {preview ? (
        <div className="min-h-[160px] bg-neutral-bg p-4 dark:bg-charcoal">
          <ModuleContentRenderer html={value} fallbackText="Nothing to preview yet." />
        </div>
      ) : (
        <textarea
          rows={7}
          placeholder="Enter HTML or plain text learning content (e.g. <h2>Lesson Title</h2><p>Explanation...</p><ul><li>Point 1</li></ul>)..."
          className="input-field font-mono text-xs"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      )}
    </div>
  );
}
