// @vitest-environment happy-dom
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { translations } from '../../i18n/translations';
import type { UserDTO } from '../../types/api';
import { GoogleLoginButton } from './GoogleLoginButton';

interface LoginOptions {
  ux_mode?: 'popup' | 'redirect';
  redirect_uri?: string;
  state?: string;
  onSuccess?: (res: { code: string }) => void | Promise<void>;
  onError?: (res: { error?: string }) => void;
  onNonOAuthError?: (err: { type: string }) => void;
}

const google = vi.hoisted(() => ({
  scriptLoaded: true,
  popup: vi.fn(),
  redirect: vi.fn(),
  options: {} as Record<'popup' | 'redirect', LoginOptions>,
}));

vi.mock('@react-oauth/google', () => ({
  GoogleOAuthProvider: ({ children }: { children: ReactNode }) => children,
  useGoogleOAuth: () => ({ scriptLoadedSuccessfully: google.scriptLoaded }),
  useGoogleLogin: (options: LoginOptions) => {
    const mode = options.ux_mode === 'redirect' ? 'redirect' : 'popup';
    google.options[mode] = options;
    return google[mode];
  },
}));

const auth = vi.hoisted(() => ({ login: vi.fn() }));
vi.mock('../../hooks/useAuth', () => ({ useAuth: () => auth }));

const t = translations.pt.auth;

const user: UserDTO = {
  id: 'u1',
  email: 'ana@example.com',
  name: 'Ana Souza',
  picture: 'https://example.com/ana.png',
  lastLoginAt: null,
  createdAt: '2026-01-01T00:00:00Z',
};

function button(): HTMLButtonElement {
  return screen.getByRole('button') as HTMLButtonElement;
}

describe('GoogleLoginButton', () => {
  beforeEach(() => {
    google.scriptLoaded = true;
    sessionStorage.clear();
  });

  afterEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it('is disabled with a notice when no client ID is configured', () => {
    render(<GoogleLoginButton clientId="" />);
    expect(button().disabled).toBe(true);
    expect(screen.getByText(t.notConfigured)).toBeTruthy();
  });

  it('is disabled until the Google script loads', () => {
    google.scriptLoaded = false;
    render(<GoogleLoginButton clientId="client-id" />);
    expect(button().disabled).toBe(true);
  });

  it('opens the Google popup on click', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    fireEvent.click(button());
    expect(google.popup).toHaveBeenCalledOnce();
    expect(google.redirect).not.toHaveBeenCalled();
  });

  it('exchanges the code with the popup redirect URI and reports the user', async () => {
    auth.login.mockResolvedValue(user);
    const onSuccess = vi.fn();
    render(<GoogleLoginButton clientId="client-id" onSuccess={onSuccess} />);

    await act(() => google.options.popup.onSuccess?.({ code: 'auth-code' }));

    expect(auth.login).toHaveBeenCalledWith('auth-code');
    expect(onSuccess).toHaveBeenCalledWith(user);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('shows an error when the backend rejects the code', async () => {
    auth.login.mockRejectedValue(new Error('invalid code'));
    const onSuccess = vi.fn();
    render(<GoogleLoginButton clientId="client-id" onSuccess={onSuccess} />);

    await act(() => google.options.popup.onSuccess?.({ code: 'bad' }));

    expect(onSuccess).not.toHaveBeenCalled();
    expect(screen.getByRole('alert').textContent).toBe(t.errorGeneric);
    expect(button().disabled).toBe(false);
  });

  it('shows a cancelled message when the user denies access', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    act(() => google.options.popup.onError?.({ error: 'access_denied' }));
    expect(screen.getByRole('alert').textContent).toBe(t.errorCancelled);
  });

  it('falls back to the redirect flow when the popup is blocked', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    const { redirect_uri, state } = google.options.redirect;
    expect(redirect_uri).toBe(`${window.location.origin}/palpites/callback`);
    expect(state).toMatch(/^[0-9a-f]{32}$/);

    act(() =>
      google.options.popup.onNonOAuthError?.({ type: 'popup_failed_to_open' }),
    );

    expect(google.redirect).toHaveBeenCalledOnce();
    expect(sessionStorage.getItem('copa-guru-oauth-state')).toBe(state);
  });

  it('stays disabled while the popup is open and re-enables when it closes', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    fireEvent.click(button());
    expect(button().disabled).toBe(true);
    fireEvent.click(button());
    expect(google.popup).toHaveBeenCalledOnce();

    act(() => google.options.popup.onNonOAuthError?.({ type: 'popup_closed' }));
    expect(button().disabled).toBe(false);
  });

  it('re-enables the button when Google returns an error', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    fireEvent.click(button());
    act(() => google.options.popup.onError?.({ error: 'access_denied' }));
    expect(button().disabled).toBe(false);
  });

  it('ignores a popup closed by the user', () => {
    render(<GoogleLoginButton clientId="client-id" />);
    act(() => google.options.popup.onNonOAuthError?.({ type: 'popup_closed' }));
    expect(google.redirect).not.toHaveBeenCalled();
    expect(screen.queryByRole('alert')).toBeNull();
  });
});
