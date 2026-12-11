import { describe, expect, it } from 'vitest';
import { formatCurrencyINR, formatDateIST } from './format';

describe('TyloSolution formatting helpers', () => {
  it('formats paise into INR currency', () => {
    const out = formatCurrencyINR(249900, 'INR');
    expect(out).toContain('2,499');
  });

  it('formats ISO date in IST or dash when empty', () => {
    expect(formatDateIST(undefined)).toBe('—');
    expect(formatDateIST('2026-06-15T10:00:00Z')).toContain('2026');
  });
});
