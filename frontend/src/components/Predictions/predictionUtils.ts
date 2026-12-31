import type { Translations } from '../../i18n/translations';
import type {
  MatchDTO,
  MatchPredictionDTO,
  MatchStage,
  PredictionInputDTO,
  RejectionCode,
} from '../../types/api';

export const MAX_GOALS = 99;

/** Score as typed: empty strings are goals not filled in yet. */
export interface PredictionDraft {
  goals1: string;
  goals2: string;
}

/** Prediction stored on the backend. */
export interface SavedPrediction {
  goals1: number;
  goals2: number;
  points: number | null;
}

/** Records are keyed by match number. */
export type Drafts = Record<number, PredictionDraft>;
export type SavedPredictions = Record<number, SavedPrediction>;

/**
 * What a match card shows. Only 'open' is editable:
 * - undecided: knockout slot whose teams are not known yet
 * - awaiting: started (or closed by the backend), no final result
 * - scoring: finished, points not calculated yet
 * - exact, correct, wrong: finished and scored
 * - missed: finished without a prediction
 */
export type CardState =
  | 'open'
  | 'undecided'
  | 'awaiting'
  | 'postponed'
  | 'cancelled'
  | 'scoring'
  | 'exact'
  | 'correct'
  | 'wrong'
  | 'missed';

/**
 * Mirrors the backend rule: predictions close when the match is no longer
 * SCHEDULED or its date has passed. Undecided matches (empty team codes) are
 * also closed here, since there is nothing to predict yet.
 */
export function isOpen(match: MatchDTO, now: number): boolean {
  return (
    match.status === 'SCHEDULED' &&
    Date.parse(match.date) > now &&
    hasTeams(match)
  );
}

export function hasTeams(match: MatchDTO): boolean {
  return !!match.team1 && !!match.team2;
}

export function cardState(
  match: MatchDTO,
  saved: SavedPrediction | undefined,
  now: number,
  closed = false,
): CardState {
  if (match.status === 'POSTPONED') return 'postponed';
  if (match.status === 'CANCELLED') return 'cancelled';
  if (
    match.status === 'FINISHED' &&
    match.goals1 !== null &&
    match.goals2 !== null
  ) {
    if (!saved) return 'missed';
    if (saved.points === null) return 'scoring';
    if (saved.points <= 0) return 'wrong';
    return saved.goals1 === match.goals1 && saved.goals2 === match.goals2
      ? 'exact'
      : 'correct';
  }
  if (match.status !== 'SCHEDULED' || Date.parse(match.date) <= now || closed) {
    return 'awaiting';
  }
  return hasTeams(match) ? 'open' : 'undecided';
}

/** Normalizes a typed score, or returns null when it is not 0 to 99. */
export function parseGoals(raw: string): string | null {
  const value = raw.trim();
  if (value === '') return '';
  if (!/^\d+$/.test(value)) return null;
  const goals = Number(value);
  return goals <= MAX_GOALS ? String(goals) : null;
}

export function toDraft(saved: SavedPrediction | undefined): PredictionDraft {
  return {
    goals1: saved ? String(saved.goals1) : '',
    goals2: saved ? String(saved.goals2) : '',
  };
}

/** Whether the draft differs from what is stored on the backend. */
export function isChanged(
  draft: PredictionDraft | undefined,
  saved: SavedPrediction | undefined,
): draft is PredictionDraft {
  if (!draft) return false;
  const stored = toDraft(saved);
  return draft.goals1 !== stored.goals1 || draft.goals2 !== stored.goals2;
}

export function isComplete(draft: PredictionDraft): boolean {
  return draft.goals1 !== '' && draft.goals2 !== '';
}

export function toInput(
  matchNumber: number,
  draft: PredictionDraft,
): PredictionInputDTO {
  return {
    matchNumber,
    goals1: Number(draft.goals1),
    goals2: Number(draft.goals2),
  };
}

// Sections

export type Grouping = 'date' | 'group';

export interface MatchSection {
  key: string;
  matches: MatchDTO[];
}

/** Matches by local calendar day (key YYYY-MM-DD), in kickoff order. */
export function sectionsByDate(
  matches: MatchDTO[],
  timeZone?: string,
): MatchSection[] {
  const day = new Intl.DateTimeFormat('en-CA', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    timeZone,
  });
  const sorted = [...matches].sort(
    (a, b) =>
      Date.parse(a.date) - Date.parse(b.date) || a.matchNumber - b.matchNumber,
  );
  return collect(sorted, (match) => day.format(new Date(match.date)));
}

const KNOCKOUT_STAGES: MatchStage[] = [
  'ROUND_OF_32',
  'ROUND_OF_16',
  'QUARTER_FINALS',
  'SEMI_FINALS',
  'THIRD_PLACE',
  'FINAL',
];

/** Matches by group (keys "A" to "L"), then by knockout stage. */
export function sectionsByGroup(matches: MatchDTO[]): MatchSection[] {
  const order = (match: MatchDTO) =>
    match.stage === 'GROUP_STAGE'
      ? `0${match.group ?? ''}`
      : `1${KNOCKOUT_STAGES.indexOf(match.stage)}`;
  const sorted = [...matches].sort(
    (a, b) =>
      order(a).localeCompare(order(b)) ||
      Date.parse(a.date) - Date.parse(b.date) ||
      a.matchNumber - b.matchNumber,
  );
  return collect(sorted, (match) =>
    match.stage === 'GROUP_STAGE' ? (match.group ?? '') : match.stage,
  );
}

function collect(
  matches: MatchDTO[],
  keyOf: (match: MatchDTO) => string,
): MatchSection[] {
  const sections = new Map<string, MatchDTO[]>();
  for (const match of matches) {
    const key = keyOf(match);
    const section = sections.get(key);
    if (section) section.push(match);
    else sections.set(key, [match]);
  }
  return [...sections].map(([key, items]) => ({ key, matches: items }));
}

// Predictions of a match

/** Match number of a /palpites/jogo/:id URL, or null when it is not one. */
export function parseMatchNumber(raw: string | undefined): number | null {
  return raw && /^0*[1-9]\d{0,5}$/.test(raw) ? Number(raw) : null;
}

/** Best predictions first, then by name. Unscored ones go last. */
export function sortByPoints(
  predictions: MatchPredictionDTO[],
): MatchPredictionDTO[] {
  return [...predictions].sort(
    (a, b) =>
      (b.prediction.points ?? -1) - (a.prediction.points ?? -1) ||
      a.userName.localeCompare(b.userName),
  );
}

// Texts

export function stageLabel(match: MatchDTO, t: Translations): string {
  switch (match.stage) {
    case 'GROUP_STAGE':
      return `${t.globe.group} ${match.group ?? ''}`.trim();
    case 'ROUND_OF_32':
      return t.knockout.roundOf32;
    case 'ROUND_OF_16':
      return t.knockout.roundOf16;
    case 'QUARTER_FINALS':
      return t.knockout.quarters;
    case 'SEMI_FINALS':
      return t.knockout.semi;
    case 'THIRD_PLACE':
      return t.knockout.thirdPlace;
    case 'FINAL':
      return t.knockout.final;
  }
}

/** Translates a rejection by its code; the backend reason is English only. */
export function rejectionMessage(code: RejectionCode, t: Translations): string {
  // A code added to the backend later falls back to the generic message.
  return t.myPredictions.rejections[code] ?? t.myPredictions.rejectedUnknown;
}

export function plural(
  count: number,
  forms: { one: string; other: string },
): string {
  return (count === 1 ? forms.one : forms.other).replace(
    '{count}',
    String(count),
  );
}

// Draft storage

const DRAFTS_KEY = 'copa-guru-prediction-drafts';

/**
 * Unsaved scores live in sessionStorage, per user, so they survive a reload
 * and the new login after an expired session.
 */
export function loadDrafts(userId: string): Drafts {
  try {
    const parsed: unknown = JSON.parse(
      sessionStorage.getItem(`${DRAFTS_KEY}:${userId}`) ?? '{}',
    );
    const drafts: Drafts = {};
    for (const [key, value] of Object.entries(parsed ?? {})) {
      const goals1 = parseGoals(String(value?.goals1 ?? ''));
      const goals2 = parseGoals(String(value?.goals2 ?? ''));
      if (goals1 !== null && goals2 !== null) {
        drafts[Number(key)] = { goals1, goals2 };
      }
    }
    return drafts;
  } catch {
    return {};
  }
}

export function storeDrafts(userId: string, drafts: Drafts): void {
  try {
    const key = `${DRAFTS_KEY}:${userId}`;
    if (Object.keys(drafts).length === 0) sessionStorage.removeItem(key);
    else sessionStorage.setItem(key, JSON.stringify(drafts));
  } catch {
    // Storage unavailable: the drafts still live in memory.
  }
}
