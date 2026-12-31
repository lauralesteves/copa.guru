import { createContext, useContext } from 'react';
import type { UserDTO } from '../types/api';

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous';

export interface AuthContextValue {
  /** 'loading' while a stored session is being restored on page load. */
  status: AuthStatus;
  user: UserDTO | null;
  /** In-memory access token; the refresh token stays in localStorage. */
  accessToken: string | null;
  isAuthenticated: boolean;
  /**
   * Exchanges a Google OAuth authorization code for a session. redirectUri
   * defaults to the popup flow value ('postmessage').
   */
  login: (code: string, redirectUri?: string) => Promise<UserDTO>;
  /** Ends the session on the backend (best effort) and locally. */
  logout: () => Promise<void>;
  /** Rotates the tokens. Resolves to null when the session is gone. */
  refresh: () => Promise<string | null>;
}

export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within an AuthProvider');
  return ctx;
}
