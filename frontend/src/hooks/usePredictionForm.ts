import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { isAbortError } from '../components/Leaderboard/leaderboardUtils';
import {
  type Drafts,
  type PredictionDraft,
  type SavedPredictions,
  isChanged,
  isComplete,
  isOpen,
  loadDrafts,
  storeDrafts,
  toDraft,
  toInput,
} from '../components/Predictions/predictionUtils';
import { fetchWorldCupData } from '../data/fetchData';
import { ApiError, matchesApi, predictionsApi } from '../lib/api';
import type {
  MatchDTO,
  PredictionSummaryDTO,
  RejectionCode,
} from '../types/api';

/** How often started matches are checked while the page is open. */
const CLOCK_INTERVAL_MS = 10_000;

export interface Rejection {
  matchNumber: number;
  code: RejectionCode;
}

export type SaveFeedback =
  | { kind: 'success'; saved: number }
  | { kind: 'partial'; saved: number; rejected: Rejection[] }
  | { kind: 'rejected'; rejected: Rejection[] }
  | { kind: 'error' };

interface Options {
  userId: string;
  /** The session ended while saving; the drafts are kept for the next login. */
  onSessionExpired: () => void;
}

/** Data, drafts and saving of the /palpites form. */
export function usePredictionForm({ userId, onSessionExpired }: Options) {
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>(
    'loading',
  );
  const [matches, setMatches] = useState<MatchDTO[]>([]);
  const [saved, setSaved] = useState<SavedPredictions>({});
  const [summary, setSummary] = useState<PredictionSummaryDTO | null>(null);
  const [drafts, setDrafts] = useState<Drafts>(() => loadDrafts(userId));
  const [rejections, setRejections] = useState<Record<number, RejectionCode>>(
    {},
  );
  // Matches the backend refused as closed, whatever the local clock says.
  const [closed, setClosed] = useState<ReadonlySet<number>>(new Set());
  const [feedback, setFeedback] = useState<SaveFeedback | null>(null);
  const [saving, setSaving] = useState(false);
  const [now, setNow] = useState(Date.now);
  const [reloadKey, setReloadKey] = useState(0);
  const savingRef = useRef(false);

  // biome-ignore lint/correctness/useExhaustiveDependencies: reloadKey re-runs the fetch on retry
  useEffect(() => {
    const controller = new AbortController();
    setStatus('loading');
    Promise.all([
      matchesApi.list({}, controller.signal),
      predictionsApi.listMine({}, controller.signal),
      // Only provides the team names: without it the cards show the codes.
      fetchWorldCupData().catch(() => null),
    ])
      .then(([matchList, mine]) => {
        if (controller.signal.aborted) return;
        setMatches(matchList.matches);
        setSaved(
          Object.fromEntries(
            mine.predictions.map(({ matchNumber, goals1, goals2, points }) => [
              matchNumber,
              { goals1, goals2, points },
            ]),
          ),
        );
        setSummary(mine.summary);
        setNow(Date.now());
        setStatus('ready');
      })
      .catch((err: unknown) => {
        if (!controller.signal.aborted && !isAbortError(err)) {
          setStatus('error');
        }
      });
    return () => controller.abort();
  }, [userId, reloadKey]);

  // Lock matches that start while the page is open. Timers are throttled in
  // background tabs, so check again when the tab is back.
  useEffect(() => {
    const tick = () => setNow(Date.now());
    const timer = setInterval(tick, CLOCK_INTERVAL_MS);
    document.addEventListener('visibilitychange', tick);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', tick);
    };
  }, []);

  /** Unsaved scores of the matches still open. */
  const pending = useMemo(() => {
    const result: Drafts = {};
    for (const match of matches) {
      const draft = drafts[match.matchNumber];
      if (
        isOpen(match, now) &&
        !closed.has(match.matchNumber) &&
        isChanged(draft, saved[match.matchNumber])
      ) {
        result[match.matchNumber] = draft;
      }
    }
    return result;
  }, [matches, drafts, saved, closed, now]);

  const pendingList = Object.values(pending);
  const readyCount = pendingList.filter(isComplete).length;
  const incompleteCount = pendingList.length - readyCount;
  const hasPending = pendingList.length > 0;

  useEffect(() => {
    if (status === 'ready') storeDrafts(userId, pending);
  }, [status, userId, pending]);

  // sessionStorage does not survive closing the tab.
  useEffect(() => {
    if (!hasPending) return;
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [hasPending]);

  const edit = useCallback(
    (matchNumber: number, change: Partial<PredictionDraft>) => {
      setDrafts((prev) => ({
        ...prev,
        [matchNumber]: {
          ...(prev[matchNumber] ?? toDraft(saved[matchNumber])),
          ...change,
        },
      }));
      setRejections(({ [matchNumber]: _, ...rest }) => rest);
      setFeedback((prev) => (prev?.kind === 'success' ? null : prev));
    },
    [saved],
  );

  const save = useCallback(async () => {
    if (savingRef.current) return;
    const at = Date.now();
    setNow(at);
    // One item per match, so never above the backend limit of 104.
    const batch = matches.flatMap((match) => {
      const draft = pending[match.matchNumber];
      return draft && isComplete(draft) && isOpen(match, at)
        ? [toInput(match.matchNumber, draft)]
        : [];
    });
    if (batch.length === 0) return;

    savingRef.current = true;
    setSaving(true);
    setFeedback(null);
    setRejections({});
    try {
      const result = await predictionsApi.batchUpsert(batch);
      const rejected = result.rejected.map(({ matchNumber, code }) => ({
        matchNumber,
        code,
      }));
      const refused = new Set(rejected.map((r) => r.matchNumber));
      const accepted = batch.filter((p) => !refused.has(p.matchNumber));

      // Drafts are kept: they stop being pending once equal to the saved
      // score, and anything typed during the request is still unsaved.
      setSaved((prev) => ({
        ...prev,
        ...Object.fromEntries(
          accepted.map(({ matchNumber, goals1, goals2 }) => [
            matchNumber,
            { goals1, goals2, points: null },
          ]),
        ),
      }));
      setRejections(
        Object.fromEntries(rejected.map((r) => [r.matchNumber, r.code])),
      );
      if (rejected.length === 0) {
        setFeedback({ kind: 'success', saved: accepted.length });
      } else if (accepted.length > 0) {
        setFeedback({ kind: 'partial', saved: accepted.length, rejected });
      } else {
        setFeedback({ kind: 'rejected', rejected });
      }

      const nowClosed = rejected.filter((r) => r.code === 'PREDICTION_CLOSED');
      if (nowClosed.length > 0) {
        setClosed(
          (prev) => new Set([...prev, ...nowClosed.map((r) => r.matchNumber)]),
        );
        // The local list is stale: get the current status and dates.
        matchesApi
          .list()
          .then((list) => setMatches(list.matches))
          .catch(() => {});
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) onSessionExpired();
      setFeedback({ kind: 'error' });
    } finally {
      savingRef.current = false;
      setSaving(false);
    }
  }, [matches, pending, onSessionExpired]);

  return {
    status,
    matches,
    saved,
    summary,
    drafts,
    pending,
    rejections,
    closed,
    feedback,
    saving,
    now,
    readyCount,
    incompleteCount,
    edit,
    save,
    reload: useCallback(() => setReloadKey((k) => k + 1), []),
    dismissFeedback: useCallback(() => setFeedback(null), []),
  };
}
