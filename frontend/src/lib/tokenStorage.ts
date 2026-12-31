// Session token store shared by the API client and the auth context.
// The access token lives only in memory; the refresh token is persisted in
// localStorage so a session survives page reloads.

export const REFRESH_TOKEN_KEY = 'copa-guru-refresh-token';

export interface SessionTokens {
  accessToken: string;
  refreshToken: string;
}

type Listener = (accessToken: string | null) => void;

let accessToken: string | null = null;
const listeners = new Set<Listener>();

function notify() {
  for (const listener of listeners) listener(accessToken);
}

export function getAccessToken(): string | null {
  return accessToken;
}

export function getRefreshToken(): string | null {
  try {
    return localStorage.getItem(REFRESH_TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setTokens(tokens: SessionTokens) {
  accessToken = tokens.accessToken;
  try {
    localStorage.setItem(REFRESH_TOKEN_KEY, tokens.refreshToken);
  } catch {
    // storage unavailable (private mode, quota): session lasts until reload
  }
  notify();
}

export function clearTokens() {
  const hadSession = accessToken !== null || getRefreshToken() !== null;
  accessToken = null;
  try {
    localStorage.removeItem(REFRESH_TOKEN_KEY);
  } catch {
    // ignore
  }
  if (hadSession) notify();
}

/** Subscribes to access token changes. Returns the unsubscribe function. */
export function subscribeTokens(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
