import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { LoginPage } from '../Auth/LoginPage';
import { UserAvatar } from '../Auth/UserAvatar';
import { SectionSkeleton } from '../ui/SectionSkeleton';

/**
 * /palpites. Anonymous users get the login page. The predictions form is
 * issue #37; until then logged-in users see a placeholder.
 */
export function PredictionsPage() {
  const { t } = useLocale();
  const { status, user, logout } = useAuth();

  if (status === 'loading') {
    return (
      <main className="min-h-dvh bg-copa-dark pt-28">
        <SectionSkeleton lines={3} />
      </main>
    );
  }

  if (!user) return <LoginPage />;

  return (
    <main className="min-h-dvh bg-copa-dark pt-28 pb-16 px-6 flex items-start justify-center">
      <div className="w-full max-w-md rounded-2xl bg-copa-purple border border-white/10 px-6 py-10 flex flex-col items-center text-center gap-4">
        <UserAvatar user={user} className="w-20 h-20 text-2xl" />
        <h1 className="text-white text-2xl font-semibold">
          {t.auth.greeting.replace('%name', user.name)}
        </h1>
        <p className="text-white/70">{t.auth.predictionsSoon}</p>
        <button
          type="button"
          onClick={() => logout()}
          className="text-copa-gold hover:text-copa-gold-light text-sm font-semibold transition-colors cursor-pointer"
        >
          {t.auth.logout}
        </button>
      </div>
    </main>
  );
}
