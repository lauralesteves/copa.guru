import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useLocale } from '../../i18n/LocaleContext';
import { ApiError, leaderboardApi } from '../../lib/api';

type RankState =
  | { status: 'loading' }
  | { status: 'ranked'; rank: number }
  | { status: 'not-ranked' }
  | { status: 'error' };

interface PredictionSummaryProps {
  userId: string;
  points: number;
  predicted: number;
  totalMatches: number;
}

/** Ranking position, points and predictions made by the logged-in user. */
export function PredictionSummary({
  userId,
  points,
  predicted,
  totalMatches,
}: PredictionSummaryProps) {
  const { t, basePath } = useLocale();
  const text = t.myPredictions;
  const [rank, setRank] = useState<RankState>({ status: 'loading' });

  useEffect(() => {
    const controller = new AbortController();
    leaderboardApi
      .getUser(userId, controller.signal)
      .then((entry) => setRank({ status: 'ranked', rank: entry.rank }))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return;
        // 404: nobody enters the ranking before their first scored match.
        const notRanked = err instanceof ApiError && err.status === 404;
        setRank({ status: notRanked ? 'not-ranked' : 'error' });
      });
    return () => controller.abort();
  }, [userId]);

  return (
    <section aria-label={text.summary} className="mb-8">
      <dl className="grid grid-cols-3 gap-2 sm:gap-4">
        <Stat label={text.position}>
          {rank.status === 'ranked' ? (
            `#${rank.rank}`
          ) : rank.status === 'loading' ? (
            <span className="skeleton mx-auto block h-9 w-12" />
          ) : (
            <span className="block font-body text-sm leading-tight tracking-normal text-white/70">
              {rank.status === 'not-ranked'
                ? text.notRanked
                : text.rankUnavailable}
            </span>
          )}
        </Stat>
        <Stat label={t.leaderboard.points}>{points}</Stat>
        <Stat label={text.predicted}>
          {predicted}
          <span className="text-lg text-white/60">/{totalMatches}</span>
        </Stat>
      </dl>
      <p className="mt-3 text-center">
        <Link
          to={`${basePath}/palpites/leaderboard`}
          className="text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors"
        >
          {text.viewRanking}
        </Link>
      </p>
    </section>
  );
}

function Stat({
  label,
  children,
}: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col rounded-xl border border-white/10 bg-copa-purple px-2 py-3 text-center">
      <dt className="text-xs text-white/70">{label}</dt>
      <dd className="mt-1 flex flex-1 items-center justify-center font-display text-3xl tracking-wider text-copa-gold">
        <span>{children}</span>
      </dd>
    </div>
  );
}
