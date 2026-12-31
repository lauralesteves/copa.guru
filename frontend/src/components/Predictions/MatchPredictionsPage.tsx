import { useEffect, useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { fetchWorldCupData } from '../../data/fetchData';
import { useLocale } from '../../i18n/LocaleContext';
import { usePageTitle } from '../../i18n/useMetaTags';
import { ApiError, predictionsApi } from '../../lib/api';
import type {
  MatchDTO,
  MatchPredictionDTO,
  MatchPredictionsResponseDTO,
} from '../../types/api';
import { PlayerAvatar } from '../Leaderboard/PlayerAvatar';
import { interpolate } from '../Leaderboard/leaderboardUtils';
import { TeamLabel, teamName } from './MatchPredictionCard';
import {
  cardState,
  parseMatchNumber,
  plural,
  sortByPoints,
  stageLabel,
} from './predictionUtils';

type PageState =
  | { status: 'loading' }
  | { status: 'ready'; data: MatchPredictionsResponseDTO }
  | { status: 'invalid' }
  | { status: 'notFinished' }
  | { status: 'notFound' }
  | { status: 'error' };

/** The backend answers of GET /predictions/match/{n} that a retry cannot change. */
const STATUS_BY_CODE: Record<number, 'invalid' | 'notFinished' | 'notFound'> = {
  400: 'invalid',
  403: 'notFinished',
  404: 'notFound',
};

/** Everyone's predictions for a finished match, at /palpites/jogo/:id. */
export function MatchPredictionsPage() {
  const { t, basePath } = useLocale();
  const text = t.matchPredictions;
  const matchNumber = parseMatchNumber(useParams().id);
  const [state, setState] = useState<PageState>({ status: 'loading' });
  const [reloadKey, setReloadKey] = useState(0);

  usePageTitle(
    matchNumber === null
      ? t.myPredictions.pageTitle
      : interpolate(text.pageTitle, { number: matchNumber }),
  );

  // biome-ignore lint/correctness/useExhaustiveDependencies: reloadKey re-runs the fetch on retry
  useEffect(() => {
    if (matchNumber === null) {
      setState({ status: 'invalid' });
      return;
    }
    const controller = new AbortController();
    setState({ status: 'loading' });
    Promise.all([
      predictionsApi.listByMatch(matchNumber, controller.signal),
      // Only provides the team names: without it the page shows the codes.
      fetchWorldCupData().catch(() => null),
    ])
      .then(([data]) => {
        if (!controller.signal.aborted) setState({ status: 'ready', data });
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return;
        const known = err instanceof ApiError && STATUS_BY_CODE[err.status];
        setState({ status: known || 'error' });
      });
    return () => controller.abort();
  }, [matchNumber, reloadKey]);

  return (
    <main className="min-h-dvh bg-copa-dark pt-24 pb-16 px-4 sm:px-6">
      <div className="max-w-3xl mx-auto">
        <Link
          to={`${basePath}/palpites`}
          className="text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors"
        >
          {text.back}
        </Link>
        <header className="mt-6 mb-8 text-center">
          <h1 className="text-balance font-display text-4xl sm:text-6xl text-copa-gold tracking-wider">
            {interpolate(text.title, { number: matchNumber ?? '' }).trim()}
          </h1>
          <p className="mt-3 text-balance text-white/70">{text.subtitle}</p>
        </header>

        {state.status === 'loading' && <LoadingRows />}

        {state.status === 'ready' && (
          <>
            <MatchResult match={state.data.match} />
            <PredictionList
              match={state.data.match}
              predictions={state.data.predictions}
            />
          </>
        )}

        {state.status === 'error' && (
          <div
            role="alert"
            className="rounded-2xl border border-copa-red/40 bg-copa-red/10 p-8 text-center"
          >
            <p className="text-white/80">{text.error}</p>
            <button
              type="button"
              onClick={() => setReloadKey((k) => k + 1)}
              className="mt-4 rounded-full bg-copa-gold px-5 py-2 text-sm font-semibold text-copa-dark hover:bg-copa-gold-light transition-colors cursor-pointer"
            >
              {t.leaderboard.retry}
            </button>
          </div>
        )}

        {(state.status === 'invalid' ||
          state.status === 'notFinished' ||
          state.status === 'notFound') && <Notice>{text[state.status]}</Notice>}
      </div>
    </main>
  );
}

function Notice({ children }: { children: string }) {
  return (
    <p
      aria-live="polite"
      className="rounded-2xl border border-white/10 bg-copa-purple p-10 text-center text-white/70"
    >
      {children}
    </p>
  );
}

function MatchResult({ match }: { match: MatchDTO }) {
  const { t } = useLocale();
  const venue = [match.stadium, match.city].filter(Boolean).join(', ');

  return (
    <section
      aria-label={t.myPredictions.result}
      className="mb-8 rounded-2xl border border-white/10 bg-copa-purple p-5 text-center"
    >
      <p className="text-xs text-white/70">
        <span className="font-semibold text-white/90">
          {stageLabel(match, t)}
        </span>{' '}
        ·{' '}
        <time dateTime={match.date}>
          {new Date(match.date).toLocaleString(t.lang, {
            dateStyle: 'long',
            timeStyle: 'short',
          })}
        </time>
      </p>
      <div className="mt-4 grid grid-cols-[1fr_auto_1fr] items-center gap-3">
        <TeamLabel
          code={match.team1}
          name={teamName(match.team1, t.groups.tbd)}
        />
        <p className="font-display text-5xl tracking-wider text-white">
          {match.goals1 ?? '-'} x {match.goals2 ?? '-'}
        </p>
        <TeamLabel
          code={match.team2}
          name={teamName(match.team2, t.groups.tbd)}
        />
      </div>
      {venue && <p className="mt-4 text-xs text-white/60">{venue}</p>}
    </section>
  );
}

function PredictionList({ match, predictions }: MatchPredictionsResponseDTO) {
  const { t } = useLocale();
  const text = t.matchPredictions;
  const sorted = useMemo(() => sortByPoints(predictions), [predictions]);

  if (sorted.length === 0) return <Notice>{text.empty}</Notice>;

  return (
    <section aria-label={text.listLabel}>
      <p className="mb-3 text-sm text-white/60">
        {plural(sorted.length, text.count)}
      </p>
      <ol className="space-y-2">
        {sorted.map((item) => (
          <PredictionRow key={item.prediction.id} match={match} item={item} />
        ))}
      </ol>
    </section>
  );
}

function PredictionRow({
  match,
  item: { prediction, userName, userPicture },
}: { match: MatchDTO; item: MatchPredictionDTO }) {
  const { t } = useLocale();
  const text = t.myPredictions;
  const { goals1, goals2, points } = prediction;
  const state = cardState(match, prediction, Date.now());
  const hit = state === 'exact' || state === 'correct';

  return (
    <li
      data-testid="match-prediction"
      data-state={state}
      className={`flex items-center gap-3 rounded-xl border px-4 py-3 ${
        state === 'exact'
          ? 'border-copa-green/60 bg-copa-green/10'
          : 'border-white/5 bg-copa-purple'
      }`}
    >
      <PlayerAvatar name={userName} picture={userPicture} />
      <div className="min-w-0 flex-1">
        <p className="truncate font-semibold text-white">{userName}</p>
        {hit && <p className="text-xs text-copa-green">{text.states[state]}</p>}
      </div>
      <p className="shrink-0 whitespace-nowrap font-display text-2xl tracking-wider text-white">
        {goals1} x {goals2}
      </p>
      <p
        className={`w-20 shrink-0 text-right text-sm font-semibold ${
          points ? 'text-copa-green' : 'text-white/60'
        }`}
      >
        {points === null
          ? text.states.scoring
          : plural(points, text.pointsEarned)}
      </p>
    </li>
  );
}

const SKELETON_ROWS = Array.from({ length: 6 }, (_, i) => `skeleton-${i}`);

function LoadingRows() {
  return (
    <div data-testid="match-predictions-loading">
      <div className="skeleton mb-8 h-44 rounded-2xl" />
      <div className="space-y-2">
        {SKELETON_ROWS.map((key) => (
          <div key={key} className="skeleton h-16 rounded-xl" />
        ))}
      </div>
    </div>
  );
}
