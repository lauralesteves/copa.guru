// @vitest-environment happy-dom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthContext, type AuthContextValue } from '../../hooks/useAuth';
import { ApiError, leaderboardApi } from '../../lib/api';
import type { LeaderboardEntryDTO, UserDTO } from '../../types/api';
import { LEADERBOARD_PAGE_SIZE, LeaderboardPage } from './LeaderboardPage';

vi.mock('../../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../lib/api')>();
  return {
    ...actual,
    leaderboardApi: { list: vi.fn(), getUser: vi.fn() },
  };
});

const listMock = vi.mocked(leaderboardApi.list);
const getUserMock = vi.mocked(leaderboardApi.getUser);

function entry(rank: number, overrides: Partial<LeaderboardEntryDTO> = {}) {
  return {
    userId: `user-${rank}`,
    userName: `Player ${rank}`,
    userPicture: '',
    totalPoints: 100 - rank,
    exactScores: 5,
    correctResults: 10,
    totalPredictions: 20,
    rank,
    ...overrides,
  } satisfies LeaderboardEntryDTO;
}

function authValue(user: UserDTO | null): AuthContextValue {
  return {
    status: user ? 'authenticated' : 'anonymous',
    user,
    accessToken: user ? 'token' : null,
    isAuthenticated: !!user,
    login: vi.fn(),
    logout: vi.fn(),
    refresh: vi.fn(),
  };
}

const loggedUser: UserDTO = {
  id: 'user-5',
  email: 'p5@example.com',
  name: 'Player 5',
  picture: '',
  lastLoginAt: null,
  createdAt: '2026-01-01T00:00:00Z',
};

let lastSearch = '';
function LocationSpy() {
  lastSearch = useLocation().search;
  return null;
}

function renderPage({
  user = null,
  url = '/palpites/leaderboard',
}: { user?: UserDTO | null; url?: string } = {}) {
  return render(
    <AuthContext.Provider value={authValue(user)}>
      <MemoryRouter initialEntries={[url]}>
        <Routes>
          <Route
            path="/palpites/leaderboard"
            element={
              <>
                <LeaderboardPage />
                <LocationSpy />
              </>
            }
          />
        </Routes>
      </MemoryRouter>
    </AuthContext.Provider>,
  );
}

beforeEach(() => {
  window.scrollTo = vi.fn() as unknown as typeof window.scrollTo;
  listMock.mockResolvedValue({
    entries: Array.from({ length: 6 }, (_, i) => entry(i + 1)),
    total: 6,
  });
  getUserMock.mockImplementation((userId) =>
    Promise.resolve(entry(Number(userId.replace('user-', '')))),
  );
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  lastSearch = '';
});

describe('LeaderboardPage', () => {
  it('renders the ranking without login and fetches the first page', async () => {
    renderPage();

    expect(screen.getByTestId('leaderboard-loading')).toBeTruthy();
    const rows = await screen.findAllByTestId('leaderboard-row');

    expect(rows).toHaveLength(6);
    expect(within(rows[0]).getByText('Player 1')).toBeTruthy();
    expect(listMock).toHaveBeenCalledWith(
      { limit: LEADERBOARD_PAGE_SIZE, offset: 0 },
      expect.any(AbortSignal),
    );
    expect(getUserMock).not.toHaveBeenCalled();
  });

  it('sets the page title of the locale', async () => {
    document.title = 'Copa.Guru';
    renderPage();
    await screen.findAllByTestId('leaderboard-row');

    expect(document.title).toBe('Ranking de palpites — Copa.Guru');
  });

  it('highlights the top 3 with gold, silver and bronze', async () => {
    renderPage();
    const rows = await screen.findAllByTestId('leaderboard-row');

    expect(rows.map((r) => r.dataset.medal)).toEqual([
      'gold',
      'silver',
      'bronze',
      undefined,
      undefined,
      undefined,
    ]);
    expect(rows[0].querySelector('button')?.className).toContain('amber-300');
    expect(rows[1].querySelector('button')?.className).toContain('slate-300');
    expect(rows[2].querySelector('button')?.className).toContain('orange-400');
    expect(rows[3].querySelector('button')?.className).not.toMatch(
      /amber-300|slate-300|orange-400/,
    );
  });

  it('highlights the logged-in user row', async () => {
    renderPage({ user: loggedUser });
    const rows = await screen.findAllByTestId('leaderboard-row');

    const highlighted = rows.filter((r) => r.dataset.currentUser === 'true');
    expect(highlighted).toHaveLength(1);
    expect(within(highlighted[0]).getByText('Player 5')).toBeTruthy();
    expect(within(highlighted[0]).getByText('Você')).toBeTruthy();
    expect(highlighted[0].querySelector('button')?.className).toContain(
      'ring-copa-gold',
    );
    // Already visible in the list: no separate "your position" card.
    expect(screen.queryByTestId('my-position')).toBeNull();
  });

  it('shows the logged-in user position when they are on another page', async () => {
    listMock.mockResolvedValue({
      entries: [entry(1), entry(2), entry(3)],
      total: 60,
    });
    getUserMock.mockResolvedValue(entry(42, { userId: 'user-5' }));
    renderPage({ user: loggedUser });

    const card = await screen.findByTestId('my-position');
    expect(card.textContent).toContain('#42');
    expect(getUserMock).toHaveBeenCalledWith('user-5', expect.any(AbortSignal));
  });

  it('paginates with offset and page query param', async () => {
    listMock.mockResolvedValue({
      entries: Array.from({ length: LEADERBOARD_PAGE_SIZE }, (_, i) =>
        entry(i + 1),
      ),
      total: 45,
    });
    renderPage();

    await screen.findAllByTestId('leaderboard-row');
    expect(screen.getByText('Página 1 de 3')).toBeTruthy();
    expect(
      (screen.getByRole('button', { name: /Anterior/ }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);

    fireEvent.click(screen.getByRole('button', { name: /Próxima/ }));

    await waitFor(() =>
      expect(listMock).toHaveBeenLastCalledWith(
        { limit: LEADERBOARD_PAGE_SIZE, offset: LEADERBOARD_PAGE_SIZE },
        expect.any(AbortSignal),
      ),
    );
    expect(lastSearch).toBe('?page=2');
    expect(await screen.findByText('Página 2 de 3')).toBeTruthy();
  });

  it('starts on the page given in the URL', async () => {
    listMock.mockResolvedValue({ entries: [entry(41)], total: 41 });
    renderPage({ url: '/palpites/leaderboard?page=3' });

    await screen.findAllByTestId('leaderboard-row');
    expect(listMock).toHaveBeenCalledWith(
      { limit: LEADERBOARD_PAGE_SIZE, offset: 2 * LEADERBOARD_PAGE_SIZE },
      expect.any(AbortSignal),
    );
    expect(
      (screen.getByRole('button', { name: /Próxima/ }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
  });

  it('replaces an out-of-range page with the last page', async () => {
    listMock.mockImplementation(({ offset = 0 } = {}) =>
      Promise.resolve({
        entries: offset >= 45 ? [] : [entry(offset + 1)],
        total: 45,
      }),
    );
    renderPage({ url: '/palpites/leaderboard?page=9' });

    await waitFor(() => expect(lastSearch).toBe('?page=3'));
    expect(await screen.findByText('Página 3 de 3')).toBeTruthy();
    expect(listMock).toHaveBeenLastCalledWith(
      { limit: LEADERBOARD_PAGE_SIZE, offset: 2 * LEADERBOARD_PAGE_SIZE },
      expect.any(AbortSignal),
    );
    expect(
      screen.queryByText(
        'Ninguém pontuou ainda. Volte depois dos primeiros jogos!',
      ),
    ).toBeNull();
  });

  it('shows an error state and retries', async () => {
    listMock.mockRejectedValueOnce(new ApiError(500, 'boom', undefined));
    renderPage();

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('Não foi possível carregar o ranking.');

    fireEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));

    expect(await screen.findAllByTestId('leaderboard-row')).toHaveLength(6);
    expect(listMock).toHaveBeenCalledTimes(2);
  });

  it('shows an empty state when nobody is ranked', async () => {
    listMock.mockResolvedValue({ entries: [], total: 0 });
    renderPage();

    expect(
      await screen.findByText(
        'Ninguém pontuou ainda. Volte depois dos primeiros jogos!',
      ),
    ).toBeTruthy();
    expect(screen.queryByRole('navigation')).toBeNull();
  });

  it('opens the user profile card from a row', async () => {
    renderPage();
    const rows = await screen.findAllByTestId('leaderboard-row');

    fireEvent.click(within(rows[1]).getByRole('button'));

    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('Player 2')).toBeTruthy();
    expect(within(dialog).getByText(/Prata/)).toBeTruthy();
    expect(lastSearch).toBe('?u=user-2');
    expect(getUserMock).toHaveBeenCalledWith('user-2', expect.any(AbortSignal));

    fireEvent.click(within(dialog).getByRole('button', { name: 'Fechar' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(lastSearch).toBe('');
  });

  it('shows not found in the profile card for an unknown user', async () => {
    getUserMock.mockRejectedValue(
      new ApiError(404, 'user not found in leaderboard', undefined),
    );
    renderPage({ url: '/palpites/leaderboard?u=ghost' });

    const dialog = await screen.findByRole('dialog');
    expect(
      await within(dialog).findByText(
        'Participante não encontrado no ranking.',
      ),
    ).toBeTruthy();
  });
});
