import { useEffect, useRef, useState } from 'react';
import { useLocale } from '../../i18n/LocaleContext';
import { ApiError, leaderboardApi } from '../../lib/api';
import type { LeaderboardEntryDTO } from '../../types/api';
import { PlayerAvatar } from './PlayerAvatar';
import { MEDAL_STYLES, isAbortError, medalFor } from './leaderboardUtils';

interface UserProfileCardProps {
  userId: string;
  /** Row already on screen, shown while the fresh entry loads. */
  initialEntry?: LeaderboardEntryDTO;
  isCurrentUser?: boolean;
  onClose: () => void;
}

type ProfileState =
  | { status: 'loading' }
  | { status: 'ready'; entry: LeaderboardEntryDTO }
  | { status: 'not-found' }
  | { status: 'error' };

/**
 * Modal with a participant's leaderboard details. The backend profile
 * endpoint (GET /leaderboard/{userId}) returns only the ranking entry, so the
 * card shows position and scoring stats.
 */
export function UserProfileCard({
  userId,
  initialEntry,
  isCurrentUser = false,
  onClose,
}: UserProfileCardProps) {
  const { t } = useLocale();
  const closeRef = useRef<HTMLButtonElement>(null);
  const [state, setState] = useState<ProfileState>(
    initialEntry?.userId === userId
      ? { status: 'ready', entry: initialEntry }
      : { status: 'loading' },
  );

  useEffect(() => {
    const controller = new AbortController();
    leaderboardApi
      .getUser(userId, controller.signal)
      .then((entry) => setState({ status: 'ready', entry }))
      .catch((err: unknown) => {
        if (isAbortError(err)) return;
        if (err instanceof ApiError && err.status === 404) {
          setState({ status: 'not-found' });
          return;
        }
        // Keep the row data when the refresh fails.
        setState((prev) =>
          prev.status === 'ready' ? prev : { status: 'error' },
        );
      });
    return () => controller.abort();
  }, [userId]);

  useEffect(() => {
    closeRef.current?.focus();
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [onClose]);

  const entry = state.status === 'ready' ? state.entry : null;
  const medal = entry ? medalFor(entry.rank) : null;

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-4">
      <button
        type="button"
        aria-label={t.leaderboard.close}
        tabIndex={-1}
        onClick={onClose}
        className="absolute inset-0 bg-black/70 backdrop-blur-sm cursor-default"
      />
      <dialog
        open
        aria-modal="true"
        aria-labelledby="leaderboard-profile-title"
        className={`relative m-0 w-full text-white max-w-md rounded-2xl border bg-copa-purple p-6 shadow-2xl ${
          medal ? MEDAL_STYLES[medal].border : 'border-white/10'
        }`}
      >
        <button
          ref={closeRef}
          type="button"
          onClick={onClose}
          aria-label={t.leaderboard.close}
          className="absolute top-3 right-3 w-8 h-8 rounded-full text-white/60 hover:text-white hover:bg-white/10 transition-colors"
        >
          ✕
        </button>

        {state.status === 'loading' && (
          <div data-testid="profile-loading" className="space-y-4">
            <div className="skeleton w-20 h-20 rounded-full mx-auto" />
            <div className="skeleton h-6 w-40 mx-auto" />
            <div className="skeleton h-20 w-full rounded-xl" />
          </div>
        )}

        {(state.status === 'error' || state.status === 'not-found') && (
          <p
            id="leaderboard-profile-title"
            role="alert"
            className="text-center text-white/70 py-8"
          >
            {state.status === 'error'
              ? t.leaderboard.profileError
              : t.leaderboard.profileNotFound}
          </p>
        )}

        {entry && (
          <>
            <div className="flex flex-col items-center text-center gap-3">
              <PlayerAvatar
                name={entry.userName}
                picture={entry.userPicture}
                size="lg"
              />
              <h2
                id="leaderboard-profile-title"
                className="text-xl font-semibold text-white"
              >
                {entry.userName}
                {isCurrentUser && (
                  <span className="ml-2 align-middle text-xs font-semibold uppercase tracking-wide text-copa-gold">
                    ({t.leaderboard.you})
                  </span>
                )}
              </h2>
              <span
                className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-sm font-semibold ${
                  medal
                    ? MEDAL_STYLES[medal].badge
                    : 'bg-white/10 text-white/80'
                }`}
              >
                #{entry.rank}
                {medal && <span>· {t.leaderboard[medal]}</span>}
              </span>
            </div>

            <dl className="mt-6 grid grid-cols-2 gap-3">
              <Stat
                label={t.leaderboard.points}
                value={entry.totalPoints}
                highlight
              />
              <Stat
                label={t.leaderboard.predictions}
                value={entry.totalPredictions}
              />
              <Stat
                label={t.leaderboard.exactScores}
                value={entry.exactScores}
              />
              <Stat
                label={t.leaderboard.correctResults}
                value={entry.correctResults}
              />
            </dl>
          </>
        )}
      </dialog>
    </div>
  );
}

function Stat({
  label,
  value,
  highlight = false,
}: {
  label: string;
  value: number;
  highlight?: boolean;
}) {
  return (
    <div className="rounded-xl bg-copa-dark/60 border border-white/5 p-3 text-center">
      <dt className="text-xs uppercase tracking-wide text-white/50">{label}</dt>
      <dd
        className={`mt-1 text-2xl font-display tracking-wider ${
          highlight ? 'text-copa-gold' : 'text-white'
        }`}
      >
        {value}
      </dd>
    </div>
  );
}
