import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  API_URL,
  ApiError,
  authApi,
  leaderboardApi,
  matchesApi,
  predictionsApi,
  refreshSession,
} from './api';
import {
  REFRESH_TOKEN_KEY,
  clearTokens,
  getAccessToken,
  getRefreshToken,
  setTokens,
} from './tokenStorage';

function json(status: number, body?: unknown): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function memoryStorage(): Storage {
  const data = new Map<string, string>();
  return {
    get length() {
      return data.size;
    },
    clear: () => data.clear(),
    getItem: (k) => data.get(k) ?? null,
    key: (i) => [...data.keys()][i] ?? null,
    removeItem: (k) => {
      data.delete(k);
    },
    setItem: (k, v) => {
      data.set(k, String(v));
    },
  };
}

type Handler = (url: string, init: RequestInit) => Response | Promise<Response>;

let fetchMock: ReturnType<typeof vi.fn<Handler>>;

function mockFetch(handler: Handler) {
  fetchMock = vi.fn<Handler>(handler);
  vi.stubGlobal('fetch', fetchMock);
}

function authHeader(init: RequestInit): string | undefined {
  return (init.headers as Record<string, string>).Authorization;
}

function calls(path: string) {
  return fetchMock.mock.calls.filter(([url]) =>
    url.startsWith(`${API_URL}${path}`),
  );
}

beforeEach(() => {
  vi.stubGlobal('localStorage', memoryStorage());
  clearTokens();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('public endpoints', () => {
  it('builds the URL with query params and no Authorization header', async () => {
    setTokens({ accessToken: 'a1', refreshToken: 'r1' });
    mockFetch(() => json(200, { matches: [], total: 0 }));

    await matchesApi.list({ stage: 'GROUP_STAGE', group: 'A' });

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe(`${API_URL}/matches?stage=GROUP_STAGE&group=A`);
    expect(init.method).toBe('GET');
    expect(authHeader(init)).toBeUndefined();
  });

  it('omits empty query params', async () => {
    mockFetch(() => json(200, { entries: [], total: 0 }));
    await leaderboardApi.list();
    expect(fetchMock.mock.calls[0][0]).toBe(`${API_URL}/leaderboard`);
  });

  it('throws ApiError with the backend error message', async () => {
    mockFetch(() => json(404, { error: 'match not found' }));
    const err = await matchesApi.get(999).catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(404);
    expect(err.message).toBe('match not found');
  });

  it('joins validation errors', async () => {
    mockFetch(() => json(400, { errors: ['missing "code" in body', 'x'] }));
    const err = await authApi.loginWithGoogle('').catch((e) => e);
    expect(err.message).toBe('missing "code" in body; x');
  });

  it('sends the login body with the popup redirect URI by default', async () => {
    mockFetch(() =>
      json(200, { accessToken: 'a', refreshToken: 'r', user: {} }),
    );
    await authApi.loginWithGoogle('google-code');
    const [, init] = fetchMock.mock.calls[0];
    expect(JSON.parse(init.body as string)).toEqual({
      code: 'google-code',
      redirectUri: 'postmessage',
    });
  });
});

describe('authenticated requests', () => {
  it('sends the access token as Bearer', async () => {
    setTokens({ accessToken: 'a1', refreshToken: 'r1' });
    mockFetch(() => json(200, { id: 'u1' }));

    await authApi.me();

    expect(authHeader(fetchMock.mock.calls[0][1])).toBe('Bearer a1');
  });

  it('refreshes on 401 and retries with the new token', async () => {
    setTokens({ accessToken: 'expired', refreshToken: 'r1' });
    mockFetch((url, init) => {
      if (url.endsWith('/auth/refresh')) {
        return json(200, { accessToken: 'a2', refreshToken: 'r2' });
      }
      return authHeader(init) === 'Bearer a2'
        ? json(200, { id: 'u1' })
        : json(401, { error: 'unauthorized' });
    });

    await expect(authApi.me()).resolves.toEqual({ id: 'u1' });
    expect(getAccessToken()).toBe('a2');
    expect(getRefreshToken()).toBe('r2');
    expect(JSON.parse(calls('/auth/refresh')[0][1].body as string)).toEqual({
      refreshToken: 'r1',
    });
  });

  it('shares one refresh between concurrent 401s', async () => {
    setTokens({ accessToken: 'expired', refreshToken: 'r1' });
    mockFetch(async (url, init) => {
      if (url.endsWith('/auth/refresh')) {
        await new Promise((r) => setTimeout(r, 10));
        return json(200, { accessToken: 'a2', refreshToken: 'r2' });
      }
      return authHeader(init) === 'Bearer a2'
        ? json(200, { ok: true })
        : json(401);
    });

    await Promise.all([
      authApi.me(),
      predictionsApi.listMine(),
      predictionsApi.batchUpsert([{ matchNumber: 1, goals1: 2, goals2: 1 }]),
    ]);

    expect(calls('/auth/refresh')).toHaveLength(1);
  });

  it('reuses a token refreshed by another request instead of refreshing again', async () => {
    setTokens({ accessToken: 'old', refreshToken: 'r1' });
    mockFetch(async (url, init) => {
      if (url.endsWith('/auth/me') && authHeader(init) === 'Bearer old') {
        // Session rotated elsewhere while this request was in flight.
        setTokens({ accessToken: 'new', refreshToken: 'r2' });
        return json(401);
      }
      return json(200, { id: 'u1' });
    });

    await authApi.me();

    expect(calls('/auth/refresh')).toHaveLength(0);
    expect(authHeader(calls('/auth/me')[1][1])).toBe('Bearer new');
  });

  it('logs out without looping when the refresh itself returns 401', async () => {
    setTokens({ accessToken: 'expired', refreshToken: 'revoked' });
    mockFetch(() => json(401, { error: 'unauthorized' }));

    const err = await authApi.me().catch((e) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(401);
    expect(calls('/auth/refresh')).toHaveLength(1);
    expect(calls('/auth/me')).toHaveLength(1);
    expect(getAccessToken()).toBeNull();
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBeNull();
  });

  it('keeps the session when the refresh fails with a server error', async () => {
    setTokens({ accessToken: 'expired', refreshToken: 'r1' });
    mockFetch((url) =>
      url.endsWith('/auth/refresh')
        ? json(500, { error: 'internal server error' })
        : json(401),
    );

    await expect(authApi.me()).rejects.toMatchObject({ status: 500 });
    expect(getRefreshToken()).toBe('r1');
  });

  it('refreshes before the first request when only the refresh token is stored', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'r1');
    mockFetch((url) =>
      url.endsWith('/auth/refresh')
        ? json(200, { accessToken: 'a2', refreshToken: 'r2' })
        : json(200, { id: 'u1' }),
    );

    await authApi.me();

    expect(calls('/auth/me')).toHaveLength(1);
    expect(authHeader(calls('/auth/me')[0][1])).toBe('Bearer a2');
  });

  it('does not refresh on 403', async () => {
    setTokens({ accessToken: 'a1', refreshToken: 'r1' });
    mockFetch(() => json(403, { error: 'match not finished' }));

    await expect(predictionsApi.listMine()).rejects.toMatchObject({
      status: 403,
      message: 'match not finished',
    });
    expect(calls('/auth/refresh')).toHaveLength(0);
    expect(calls('/predictions/me')).toHaveLength(1);
    expect(getAccessToken()).toBe('a1');
  });

  it('refreshes an expired token so logout reaches the backend', async () => {
    setTokens({ accessToken: 'expired', refreshToken: 'r1' });
    mockFetch((url, init) => {
      if (url.endsWith('/auth/refresh')) {
        return json(200, { accessToken: 'a2', refreshToken: 'r2' });
      }
      return authHeader(init) === 'Bearer a2'
        ? json(200, { message: 'logged out' })
        : json(401);
    });

    await expect(authApi.logout()).resolves.toEqual({ message: 'logged out' });
    expect(calls('/auth/refresh')).toHaveLength(1);
    expect(authHeader(calls('/auth/logout')[1][1])).toBe('Bearer a2');
  });

  it('refreshes before logout when only the refresh token is stored', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'r1');
    mockFetch((url) =>
      url.endsWith('/auth/refresh')
        ? json(200, { accessToken: 'a2', refreshToken: 'r2' })
        : json(200, { message: 'logged out' }),
    );

    await authApi.logout();

    expect(calls('/auth/logout')).toHaveLength(1);
    expect(authHeader(calls('/auth/logout')[0][1])).toBe('Bearer a2');
  });
});

describe('refreshSession', () => {
  it('resolves to null and clears tokens without a refresh token', async () => {
    mockFetch(() => json(200));
    await expect(refreshSession()).resolves.toBeNull();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
