import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { LoginPage } from '../Auth/LoginPage';
import { UserAvatar } from '../Auth/UserAvatar';
import { SectionSkeleton } from '../ui/SectionSkeleton';
import { PredictionsDashboard } from './PredictionsDashboard';

/** /palpites: login page for visitors, prediction form for logged-in users. */
export function PredictionsPage() {
  const { t } = useLocale();
  const { status, user, logout } = useAuth();
  const [sessionExpired, setSessionExpired] = useState(false);
  const handleSessionExpired = useCallback(() => setSessionExpired(true), []);

  useEffect(() => {
    document.title = t.myPredictions.pageTitle;
    return () => {
      document.title = t.siteTitle;
    };
  }, [t]);

  // The notice is about the last session only, not about a later logout.
  const loggedIn = user !== null;
  useEffect(() => {
    if (loggedIn) setSessionExpired(false);
  }, [loggedIn]);

  if (status === 'loading') {
    return (
      <main className="min-h-dvh bg-copa-dark pt-28">
        <SectionSkeleton lines={3} />
      </main>
    );
  }

  if (!user) {
    return (
      <LoginPage
        notice={sessionExpired ? t.myPredictions.sessionExpired : undefined}
      />
    );
  }

  return (
    <main className="min-h-dvh bg-copa-dark pt-24 pb-16 px-4 sm:px-6">
      <div className="max-w-4xl mx-auto">
        <header className="mb-8 flex items-center gap-4">
          <UserAvatar user={user} className="w-14 h-14 text-lg" />
          <div className="min-w-0 flex-1">
            <h1 className="truncate text-xl font-semibold text-white sm:text-2xl">
              {t.auth.greeting.replace('%name', user.name)}
            </h1>
            <p className="text-sm text-white/70">{t.myPredictions.subtitle}</p>
          </div>
          {/* The mobile menu has no sign out; the desktop navbar does. */}
          <button
            type="button"
            onClick={() => logout()}
            className="shrink-0 text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors cursor-pointer md:hidden"
          >
            {t.auth.logout}
          </button>
        </header>

        <PredictionsDashboard
          key={user.id}
          userId={user.id}
          onSessionExpired={handleSessionExpired}
        />
      </div>
    </main>
  );
}
