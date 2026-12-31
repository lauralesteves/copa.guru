export type Medal = 'gold' | 'silver' | 'bronze';

/** Medal of the top 3 ranks, null for everyone else. */
export function medalFor(rank: number): Medal | null {
  if (rank === 1) return 'gold';
  if (rank === 2) return 'silver';
  if (rank === 3) return 'bronze';
  return null;
}

/** Tailwind classes of each medal: row accent, card border and rank badge. */
export const MEDAL_STYLES: Record<
  Medal,
  { row: string; border: string; badge: string }
> = {
  gold: {
    row: 'border-amber-300/60 bg-amber-300/10',
    border: 'border-amber-300/60',
    badge: 'bg-amber-300 text-copa-dark',
  },
  silver: {
    row: 'border-slate-300/50 bg-slate-300/10',
    border: 'border-slate-300/50',
    badge: 'bg-slate-300 text-copa-dark',
  },
  bronze: {
    row: 'border-orange-400/50 bg-orange-400/10',
    border: 'border-orange-400/50',
    badge: 'bg-orange-400 text-copa-dark',
  },
};

/** Replaces `{key}` placeholders of a translation string. */
export function interpolate(
  template: string,
  values: Record<string, string | number>,
): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) =>
    key in values ? String(values[key]) : match,
  );
}

export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return '?';
  const first = parts[0][0] ?? '';
  const last = parts.length > 1 ? (parts[parts.length - 1][0] ?? '') : '';
  return (first + last).toUpperCase();
}

export function isAbortError(err: unknown): boolean {
  return err instanceof DOMException && err.name === 'AbortError';
}
