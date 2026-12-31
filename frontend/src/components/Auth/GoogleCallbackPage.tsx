import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { buildLocalePath, useLocale } from '../../i18n/LocaleContext';
import { translations } from '../../i18n/translations';
import {
  LOGIN_REDIRECT_PATH,
  consumeOAuthState,
  googleRedirectUri,
  loadOAuthLocale,
} from '../../lib/googleAuth';

/**
 * /palpites/callback: end of the redirect flow, used when the login popup
 * cannot open. Google sends back `code` and `state` (or `error`); the code is
 * exchanged once and the user is sent to /palpites, in the language they were
 * using before leaving.
 */
export function GoogleCallbackPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const { locale: pathLocale } = useLocale();
  // Without query parameters this is not Google's answer: follow the URL.
  const fromGoogle = params.toString() !== '';
  const locale = (fromGoogle && loadOAuthLocale()) || pathLocale;
  const t = translations[locale];
  const predictionsPath = buildLocalePath(LOGIN_REDIRECT_PATH, locale);
  const [failed, setFailed] = useState(false);
  // Authorization codes are single use: guard against StrictMode re-running the effect.
  const started = useRef(false);

  useEffect(() => {
    if (started.current) return;
    started.current = true;

    const code = params.get('code');
    const validState = consumeOAuthState(params.get('state'));
    if (params.get('error') || !code || !validState) {
      setFailed(true);
      return;
    }

    login(code, googleRedirectUri())
      .then(() => navigate(predictionsPath, { replace: true }))
      .catch(() => setFailed(true));
  }, [params, login, navigate, predictionsPath]);

  return (
    <main className="min-h-dvh bg-copa-dark pt-28 pb-16 px-6 flex items-start sm:items-center justify-center">
      <div className="w-full max-w-md rounded-2xl bg-copa-purple border border-white/10 px-6 py-10 flex flex-col items-center text-center gap-5">
        <img src="/images/logo.webp" alt="" className="w-16 h-16" />
        {failed ? (
          <>
            <p role="alert" className="text-copa-red">
              {t.auth.callbackError}
            </p>
            <Link
              to={predictionsPath}
              replace
              className="text-copa-gold hover:text-copa-gold-light font-semibold transition-colors"
            >
              {t.auth.tryAgain}
            </Link>
          </>
        ) : (
          <p className="text-white/70" aria-live="polite">
            {t.auth.callbackLoading}
          </p>
        )}
      </div>
    </main>
  );
}
