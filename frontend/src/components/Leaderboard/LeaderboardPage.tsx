import { useCallback, useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { usePageTitle } from '../../i18n/useMetaTags';
import { ApiError, leaderboardApi } from '../../lib/api';
import type {
  LeaderboardEntryDTO,
  LeaderboardResponseDTO,
} from '../../types/api';
import { PlayerAvatar } from './PlayerAvatar';
import { UserProfileCard } from './UserProfileCard';
import {
  MEDAL_STYLES,
  interpolate,
  isAbortError,
  medalFor,
} from './leaderboardUtils';

export const LEADERBOARD_PAGE_SIZE = 20;

type ListState =
  | { status: 'loading' }
  | { status: 'ready'; data: LeaderboardResponseDTO }
  | { status: 'error' };

type MyPositionState =
  | { status: 'idle' }
  | { status: 'ready'; entry: LeaderboardEntryDTO }
  | { status: 'not-ranked' };

function parsePage(value: string | null): number {
  const page = Number(value);
  return Number.isInteger(page) && page > 0 ? page : 1;
}

/** Public ranking of every participant, at /palpites/leaderboard. */
export function LeaderboardPage() {
  const { t } = useLocale();
  const { user } = useAuth();
  const currentUserId = user?.id ?? null;
  const [searchParams, setSearchParams] = useSearchParams();
  const page = parsePage(searchParams.get('page'));
  const profileId = searchParams.get('u');

  usePageTitle(t.leaderboard.pageTitle);

  const [list, setList] = useState<ListState>({ status: 'loading' });
  const [reloadKey, setReloadKey] = useState(0);
  const [myPosition, setMyPosition] = useState<MyPositionState>({
    status: 'idle',
  });

  // biome-ignore lint/correctness/useExhaustiveDependencies: reloadKey re-runs the fetch on retry
  useEffect(() => {
    const controller = new AbortController();
    setList({ status: 'loading' });
    leaderboardApi
      .list(
        {
          limit: LEADERBOARD_PAGE_SIZE,
          offset: (page - 1) * LEADERBOARD_PAGE_SIZE,
        },
        controller.signal,
      )
      .then((data) => setList({ status: 'ready', data }))
      .catch((err: unknown) => {
        if (!isAbortError(err)) setList({ status: 'error' });
      });
    return () => controller.abort();
  }, [page, reloadKey]);

  useEffect(() => {
    if (!currentUserId) {
      setMyPosition({ status: 'idle' });
      return;
    }
    const controller = new AbortController();
    leaderboardApi
      .getUser(currentUserId, controller.signal)
      .then((entry) => setMyPosition({ status: 'ready', entry }))
      .catch((err: unknown) => {
        if (err instanceof ApiError && err.status === 404) {
          setMyPosition({ status: 'not-ranked' });
        }
      });
    return () => controller.abort();
  }, [currentUserId]);

  const updateParams = useCallback(
    (changes: Record<string, string | null>, replace = false) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          for (const [key, value] of Object.entries(changes)) {
            if (value === null) next.delete(key);
            else next.set(key, value);
          }
          return next;
        },
        { replace },
      );
    },
    [setSearchParams],
  );

  const goToPage = (target: number) => {
    updateParams({ page: target > 1 ? String(target) : null });
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };
  const openProfile = (userId: string) => updateParams({ u: userId });
  const closeProfile = useCallback(
    () => updateParams({ u: null }),
    [updateParams],
  );

  const entries = list.status === 'ready' ? list.data.entries : [];
  const total = list.status === 'ready' ? list.data.total : 0;
  const totalPages = Math.max(1, Math.ceil(total / LEADERBOARD_PAGE_SIZE));
  // ?page beyond the last page (e.g. an old link): jump to the last page.
  const pageOutOfRange = total > 0 && page > totalPages;

  useEffect(() => {
    if (pageOutOfRange) {
      updateParams({ page: totalPages > 1 ? String(totalPages) : null }, true);
    }
  }, [pageOutOfRange, totalPages, updateParams]);
  const currentUserOnPage =
    !!currentUserId && entries.some((e) => e.userId === currentUserId);
  const profileEntry =
    entries.find((e) => e.userId === profileId) ??
    (myPosition.status === 'ready' && myPosition.entry.userId === profileId
      ? myPosition.entry
      : undefined);

  return (
    <main className="min-h-dvh bg-copa-dark pt-24 pb-16 px-4 sm:px-6">
      <div className="max-w-4xl mx-auto">
        <header className="text-center mb-10">
          <h1 className="font-display text-4xl sm:text-6xl text-copa-gold tracking-wider">
            {t.leaderboard.title}
          </h1>
          <p className="mt-3 text-white/60">{t.leaderboard.subtitle}</p>
          {list.status === 'ready' && total > 0 && (
            <p className="mt-1 text-sm text-white/40">
              {interpolate(t.leaderboard.participants, { count: total })}
            </p>
          )}
        </header>

        {list.status === 'ready' &&
          !currentUserOnPage &&
          myPosition.status !== 'idle' && (
            <MyPositionCard
              state={myPosition}
              onOpen={openProfile}
              name={user?.name ?? ''}
              picture={user?.picture}
            />
          )}

        {(list.status === 'loading' || pageOutOfRange) && <LoadingRows />}

        {list.status === 'error' && (
          <div
            role="alert"
            className="rounded-2xl border border-copa-red/40 bg-copa-red/10 p-8 text-center"
          >
            <p className="text-white/80">{t.leaderboard.error}</p>
            <button
              type="button"
              onClick={() => setReloadKey((k) => k + 1)}
              className="mt-4 rounded-full bg-copa-gold px-5 py-2 text-sm font-semibold text-copa-dark hover:bg-copa-gold-light transition-colors"
            >
              {t.leaderboard.retry}
            </button>
          </div>
        )}

        {list.status === 'ready' && entries.length === 0 && !pageOutOfRange && (
          <p className="rounded-2xl border border-white/10 bg-copa-purple p-10 text-center text-white/60">
            {t.leaderboard.empty}
          </p>
        )}

        {list.status === 'ready' && entries.length > 0 && (
          <>
            <div
              aria-hidden="true"
              className="hidden sm:grid grid-cols-[4rem_1fr_7rem_7rem_6rem] gap-3 px-4 pb-2 text-xs uppercase tracking-wide text-white/40"
            >
              <span>{t.leaderboard.rank}</span>
              <span>{t.leaderboard.player}</span>
              <span className="text-center">{t.leaderboard.exactScores}</span>
              <span className="text-center">
                {t.leaderboard.correctResults}
              </span>
              <span className="text-right">{t.leaderboard.points}</span>
            </div>
            <ol className="space-y-2">
              {entries.map((entry) => (
                <LeaderboardRow
                  key={entry.userId}
                  entry={entry}
                  isCurrentUser={entry.userId === currentUserId}
                  onOpen={openProfile}
                />
              ))}
            </ol>
          </>
        )}

        {list.status === 'ready' && totalPages > 1 && !pageOutOfRange && (
          <nav
            aria-label="pagination"
            className="mt-8 flex items-center justify-center gap-4"
          >
            <button
              type="button"
              onClick={() => goToPage(page - 1)}
              disabled={page <= 1}
              className="rounded-full border border-white/15 px-4 py-2 text-sm text-white/80 hover:border-copa-gold hover:text-copa-gold transition-colors disabled:opacity-30 disabled:pointer-events-none"
            >
              ← {t.leaderboard.previous}
            </button>
            <span className="text-sm text-white/60">
              {interpolate(t.leaderboard.pageOf, {
                page,
                total: totalPages,
              })}
            </span>
            <button
              type="button"
              onClick={() => goToPage(page + 1)}
              disabled={page >= totalPages}
              className="rounded-full border border-white/15 px-4 py-2 text-sm text-white/80 hover:border-copa-gold hover:text-copa-gold transition-colors disabled:opacity-30 disabled:pointer-events-none"
            >
              {t.leaderboard.next} →
            </button>
          </nav>
        )}
      </div>

      {profileId && (
        <UserProfileCard
          key={profileId}
          userId={profileId}
          initialEntry={profileEntry}
          isCurrentUser={profileId === currentUserId}
          onClose={closeProfile}
        />
      )}
    </main>
  );
}

function LeaderboardRow({
  entry,
  isCurrentUser,
  onOpen,
}: {
  entry: LeaderboardEntryDTO;
  isCurrentUser: boolean;
  onOpen: (userId: string) => void;
}) {
  const { t } = useLocale();
  const medal = medalFor(entry.rank);
  const rowStyle = medal
    ? MEDAL_STYLES[medal].row
    : 'border-white/5 bg-copa-purple hover:bg-copa-purple-light';
  const currentStyle = isCurrentUser
    ? 'ring-2 ring-copa-gold shadow-[0_0_24px_rgba(0,255,156,0.25)]'
    : '';

  return (
    <li
      data-testid="leaderboard-row"
      data-medal={medal ?? undefined}
      data-current-user={isCurrentUser ? 'true' : undefined}
    >
      <button
        type="button"
        onClick={() => onOpen(entry.userId)}
        aria-label={interpolate(t.leaderboard.viewProfile, {
          name: entry.userName,
        })}
        className={`w-full grid grid-cols-[3rem_1fr_auto] sm:grid-cols-[4rem_1fr_7rem_7rem_6rem] items-center gap-3 rounded-xl border px-4 py-3 text-left transition-colors cursor-pointer ${rowStyle} ${currentStyle}`}
      >
        <span
          className={`inline-flex h-9 w-9 items-center justify-center rounded-full text-sm font-bold ${
            medal ? MEDAL_STYLES[medal].badge : 'bg-white/5 text-white/70'
          }`}
          title={medal ? t.leaderboard[medal] : undefined}
        >
          {entry.rank}
        </span>

        <span className="flex min-w-0 items-center gap-3">
          <PlayerAvatar name={entry.userName} picture={entry.userPicture} />
          <span className="min-w-0">
            <span className="flex items-center gap-2">
              <span className="truncate font-semibold text-white">
                {entry.userName}
              </span>
              {isCurrentUser && (
                <span className="shrink-0 rounded-full bg-copa-gold px-2 py-0.5 text-[10px] font-bold uppercase text-copa-dark">
                  {t.leaderboard.you}
                </span>
              )}
            </span>
            <span className="block text-xs text-white/50 sm:hidden">
              {entry.exactScores} {t.leaderboard.exactScores.toLowerCase()} ·{' '}
              {entry.correctResults}{' '}
              {t.leaderboard.correctResults.toLowerCase()}
            </span>
          </span>
        </span>

        <span className="hidden sm:block text-center text-white/80">
          {entry.exactScores}
        </span>
        <span className="hidden sm:block text-center text-white/80">
          {entry.correctResults}
        </span>
        <span className="text-right font-display text-2xl tracking-wider text-copa-gold">
          {entry.totalPoints}
          <span className="sr-only"> {t.leaderboard.points}</span>
        </span>
      </button>
    </li>
  );
}

function MyPositionCard({
  state,
  name,
  picture,
  onOpen,
}: {
  state: Exclude<MyPositionState, { status: 'idle' }>;
  name: string;
  picture?: string;
  onOpen: (userId: string) => void;
}) {
  const { t } = useLocale();

  if (state.status === 'not-ranked') {
    return (
      <p className="mb-6 rounded-xl border border-copa-gold/30 bg-copa-gold/5 px-4 py-3 text-center text-sm text-white/70">
        {t.leaderboard.notRanked}
      </p>
    );
  }

  const { entry } = state;
  return (
    <button
      type="button"
      data-testid="my-position"
      onClick={() => onOpen(entry.userId)}
      className="mb-6 flex w-full items-center gap-3 rounded-xl border border-copa-gold/40 bg-copa-gold/5 px-4 py-3 text-left ring-2 ring-copa-gold/60 cursor-pointer"
    >
      <PlayerAvatar
        name={entry.userName || name}
        picture={entry.userPicture || picture}
      />
      <span className="flex-1 min-w-0">
        <span className="block text-xs uppercase tracking-wide text-white/50">
          {t.leaderboard.yourPosition}
        </span>
        <span className="block truncate font-semibold text-white">
          #{entry.rank} · {entry.userName || name}
        </span>
      </span>
      <span className="font-display text-2xl tracking-wider text-copa-gold">
        {entry.totalPoints}
        <span className="sr-only"> {t.leaderboard.points}</span>
      </span>
    </button>
  );
}

const SKELETON_ROWS = Array.from({ length: 8 }, (_, i) => `skeleton-${i}`);

function LoadingRows() {
  return (
    <div data-testid="leaderboard-loading" className="space-y-2">
      {SKELETON_ROWS.map((key) => (
        <div key={key} className="skeleton h-16 rounded-xl" />
      ))}
    </div>
  );
}
