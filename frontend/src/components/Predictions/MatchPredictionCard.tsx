import { type KeyboardEvent, memo, useId } from 'react';
import { Link } from 'react-router-dom';
import { getTeamByCode } from '../../data/teams';
import { useLocale } from '../../i18n/LocaleContext';
import type { MatchDTO, RejectionCode } from '../../types/api';
import { interpolate } from '../Leaderboard/leaderboardUtils';
import { Flag } from '../ui/Flag';
import {
  type CardState,
  MAX_GOALS,
  type PredictionDraft,
  type SavedPrediction,
  isChanged,
  isComplete,
  parseGoals,
  plural,
  rejectionMessage,
  stageLabel,
  toDraft,
} from './predictionUtils';

const STATE_STYLES: Record<CardState, { card: string; badge: string }> = {
  open: {
    card: 'border-white/10 bg-copa-purple',
    badge: 'bg-copa-blue/15 text-copa-blue',
  },
  undecided: {
    card: 'border-dashed border-white/15 bg-copa-purple/60',
    badge: 'bg-white/10 text-white/70',
  },
  awaiting: {
    card: 'border-amber-300/30 bg-copa-purple/60',
    badge: 'bg-amber-300/15 text-amber-300',
  },
  postponed: {
    card: 'border-white/10 bg-copa-purple/60',
    badge: 'bg-white/10 text-white/70',
  },
  cancelled: {
    card: 'border-white/10 bg-copa-purple/60',
    badge: 'bg-white/10 text-white/70',
  },
  scoring: {
    card: 'border-white/10 bg-copa-purple/60',
    badge: 'bg-white/10 text-white/70',
  },
  exact: {
    card: 'border-copa-green/60 bg-copa-green/10',
    badge: 'bg-copa-green text-copa-dark',
  },
  correct: {
    card: 'border-copa-green/30 bg-copa-green/5',
    badge: 'bg-copa-green/20 text-copa-green',
  },
  wrong: {
    card: 'border-copa-red/40 bg-copa-red/5',
    badge: 'bg-copa-red/10 text-copa-red',
  },
  missed: {
    card: 'border-white/10 bg-copa-purple/60',
    badge: 'bg-white/10 text-white/70',
  },
};

export function matchCardId(matchNumber: number): string {
  return `match-${matchNumber}`;
}

interface MatchPredictionCardProps {
  match: MatchDTO;
  state: CardState;
  saved?: SavedPrediction;
  draft?: PredictionDraft;
  rejection?: RejectionCode;
  onEdit: (matchNumber: number, change: Partial<PredictionDraft>) => void;
}

/** One match of /palpites: score inputs while open, the outcome afterwards. */
export const MatchPredictionCard = memo(function MatchPredictionCard({
  match,
  state,
  saved,
  draft,
  rejection,
  onEdit,
}: MatchPredictionCardProps) {
  const { t, basePath } = useLocale();
  const noteId = useId();
  const text = t.myPredictions;
  const styles = STATE_STYLES[state];
  const kickoff = new Date(match.date);
  const team1 = teamName(match.team1, t.groups.tbd);
  const team2 = teamName(match.team2, t.groups.tbd);
  const open = state === 'open';
  const value = draft ?? toDraft(saved);
  const changed = isChanged(draft, saved);

  let note: { tone: 'error' | 'info'; text: string } | null = null;
  if (changed && !open) {
    // Typed but not saved before the match closed.
    note = {
      tone: 'error',
      text: isComplete(draft)
        ? interpolate(text.lostDraft, { ...draft })
        : text.lostIncompleteDraft,
    };
  } else if (rejection) {
    note = { tone: 'error', text: rejectionMessage(rejection, t) };
  } else if (changed) {
    note = {
      tone: 'info',
      text: isComplete(draft) ? text.unsaved : text.incomplete,
    };
  }

  const venue = [match.stadium, match.city].filter(Boolean).join(', ');
  const showResult =
    match.status === 'FINISHED' &&
    match.goals1 !== null &&
    match.goals2 !== null;

  return (
    <li
      id={matchCardId(match.matchNumber)}
      data-testid="prediction-card"
      data-state={state}
      className={`scroll-mt-24 rounded-2xl border p-4 ${
        rejection ? 'border-copa-red bg-copa-red/10' : styles.card
      }`}
    >
      <div className="flex items-start justify-between gap-3 text-xs">
        <p className="text-white/70">
          <span className="font-semibold text-white/90">
            {stageLabel(match, t)}
          </span>{' '}
          · {interpolate(text.matchNumber, { number: match.matchNumber })}
          <time dateTime={match.date} className="block mt-0.5">
            {kickoff.toLocaleString(t.lang, {
              weekday: 'short',
              day: '2-digit',
              month: '2-digit',
              hour: '2-digit',
              minute: '2-digit',
            })}
          </time>
        </p>
        <span
          className={`shrink-0 rounded-full px-2.5 py-1 font-semibold ${styles.badge}`}
        >
          {text.states[state]}
        </span>
      </div>

      <div className="mt-4 grid grid-cols-[1fr_auto_1fr] items-start gap-2 sm:gap-3">
        <TeamLabel code={match.team1} name={team1} />
        {open ? (
          <div className="flex items-center gap-2">
            <GoalsInput
              label={interpolate(text.goalsOf, {
                team: team1,
                number: match.matchNumber,
              })}
              value={value.goals1}
              invalid={!!rejection}
              describedBy={note ? noteId : undefined}
              onChange={(goals1) => onEdit(match.matchNumber, { goals1 })}
            />
            <span aria-hidden="true" className="text-white/40 font-bold">
              x
            </span>
            <GoalsInput
              label={interpolate(text.goalsOf, {
                team: team2,
                number: match.matchNumber,
              })}
              value={value.goals2}
              invalid={!!rejection}
              describedBy={note ? noteId : undefined}
              onChange={(goals2) => onEdit(match.matchNumber, { goals2 })}
            />
          </div>
        ) : (
          <div className="min-w-24 text-center">
            {saved ? (
              <>
                <p className="text-[11px] uppercase tracking-wide text-white/60">
                  {text.yourPrediction}
                </p>
                <p className="font-display text-3xl tracking-wider text-white">
                  {saved.goals1} x {saved.goals2}
                </p>
              </>
            ) : (
              <p className="pt-3 text-sm text-white/60">{text.noPrediction}</p>
            )}
          </div>
        )}
        <TeamLabel code={match.team2} name={team2} />
      </div>

      {showResult && (
        <p className="mt-3 flex items-center justify-center gap-3 rounded-lg bg-copa-dark/50 px-3 py-2 text-sm text-white/80">
          <span>
            {text.result}{' '}
            <strong className="text-white">
              {match.goals1} x {match.goals2}
            </strong>
          </span>
          {saved && saved.points !== null && (
            <strong
              className={saved.points > 0 ? 'text-copa-green' : 'text-copa-red'}
            >
              {plural(saved.points, text.pointsEarned)}
            </strong>
          )}
        </p>
      )}

      {note && (
        <p
          id={noteId}
          className={`mt-3 text-center text-sm ${
            note.tone === 'error' ? 'text-copa-red' : 'text-amber-300'
          }`}
        >
          {note.text}
        </p>
      )}

      {venue && (
        <p className="mt-3 text-center text-xs text-white/60">{venue}</p>
      )}

      {match.status === 'FINISHED' && (
        <p className="mt-3 text-center">
          <Link
            to={`${basePath}/palpites/jogo/${match.matchNumber}`}
            className="text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors"
          >
            {text.viewEveryone}
            <span className="sr-only">
              {' '}
              ({interpolate(text.matchNumber, { number: match.matchNumber })})
            </span>
          </Link>
        </p>
      )}
    </li>
  );
});

/** Team name from the site data; codes unknown to it are shown as they come. */
export function teamName(code: string, undecided: string): string {
  if (!code) return undecided;
  return getTeamByCode(code)?.name ?? code;
}

export function TeamLabel({ code, name }: { code: string; name: string }) {
  return (
    <div className="flex min-w-0 flex-col items-center gap-1.5 text-center">
      <span aria-hidden="true" className="flex h-[30px] items-center">
        {code ? (
          <Flag code={code} className="rounded-sm" />
        ) : (
          <span className="flex h-[30px] w-10 items-center justify-center rounded-sm border border-dashed border-white/30 text-white/50">
            ?
          </span>
        )}
      </span>
      <span
        className={`w-full break-words text-sm leading-tight ${
          code ? 'font-semibold text-white' : 'text-white/60'
        }`}
      >
        {name}
      </span>
    </div>
  );
}

function GoalsInput({
  label,
  value,
  invalid,
  describedBy,
  onChange,
}: {
  label: string;
  value: string;
  invalid: boolean;
  describedBy?: string;
  onChange: (value: string) => void;
}) {
  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
    event.preventDefault();
    if (event.key === 'ArrowUp') {
      const next = value === '' ? 0 : Number(value) + 1;
      if (next <= MAX_GOALS) onChange(String(next));
    } else if (value !== '' && Number(value) > 0) {
      onChange(String(Number(value) - 1));
    }
  }

  // Not type="number": it accepts "e", "-" and changes on scroll.
  return (
    <input
      type="text"
      inputMode="numeric"
      autoComplete="off"
      aria-label={label}
      aria-invalid={invalid || undefined}
      aria-describedby={describedBy}
      placeholder="-"
      value={value}
      onFocus={(event) => event.target.select()}
      onKeyDown={handleKeyDown}
      onChange={(event) => {
        const goals = parseGoals(event.target.value);
        if (goals !== null) onChange(goals);
      }}
      className="h-12 w-12 scroll-mt-28 scroll-mb-48 rounded-lg border border-white/30 bg-copa-dark text-center text-xl font-bold text-white placeholder-white/40 transition-colors focus:border-copa-gold focus:outline-none focus:ring-2 focus:ring-copa-gold/60 aria-[invalid=true]:border-copa-red"
    />
  );
}
