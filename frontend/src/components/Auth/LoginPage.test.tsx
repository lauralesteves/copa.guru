// @vitest-environment happy-dom
import { act, cleanup, render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AuthContextValue } from '../../hooks/useAuth';
import { translations } from '../../i18n/translations';
import type { UserDTO } from '../../types/api';
import { PredictionsPage } from '../Predictions/PredictionsPage';
import { GoogleCallbackPage } from './GoogleCallbackPage';
import { LoginPage } from './LoginPage';

const google = vi.hoisted(() => ({
  onSuccess: undefined as
    | ((res: { code: string }) => void | Promise<void>)
    | undefined,
}));

vi.mock('@react-oauth/google', () => ({
  GoogleOAuthProvider: ({ children }: { children: ReactNode }) => children,
  useGoogleOAuth: () => ({ scriptLoadedSuccessfully: true }),
  useGoogleLogin: (options: {
    ux_mode?: string;
    onSuccess?: (res: { code: string }) => void | Promise<void>;
  }) => {
    if (options.ux_mode !== 'redirect') google.onSuccess = options.onSuccess;
    return vi.fn();
  },
}));

// The client ID is read from the env at import time; force a configured one.
vi.mock('../../lib/googleAuth', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../lib/googleAuth')>()),
  GOOGLE_CLIENT_ID: 'client-id',
}));

const auth = vi.hoisted(() => ({
  value: {} as Partial<AuthContextValue>,
}));
vi.mock('../../hooks/useAuth', () => ({ useAuth: () => auth.value }));

const t = translations.pt.auth;

const user: UserDTO = {
  id: 'u1',
  email: 'ana@example.com',
  name: 'Ana Souza',
  picture: 'https://example.com/ana.png',
  lastLoginAt: null,
  createdAt: '2026-01-01T00:00:00Z',
};

function renderAt(path: string, element: ReactNode, routePath: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path={routePath} element={element} />
        <Route path="/palpites" element={<p>palpites page</p>} />
      </Routes>
    </MemoryRouter>,
  );
}

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  vi.clearAllMocks();
});

describe('LoginPage', () => {
  it('shows the Google button and the legal links', () => {
    auth.value = { login: vi.fn() };
    renderAt('/entrar', <LoginPage />, '/entrar');

    expect(screen.getByRole('heading', { name: t.loginTitle })).toBeTruthy();
    expect(
      screen.getByRole('button', { name: t.signInWithGoogle }),
    ).toBeTruthy();
    expect(
      screen.getByRole('link', { name: translations.pt.footer.terms }),
    ).toBeTruthy();
  });

  it('redirects to /palpites after logging in', async () => {
    auth.value = { login: vi.fn().mockResolvedValue(user) };
    renderAt('/entrar', <LoginPage />, '/entrar');

    await act(() => google.onSuccess?.({ code: 'auth-code' }));

    expect(auth.value.login).toHaveBeenCalledWith('auth-code');
    expect(screen.getByText('palpites page')).toBeTruthy();
  });
});

describe('GoogleCallbackPage', () => {
  const route = '/palpites/callback';

  it('exchanges the code with the callback redirect URI', async () => {
    const login = vi.fn().mockResolvedValue(user);
    auth.value = { login };
    sessionStorage.setItem('copa-guru-oauth-state', 'abc');

    renderAt(
      `${route}?code=auth-code&state=abc`,
      <GoogleCallbackPage />,
      route,
    );

    expect(await screen.findByText('palpites page')).toBeTruthy();
    expect(login).toHaveBeenCalledOnce();
    expect(login).toHaveBeenCalledWith(
      'auth-code',
      `${window.location.origin}${route}`,
    );
    expect(sessionStorage.getItem('copa-guru-oauth-state')).toBeNull();
  });

  it('goes back to the language in use before leaving', async () => {
    const login = vi.fn().mockResolvedValue(user);
    auth.value = { login };
    sessionStorage.setItem('copa-guru-oauth-state', 'abc');
    sessionStorage.setItem('copa-guru-oauth-locale', 'en');

    render(
      <MemoryRouter initialEntries={[`${route}?code=auth-code&state=abc`]}>
        <Routes>
          <Route path={route} element={<GoogleCallbackPage />} />
          <Route path="/en/palpites" element={<p>english page</p>} />
        </Routes>
      </MemoryRouter>,
    );
    expect(screen.getByText(translations.en.auth.callbackLoading)).toBeTruthy();

    expect(await screen.findByText('english page')).toBeTruthy();
    // The redirect URI registered on Google never changes.
    expect(login).toHaveBeenCalledWith(
      'auth-code',
      `${window.location.origin}${route}`,
    );
  });

  it('rejects a response whose state does not match', () => {
    const login = vi.fn();
    auth.value = { login };
    sessionStorage.setItem('copa-guru-oauth-state', 'abc');

    renderAt(
      `${route}?code=auth-code&state=evil`,
      <GoogleCallbackPage />,
      route,
    );

    expect(login).not.toHaveBeenCalled();
    expect(screen.getByRole('alert').textContent).toBe(t.callbackError);
  });

  it('shows an error when Google returns one', () => {
    const login = vi.fn();
    auth.value = { login };

    renderAt(`${route}?error=access_denied`, <GoogleCallbackPage />, route);

    expect(login).not.toHaveBeenCalled();
    expect(screen.getByRole('link', { name: t.tryAgain })).toBeTruthy();
  });

  it('shows an error when the backend rejects the code', async () => {
    auth.value = { login: vi.fn().mockRejectedValue(new Error('bad code')) };
    sessionStorage.setItem('copa-guru-oauth-state', 'abc');

    renderAt(`${route}?code=bad&state=abc`, <GoogleCallbackPage />, route);

    expect((await screen.findByRole('alert')).textContent).toBe(
      t.callbackError,
    );
  });
});

describe('PredictionsPage', () => {
  it('shows the login page to anonymous users', () => {
    auth.value = { status: 'anonymous', user: null, login: vi.fn() };
    renderAt('/p', <PredictionsPage />, '/p');
    expect(screen.getByRole('heading', { name: t.loginTitle })).toBeTruthy();
  });
});
