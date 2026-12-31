import type { SaveFeedback } from '../../hooks/usePredictionForm';
import { useLocale } from '../../i18n/LocaleContext';
import type { MatchDTO } from '../../types/api';
import { matchCardId, teamName } from './MatchPredictionCard';
import { plural, rejectionMessage } from './predictionUtils';

const FEEDBACK_STYLES: Record<SaveFeedback['kind'], string> = {
  success: 'border-copa-green/50 text-copa-green',
  partial: 'border-amber-300/50 text-amber-300',
  rejected: 'border-copa-red/60 text-copa-red',
  error: 'border-copa-red/60 text-copa-red',
};

interface SaveBarProps {
  matches: MatchDTO[];
  readyCount: number;
  incompleteCount: number;
  saving: boolean;
  feedback: SaveFeedback | null;
  onDismiss: () => void;
}

/** Sticky footer of the form: what is unsaved, the button and its outcome. */
export function SaveBar({
  matches,
  readyCount,
  incompleteCount,
  saving,
  feedback,
  onDismiss,
}: SaveBarProps) {
  const { t } = useLocale();
  const text = t.myPredictions;
  const disabled = saving || readyCount === 0;

  return (
    <div className="sticky bottom-0 z-20 -mx-4 mt-8 border-t border-white/10 bg-copa-dark/95 px-4 py-3 backdrop-blur-md sm:mx-0 sm:rounded-t-2xl sm:border-x">
      {/* Always rendered, so screen readers announce what is added to it. */}
      <div aria-live="polite">
        {feedback && (
          <div
            data-testid="save-feedback"
            data-kind={feedback.kind}
            className={`mb-3 flex items-start gap-3 rounded-lg border bg-copa-purple px-3 py-2 text-sm ${FEEDBACK_STYLES[feedback.kind]}`}
          >
            <div className="min-w-0 flex-1">
              <p className="font-semibold">{feedbackTitle()}</p>
              {'rejected' in feedback && (
                <ul className="mt-1 max-h-24 space-y-1 overflow-y-auto text-white/80">
                  {feedback.rejected.map(({ matchNumber, code }) => (
                    <li key={matchNumber}>
                      <a
                        href={`#${matchCardId(matchNumber)}`}
                        className="underline underline-offset-2 hover:text-white"
                      >
                        {matchTitle(matchNumber)}
                      </a>
                      : {rejectionMessage(code, t)}
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <button
              type="button"
              onClick={onDismiss}
              aria-label={t.leaderboard.close}
              className="-mr-1 h-6 w-6 shrink-0 rounded-full text-white/70 hover:bg-white/10 hover:text-white transition-colors cursor-pointer"
            >
              ✕
            </button>
          </div>
        )}
      </div>

      <div className="flex items-center justify-between gap-4">
        <p className="text-sm text-white/80">
          {readyCount > 0
            ? plural(readyCount, text.toSave)
            : incompleteCount === 0 && text.nothingToSave}
          {incompleteCount > 0 && (
            <span className="block text-amber-300">
              {plural(incompleteCount, text.incompleteCount)}
            </span>
          )}
        </p>
        {/* aria-disabled keeps the keyboard focus on the button after saving. */}
        <button
          type="submit"
          aria-disabled={disabled}
          className="shrink-0 rounded-full bg-copa-gold px-6 py-3 text-sm font-semibold text-copa-dark transition-colors hover:bg-copa-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white cursor-pointer aria-disabled:cursor-not-allowed aria-disabled:bg-white/15 aria-disabled:text-white/60"
        >
          {saving ? text.saving : text.save}
        </button>
      </div>
    </div>
  );

  function feedbackTitle(): string {
    switch (feedback?.kind) {
      case 'success':
        return plural(feedback.saved, text.saved);
      case 'partial':
        return `${plural(feedback.saved, text.saved)} ${plural(
          feedback.rejected.length,
          text.rejected,
        )}`;
      case 'rejected':
        return text.allRejected;
      default:
        return text.saveError;
    }
  }

  function matchTitle(matchNumber: number): string {
    const match = matches.find((m) => m.matchNumber === matchNumber);
    if (!match) return `#${matchNumber}`;
    return `${teamName(match.team1, t.groups.tbd)} x ${teamName(match.team2, t.groups.tbd)}`;
  }
}
