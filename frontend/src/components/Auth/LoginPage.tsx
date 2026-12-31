import { Link, useNavigate } from 'react-router-dom';
import { useLocale } from '../../i18n/LocaleContext';
import { LOGIN_REDIRECT_PATH } from '../../lib/googleAuth';
import { GoogleLoginButton } from './GoogleLoginButton';

interface LoginPageProps {
  /** Route opened after a successful login; defaults to the predictions page. */
  redirectTo?: string;
  /** Why the login is being asked for, e.g. an expired session. */
  notice?: string;
}

export function LoginPage({ redirectTo, notice }: LoginPageProps) {
  const { t, basePath } = useLocale();
  const navigate = useNavigate();

  return (
    <main className="min-h-dvh bg-copa-dark pt-28 pb-16 px-6 flex items-start sm:items-center justify-center">
      <div className="w-full max-w-md rounded-2xl bg-copa-purple border border-white/10 shadow-xl shadow-black/30 px-6 py-10 sm:px-10 flex flex-col items-center text-center gap-6">
        <img
          src="/images/logo.webp"
          alt=""
          className="w-20 h-20 sm:w-24 sm:h-24"
        />
        <div className="flex flex-col gap-2">
          <p className="font-display text-copa-gold text-4xl tracking-wider">
            COPA.GURU
          </p>
          <h1 className="text-white text-xl sm:text-2xl font-semibold">
            {t.auth.loginTitle}
          </h1>
          <p className="text-white/70 text-sm sm:text-base">
            {t.auth.loginSubtitle}
          </p>
        </div>

        {notice && (
          <p
            role="alert"
            className="rounded-lg border border-amber-300/40 bg-amber-300/10 px-4 py-3 text-sm text-amber-300"
          >
            {notice}
          </p>
        )}

        <GoogleLoginButton
          onSuccess={() =>
            navigate(redirectTo ?? `${basePath}${LOGIN_REDIRECT_PATH}`, {
              replace: true,
            })
          }
        />

        <p className="text-white/50 text-xs leading-relaxed">
          {t.auth.legalPrefix}{' '}
          <Link
            to="/termos"
            className="text-copa-gold hover:text-copa-gold-light transition-colors"
          >
            {t.footer.terms}
          </Link>{' '}
          {t.auth.legalAnd}{' '}
          <Link
            to="/privacidade"
            className="text-copa-gold hover:text-copa-gold-light transition-colors"
          >
            {t.footer.privacy}
          </Link>
          .
        </p>
      </div>
    </main>
  );
}
