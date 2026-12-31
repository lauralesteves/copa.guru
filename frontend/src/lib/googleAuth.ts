/** OAuth client ID of the Google Cloud project, from VITE_GOOGLE_CLIENT_ID. */
export const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID ?? '';

/** Route that receives the authorization code of the redirect flow. */
export const GOOGLE_CALLBACK_PATH = '/palpites/callback';

/** Where the user lands after logging in. */
export const LOGIN_REDIRECT_PATH = '/palpites';

const STATE_KEY = 'copa-guru-oauth-state';

/**
 * Redirect URI of the redirect flow (fallback when the popup cannot open).
 * Must be listed in the authorized redirect URIs of the OAuth client and is
 * sent to the backend as-is, since Google requires the same value on the
 * code exchange.
 */
export function googleRedirectUri(): string {
  return `${window.location.origin}${GOOGLE_CALLBACK_PATH}`;
}

/** Random value that ties the redirect callback to the request that started it. */
export function createOAuthState(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
}

export function saveOAuthState(state: string): void {
  try {
    sessionStorage.setItem(STATE_KEY, state);
  } catch {
    // Storage unavailable: the callback will reject the response.
  }
}

/**
 * Checks the `state` returned by Google against the saved one. The saved
 * value is removed, so each state is accepted once.
 */
export function consumeOAuthState(state: string | null): boolean {
  let saved: string | null = null;
  try {
    saved = sessionStorage.getItem(STATE_KEY);
    sessionStorage.removeItem(STATE_KEY);
  } catch {
    return false;
  }
  return Boolean(state) && state === saved;
}
