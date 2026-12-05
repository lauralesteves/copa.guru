import type {
  BatchUpsertResponseDTO,
  LeaderboardEntryDTO,
  LeaderboardParams,
  LeaderboardResponseDTO,
  LoginResponseDTO,
  LogoutResponseDTO,
  MatchDetailDTO,
  MatchFilters,
  MatchListResponseDTO,
  MatchPredictionsResponseDTO,
  MyPredictionsFilters,
  MyPredictionsResponseDTO,
  PredictionInputDTO,
  RefreshResponseDTO,
  UserDTO,
} from '../types/api';
import {
  clearTokens,
  getAccessToken,
  getRefreshToken,
  setTokens,
} from './tokenStorage';

const DEFAULT_API_URL = 'http://localhost:3000';

/** Base URL of the backend API, from VITE_API_URL (no trailing slash). */
export const API_URL = (
  import.meta.env.VITE_API_URL || DEFAULT_API_URL
).replace(/\/+$/, '');

/**
 * Redirect URI of the Google auth-code popup flow
 * (`useGoogleLogin({ flow: 'auth-code' })`).
 */
export const GOOGLE_POPUP_REDIRECT_URI = 'postmessage';

/** Non-2xx response. `message` comes from the backend `error`/`errors` body. */
export class ApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, message: string, body: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.body = body;
  }
}

type QueryValue = string | number | boolean | undefined | null;

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: unknown;
  query?: Record<string, QueryValue>;
  /** Sends the access token and refreshes it once on 401. */
  auth?: boolean;
  /** With `auth`, set to false to skip the refresh-and-retry on 401. */
  retry?: boolean;
  signal?: AbortSignal;
}

function buildUrl(path: string, query?: Record<string, QueryValue>): string {
  const url = `${API_URL}${path.startsWith('/') ? path : `/${path}`}`;
  if (!query) return url;
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value !== undefined && value !== null && value !== '') {
      params.set(key, String(value));
    }
  }
  const qs = params.toString();
  return qs ? `${url}?${qs}` : url;
}

async function parseBody(res: Response): Promise<unknown> {
  const text = await res.text();
  if (!text) return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}

function errorMessage(status: number, body: unknown): string {
  if (body && typeof body === 'object') {
    const { error, errors, message } = body as {
      error?: unknown;
      errors?: unknown;
      message?: unknown;
    };
    if (typeof error === 'string') return error;
    if (Array.isArray(errors) && errors.length > 0) return errors.join('; ');
    if (typeof message === 'string') return message;
  }
  if (typeof body === 'string' && body) return body;
  return `request failed with status ${status}`;
}

async function send(
  path: string,
  options: RequestOptions,
  token: string | null,
): Promise<Response> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (options.body !== undefined) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = `Bearer ${token}`;
  return fetch(buildUrl(path, options.query), {
    method: options.method ?? 'GET',
    headers,
    body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
    signal: options.signal,
  });
}

/**
 * Sends a request to the backend and returns the parsed JSON body.
 * Authenticated requests get the Bearer token; on 401 the session is
 * refreshed once (shared by concurrent requests) and the request retried.
 */
export async function apiRequest<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  let token: string | null = null;
  if (options.auth) {
    token = getAccessToken();
    if (!token && getRefreshToken()) token = await refreshSession();
  }

  let res = await send(path, options, token);

  if (res.status === 401 && options.auth && options.retry !== false) {
    // Another request may have refreshed the session while this one was in
    // flight: reuse that token instead of rotating the refresh token again.
    const current = getAccessToken();
    const next =
      current && current !== token ? current : await refreshSession();
    if (next) res = await send(path, options, next);
  }

  const body = await parseBody(res);
  if (!res.ok)
    throw new ApiError(res.status, errorMessage(res.status, body), body);
  return body as T;
}

// Session refresh

let refreshInFlight: Promise<string | null> | null = null;

/** Statuses of POST /auth/refresh meaning the refresh token is no longer valid. */
const DEAD_SESSION_STATUSES = new Set([400, 401, 403, 404]);

async function doRefresh(): Promise<string | null> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    clearTokens();
    return null;
  }
  try {
    const tokens = await authApi.refresh(refreshToken);
    setTokens(tokens);
    return tokens.accessToken;
  } catch (err) {
    if (err instanceof ApiError && DEAD_SESSION_STATUSES.has(err.status)) {
      clearTokens();
      return null;
    }
    // Network or server failure: keep the session to retry later.
    throw err;
  }
}

/**
 * Rotates the tokens with the stored refresh token. Concurrent callers share
 * one request. Resolves to the new access token, or null when there is no
 * valid session anymore (the tokens are then cleared, i.e. logged out).
 */
export function refreshSession(): Promise<string | null> {
  if (!refreshInFlight) {
    refreshInFlight = doRefresh().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

// Domains

export const authApi = {
  /** POST /auth/google: exchanges a Google OAuth authorization code. */
  loginWithGoogle(code: string, redirectUri = GOOGLE_POPUP_REDIRECT_URI) {
    return apiRequest<LoginResponseDTO>('/auth/google', {
      method: 'POST',
      body: { code, redirectUri },
    });
  },
  /** POST /auth/refresh: rotates the tokens. Prefer refreshSession(). */
  refresh(refreshToken: string) {
    return apiRequest<RefreshResponseDTO>('/auth/refresh', {
      method: 'POST',
      body: { refreshToken },
    });
  },
  /** POST /auth/logout: invalidates the refresh token on the backend. */
  logout() {
    return apiRequest<LogoutResponseDTO>('/auth/logout', {
      method: 'POST',
      auth: true,
      retry: false,
    });
  },
  /** GET /auth/me: profile of the authenticated user. */
  me(signal?: AbortSignal) {
    return apiRequest<UserDTO>('/auth/me', { auth: true, signal });
  },
};

export const leaderboardApi = {
  /** GET /leaderboard: paginated ranking. */
  list(params: LeaderboardParams = {}, signal?: AbortSignal) {
    return apiRequest<LeaderboardResponseDTO>('/leaderboard', {
      query: { limit: params.limit, offset: params.offset },
      signal,
    });
  },
  /** GET /leaderboard/{userId}: position of one user. */
  getUser(userId: string, signal?: AbortSignal) {
    return apiRequest<LeaderboardEntryDTO>(
      `/leaderboard/${encodeURIComponent(userId)}`,
      { signal },
    );
  },
};

export const matchesApi = {
  /** GET /matches: every match ordered by number, optionally filtered. */
  list(filters: MatchFilters = {}, signal?: AbortSignal) {
    return apiRequest<MatchListResponseDTO>('/matches', {
      query: {
        stage: filters.stage,
        group: filters.group,
        status: filters.status,
      },
      signal,
    });
  },
  /** GET /matches/{matchNumber}: match with prediction count and distribution. */
  get(matchNumber: number, signal?: AbortSignal) {
    return apiRequest<MatchDetailDTO>(`/matches/${matchNumber}`, { signal });
  },
};

/**
 * Prediction endpoints of issue #25. Not deployed yet: paths and payloads
 * follow the issue and the prediction service (#24) and may change.
 */
export const predictionsApi = {
  /** PUT /predictions/batch: saves predictions; started matches are rejected. */
  batchUpsert(predictions: PredictionInputDTO[]) {
    return apiRequest<BatchUpsertResponseDTO>('/predictions/batch', {
      method: 'PUT',
      body: { predictions },
      auth: true,
    });
  },
  /** GET /predictions/me: the user's predictions with summary. */
  listMine(filters: MyPredictionsFilters = {}, signal?: AbortSignal) {
    return apiRequest<MyPredictionsResponseDTO>('/predictions/me', {
      query: { stage: filters.stage, group: filters.group },
      auth: true,
      signal,
    });
  },
  /** GET /predictions/match/{matchNumber}: everyone's predictions of a finished match. */
  listByMatch(matchNumber: number, signal?: AbortSignal) {
    return apiRequest<MatchPredictionsResponseDTO>(
      `/predictions/match/${matchNumber}`,
      { signal },
    );
  },
};
