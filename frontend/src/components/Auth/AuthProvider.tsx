import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from 'react';
import {
  AuthContext,
  type AuthContextValue,
  type AuthStatus,
} from '../../hooks/useAuth';
import { authApi, refreshSession } from '../../lib/api';
import {
  clearTokens,
  getAccessToken,
  getRefreshToken,
  setTokens,
  subscribeTokens,
} from '../../lib/tokenStorage';
import type { UserDTO } from '../../types/api';

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<UserDTO | null>(null);
  const [accessToken, setAccessToken] = useState<string | null>(getAccessToken);
  const [status, setStatus] = useState<AuthStatus>(() =>
    getRefreshToken() ? 'loading' : 'anonymous',
  );

  // Mirror the token store; a cleared session (logout or failed refresh
  // anywhere in the app) resets the user.
  useEffect(
    () =>
      subscribeTokens((token) => {
        setAccessToken(token);
        if (!token) {
          setUser(null);
          setStatus('anonymous');
        }
      }),
    [],
  );

  // Restore the session from the stored refresh token on load.
  useEffect(() => {
    if (!getRefreshToken()) return;
    let cancelled = false;
    (async () => {
      try {
        const token = getAccessToken() ?? (await refreshSession());
        if (!token) return;
        const me = await authApi.me();
        if (cancelled) return;
        setUser(me);
        setStatus('authenticated');
      } catch {
        // Backend unreachable: keep the refresh token for the next load.
        if (!cancelled) setStatus('anonymous');
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const login = useCallback(async (code: string, redirectUri?: string) => {
    const res = await authApi.loginWithGoogle(code, redirectUri);
    setTokens(res);
    setUser(res.user);
    setStatus('authenticated');
    return res.user;
  }, []);

  const logout = useCallback(async () => {
    try {
      // Goes through refresh-and-retry, so an expired access token still
      // revokes the refresh token on the backend.
      if (getAccessToken() || getRefreshToken()) await authApi.logout();
    } catch {
      // The local session is cleared anyway.
    } finally {
      clearTokens();
      setUser(null);
      setStatus('anonymous');
    }
  }, []);

  const refresh = useCallback(() => refreshSession(), []);

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      user,
      accessToken,
      isAuthenticated: status === 'authenticated' && user !== null,
      login,
      logout,
      refresh,
    }),
    [status, user, accessToken, login, logout, refresh],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
