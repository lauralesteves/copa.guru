import { type FormEvent, useMemo, useState } from 'react';
import { usePredictionForm } from '../../hooks/usePredictionForm';
import { useLocale } from '../../i18n/LocaleContext';
import type { Translations } from '../../i18n/translations';
import { interpolate } from '../Leaderboard/leaderboardUtils';
import { MatchPredictionCard, matchCardId } from './MatchPredictionCard';
import { PredictionSummary } from './PredictionSummary';
import { SaveBar } from './SaveBar';
import {
  type Grouping,
  type MatchSection,
  cardState,
  sectionsByDate,
  sectionsByGroup,
  stageLabel,
} from './predictionUtils';

interface PredictionsDashboardProps {
  userId: string;
  onSessionExpired: () => void;
}

/** Summary and prediction form of the logged-in user. */
export function PredictionsDashboard({
  userId,
  onSessionExpired,
}: PredictionsDashboardProps) {
  const { t } = useLocale();
  const text = t.myPredictions;
  const form = usePredictionForm({ userId, onSessionExpired });
  const { matches, saved, drafts, rejections, closed, now } = form;
  const [grouping, setGrouping] = useState<Grouping>('date');

  const sections = useMemo(
    () =>
      grouping === 'date' ? sectionsByDate(matches) : sectionsByGroup(matches),
    [matches, grouping],
  );

  if (form.status === 'loading') return <LoadingCards />;

  if (form.status === 'error') {
    return (
      <div
        role="alert"
        className="rounded-2xl border border-copa-red/40 bg-copa-red/10 p-8 text-center"
      >
        <p className="text-white/80">{text.loadError}</p>
        <button
          type="button"
          onClick={form.reload}
          className="mt-4 rounded-full bg-copa-gold px-5 py-2 text-sm font-semibold text-copa-dark hover:bg-copa-gold-light transition-colors cursor-pointer"
        >
          {t.leaderboard.retry}
        </button>
      </div>
    );
  }

  const stateOf = (match: (typeof matches)[number]) =>
    cardState(
      match,
      saved[match.matchNumber],
      now,
      closed.has(match.matchNumber),
    );
  const ordered = sections.flatMap((section) => section.matches);
  const nextOpen = ordered.find((match) => stateOf(match) === 'open');
  // Worth a shortcut only when closed matches push the open ones down.
  const showJump =
    grouping === 'date' && nextOpen !== undefined && nextOpen !== ordered[0];

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    form.save();
  }

  return (
    <>
      <PredictionSummary
        userId={userId}
        points={form.summary?.totalPoints ?? 0}
        predicted={Object.keys(saved).length}
        totalMatches={matches.length}
      />

      {matches.length === 0 ? (
        <p className="rounded-2xl border border-white/10 bg-copa-purple p-10 text-center text-white/70">
          {text.empty}
        </p>
      ) : (
        <form onSubmit={handleSubmit} noValidate>
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
            <fieldset className="flex rounded-full border border-white/15 p-1">
              <legend className="sr-only">{text.groupBy}</legend>
              {(['date', 'group'] as const).map((option) => (
                <button
                  key={option}
                  type="button"
                  aria-pressed={grouping === option}
                  onClick={() => setGrouping(option)}
                  className={`rounded-full px-4 py-1.5 text-sm font-semibold transition-colors cursor-pointer ${
                    grouping === option
                      ? 'bg-copa-gold text-copa-dark'
                      : 'text-white/70 hover:text-white'
                  }`}
                >
                  {option === 'date' ? text.byDate : text.byGroup}
                </button>
              ))}
            </fieldset>
            {showJump && (
              <a
                href={`#${matchCardId(nextOpen.matchNumber)}`}
                className="text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors"
              >
                {text.jumpToOpen}
              </a>
            )}
          </div>
          <p className="mb-6 text-xs text-white/60">
            {interpolate(text.timeZone, {
              zone: Intl.DateTimeFormat().resolvedOptions().timeZone,
            })}
          </p>

          {sections.map((section) => (
            <section key={section.key} className="mb-8">
              <h2 className="mb-3 text-lg font-semibold text-white first-letter:uppercase">
                {sectionTitle(section, grouping, t)}
              </h2>
              <ul className="grid gap-3 md:grid-cols-2">
                {section.matches.map((match) => (
                  <MatchPredictionCard
                    key={match.matchNumber}
                    match={match}
                    state={stateOf(match)}
                    saved={saved[match.matchNumber]}
                    draft={drafts[match.matchNumber]}
                    rejection={rejections[match.matchNumber]}
                    onEdit={form.edit}
                  />
                ))}
              </ul>
            </section>
          ))}

          {(nextOpen || form.feedback) && (
            <SaveBar
              matches={matches}
              readyCount={form.readyCount}
              incompleteCount={form.incompleteCount}
              saving={form.saving}
              feedback={form.feedback}
              onDismiss={form.dismissFeedback}
            />
          )}
        </form>
      )}
    </>
  );
}

function sectionTitle(
  section: MatchSection,
  grouping: Grouping,
  t: Translations,
): string {
  const [first] = section.matches;
  if (grouping === 'group') return stageLabel(first, t);
  return new Date(first.date).toLocaleDateString(t.lang, {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  });
}

const SKELETON_CARDS = Array.from({ length: 6 }, (_, i) => `skeleton-${i}`);

function LoadingCards() {
  return (
    <div data-testid="predictions-loading">
      <div className="skeleton mb-8 h-24 rounded-xl" />
      <div className="grid gap-3 md:grid-cols-2">
        {SKELETON_CARDS.map((key) => (
          <div key={key} className="skeleton h-48 rounded-2xl" />
        ))}
      </div>
    </div>
  );
}
