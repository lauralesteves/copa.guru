// @vitest-environment happy-dom
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AuthContextValue } from '../../hooks/useAuth';
import type { UserDTO } from '../../types/api';
import { UserMenu } from './UserMenu';

const auth = vi.hoisted(() => ({ value: {} as Partial<AuthContextValue> }));
vi.mock('../../hooks/useAuth', () => ({ useAuth: () => auth.value }));

const user: UserDTO = {
  id: 'u1',
  email: 'ana@example.com',
  name: 'Ana Souza',
  picture: '',
  lastLoginAt: null,
  createdAt: '2026-01-01T00:00:00Z',
};

function renderMenu(onNavigate?: () => void) {
  return render(
    <MemoryRouter>
      <UserMenu onNavigate={onNavigate} />
    </MemoryRouter>,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('UserMenu', () => {
  it('offers to sign in when logged out', () => {
    auth.value = { status: 'anonymous', user: null, logout: vi.fn() };
    const onNavigate = vi.fn();
    renderMenu(onNavigate);
    const link = screen.getByRole('link', { name: 'Entrar' });
    expect(link.getAttribute('href')).toBe('/palpites');
    fireEvent.click(link);
    expect(onNavigate).toHaveBeenCalledOnce();
  });

  it('renders nothing while the session is being restored', () => {
    auth.value = { status: 'loading', user: null, logout: vi.fn() };
    const { container } = renderMenu();
    expect(container.textContent).toBe('');
  });

  it('shows the first name and initials when there is no photo', () => {
    auth.value = { user, logout: vi.fn() };
    renderMenu();
    expect(screen.getByText('Ana')).toBeTruthy();
    expect(
      screen.getByRole('img', { name: 'Foto de Ana Souza' }).textContent,
    ).toBe('AS');
  });

  it('logs out and closes the menu', () => {
    const logout = vi.fn().mockResolvedValue(undefined);
    const onNavigate = vi.fn();
    auth.value = { user, logout };
    renderMenu(onNavigate);

    fireEvent.click(screen.getByRole('button', { name: 'Sair' }));

    expect(logout).toHaveBeenCalledOnce();
    expect(onNavigate).toHaveBeenCalledOnce();
  });
});
