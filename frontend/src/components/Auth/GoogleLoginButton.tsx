import {
  GoogleOAuthProvider,
  useGoogleLogin,
  useGoogleOAuth,
} from '@react-oauth/google';
import { useState } from 'react';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import {
  GOOGLE_CLIENT_ID,
  createOAuthState,
  googleRedirectUri,
  saveOAuthLocale,
  saveOAuthState,
} from '../../lib/googleAuth';
import type { UserDTO } from '../../types/api';

interface GoogleLoginButtonProps {
  /** Called once the backend accepted the code and the session is stored. */
  onSuccess?: (user: UserDTO) => void;
  /** Defaults to VITE_GOOGLE_CLIENT_ID; empty renders a disabled button. */
  clientId?: string;
}

function GoogleIcon() {
  return (
    <svg viewBox="0 0 48 48" className="w-5 h-5 shrink-0" aria-hidden="true">
      <path
        fill="#FFC107"
        d="M43.6 20.5H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.6-.4-3.5z"
      />
      <path
        fill="#FF3D00"
        d="m6.3 14.7 6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z"
      />
      <path
        fill="#4CAF50"
        d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-7.9l-6.5 5C9.5 39.6 16.2 44 24 44z"
      />
      <path
        fill="#1976D2"
        d="M43.6 20.5H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.6-.4-3.5z"
      />
    </svg>
  );
}

const BUTTON_CLASS =
  'w-full sm:w-auto min-h-12 inline-flex items-center justify-center gap-3 px-6 py-3 rounded-xl bg-copa-purple-light border border-white/15 text-white font-semibold tracking-wide transition-all hover:border-copa-gold hover:shadow-[0_0_20px_rgba(0,255,156,0.25)] focus-visible:outline-2 focus-visible:outline-copa-gold disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:border-white/15 disabled:hover:shadow-none cursor-pointer';

function ButtonContent({ pending }: { pending: boolean }) {
  const { t } = useLocale();
  return (
    <>
      <GoogleIcon />
      <span>{pending ? t.auth.signingIn : t.auth.signInWithGoogle}</span>
    </>
  );
}

function ConnectedButton({
  onSuccess,
}: Pick<GoogleLoginButtonProps, 'onSuccess'>) {
  const { locale, t } = useLocale();
  const { login } = useAuth();
  const { scriptLoadedSuccessfully } = useGoogleOAuth();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [state] = useState(createOAuthState);

  // Fallback for browsers that block the popup: full-page redirect to Google,
  // finished by the /palpites/callback route.
  const redirectLogin = useGoogleLogin({
    flow: 'auth-code',
    ux_mode: 'redirect',
    redirect_uri: googleRedirectUri(),
    state,
  });

  const popupLogin = useGoogleLogin({
    flow: 'auth-code',
    onSuccess: async ({ code }) => {
      setPending(true);
      try {
        // Popup codes are exchanged with redirect_uri 'postmessage' (default).
        const user = await login(code);
        onSuccess?.(user);
      } catch {
        setError(t.auth.errorGeneric);
      } finally {
        setPending(false);
      }
    },
    onError: ({ error: code }) => {
      setPending(false);
      setError(
        code === 'access_denied' ? t.auth.errorCancelled : t.auth.errorGeneric,
      );
    },
    onNonOAuthError: ({ type }) => {
      setPending(false);
      if (type === 'popup_failed_to_open') {
        saveOAuthState(state);
        saveOAuthLocale(locale);
        redirectLogin();
      }
    },
  });

  return (
    <div className="flex flex-col items-center gap-3 w-full">
      <button
        type="button"
        className={BUTTON_CLASS}
        disabled={!scriptLoadedSuccessfully || pending}
        aria-busy={pending}
        onClick={() => {
          setError(null);
          // Busy until Google answers (code, error or popup closed), so
          // repeated clicks do not open several popups.
          setPending(true);
          popupLogin();
        }}
      >
        <ButtonContent pending={pending} />
      </button>
      {error && (
        <p role="alert" className="text-copa-red text-sm text-center">
          {error}
        </p>
      )}
    </div>
  );
}

/**
 * "Sign in with Google" button. Opens Google's consent popup (auth-code
 * flow), sends the code to POST /auth/google and stores the session in the
 * AuthProvider.
 */
export function GoogleLoginButton({
  onSuccess,
  clientId = GOOGLE_CLIENT_ID,
}: GoogleLoginButtonProps) {
  const { t } = useLocale();

  if (!clientId) {
    return (
      <div className="flex flex-col items-center gap-3 w-full">
        <button type="button" className={BUTTON_CLASS} disabled>
          <ButtonContent pending={false} />
        </button>
        <p className="text-white/50 text-sm text-center">
          {t.auth.notConfigured}
        </p>
      </div>
    );
  }

  return (
    <GoogleOAuthProvider clientId={clientId}>
      <ConnectedButton onSuccess={onSuccess} />
    </GoogleOAuthProvider>
  );
}
