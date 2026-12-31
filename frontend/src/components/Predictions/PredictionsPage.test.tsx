// @vitest-environment happy-dom
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthContext, type AuthContextValue } from '../../hooks/useAuth';
import { translations } from '../../i18n/translations';
import {
  ApiError,
  leaderboardApi,
  matchesApi,
  predictionsApi,
} from '../../lib/api';
import type {
  BatchUpsertResponseDTO,
  MatchDTO,
  PredictionDTO,
  UserDTO,
} from '../../types/api';
import { PredictionsPage } from './PredictionsPage';

vi.mock('../../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../lib/api')>()),
  leaderboardApi: { list: vi.fn(), getUser: vi.fn() },
  matchesApi: { list: vi.fn(), get: vi.fn() },
  predictionsApi: { batchUpsert: vi.fn(), listMine: vi.fn() },
}));
vi.mock('../../data/fetchData', () => ({
  fetchWorldCupData: vi.fn().mockResolvedValue(null),
}));

const listMatches = vi.mocked(matchesApi.list);
const listMine = vi.mocked(predictionsApi.listMine);
const batchUpsert = vi.mocked(predictionsApi.batchUpsert);
const getUser = vi.mocked(leaderboardApi.getUser);

const t = translations.pt.myPredictions;
const HOUR = 3_600_000;

const user: UserDTO = {
  id: 'u1',
  email: 'ana@example.com',
  name: 'Ana Souza',
  picture: 'https://example.com/ana.png',
  lastLoginAt: null,
  createdAt: '2026-01-01T00:00:00Z',
};

function match(matchNumber: number, overrides: Partial<MatchDTO> = {}) {
  return {
    id: `m${matchNumber}`,
    matchNumber,
    team1: `A${matchNumber}`,
    team2: `B${matchNumber}`,
    goals1: null,
    goals2: null,
    date: new Date(Date.now() + matchNumber * HOUR).toISOString(),
    stadium: 'Estadio Azteca',
    city: 'Cidade do México',
    group: 'A',
    stage: 'GROUP_STAGE',
    status: 'SCHEDULED',
    updatedAt: '2026-06-01T00:00:00Z',
    ...overrides,
  } satisfies MatchDTO;
}

function prediction(
  matchNumber: number,
  goals1: number,
  goals2: number,
  points: number | null = null,
): PredictionDTO {
  return {
    id: `p${matchNumber}`,
    matchId: `m${matchNumber}`,
    matchNumber,
    goals1,
    goals2,
    points,
    createdAt: '2026-06-01T00:00:00Z',
    updatedAt: '2026-06-01T00:00:00Z',
  };
}

function mockData(matches: MatchDTO[], predictions: PredictionDTO[] = []) {
  listMatches.mockResolvedValue({ matches, total: matches.length });
  listMine.mockResolvedValue({
    predictions,
    summary: {
      total: predictions.length,
      exactScores: 0,
      correctResults: 0,
      totalPoints: predictions.reduce((sum, p) => sum + (p.points ?? 0), 0),
    },
  });
}

function page(loggedUser: UserDTO | null = user) {
  const value: AuthContextValue = {
    status: loggedUser ? 'authenticated' : 'anonymous',
    user: loggedUser,
    accessToken: loggedUser ? 'token' : null,
    isAuthenticated: !!loggedUser,
    login: vi.fn(),
    logout: vi.fn(),
    refresh: vi.fn(),
  };
  return (
    <AuthContext.Provider value={value}>
      <MemoryRouter>
        <PredictionsPage />
      </MemoryRouter>
    </AuthContext.Provider>
  );
}

async function card(matchNumber: number): Promise<HTMLElement> {
  await screen.findAllByTestId('prediction-card');
  const element = document.getElementById(`match-${matchNumber}`);
  if (!element) throw new Error(`no card for match ${matchNumber}`);
  return element;
}

function inputs(element: HTMLElement) {
  return within(element).getAllByRole('textbox') as HTMLInputElement[];
}

async function type(matchNumber: number, goals1: string, goals2: string) {
  const [first, second] = inputs(await card(matchNumber));
  if (first.value !== goals1) {
    fireEvent.change(first, { target: { value: goals1 } });
  }
  if (second.value !== goals2) {
    fireEvent.change(second, { target: { value: goals2 } });
  }
}

function save() {
  fireEvent.click(screen.getByRole('button', { name: t.save }));
}

const feedback = () => screen.findByTestId('save-feedback');

beforeEach(() => {
  sessionStorage.clear();
  mockData([match(1), match(2), match(3)]);
  getUser.mockRejectedValue(new ApiError(404, 'not found', null));
  batchUpsert.mockImplementation(async (items) => ({
    saved: items.length,
    rejected: [],
  }));
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.clearAllMocks();
});

describe('loading', () => {
  it('greets the user and shows the summary', async () => {
    mockData([match(1), match(2)], [prediction(1, 1, 0, 5)]);
    getUser.mockResolvedValue({
      userId: 'u1',
      userName: 'Ana Souza',
      userPicture: '',
      totalPoints: 5,
      exactScores: 0,
      correctResults: 1,
      totalPredictions: 1,
      rank: 7,
    });
    render(page());

    expect(
      screen.getByRole('heading', { name: 'Olá, Ana Souza!' }),
    ).toBeTruthy();
    expect(screen.getByTestId('predictions-loading')).toBeTruthy();
    const summary = await screen.findByRole('region', { name: t.summary });
    expect(await within(summary).findByText('#7')).toBeTruthy();
    expect(within(summary).getByText('5')).toBeTruthy();
    expect(summary.textContent).toContain('1/2');
  });

  it('tells when the user has no ranking position yet', async () => {
    render(page());
    expect(await screen.findByText(t.notRanked)).toBeTruthy();
  });

  it('keeps the form usable when the ranking fails', async () => {
    getUser.mockRejectedValue(new TypeError('network'));
    render(page());
    expect(await screen.findByText(t.rankUnavailable)).toBeTruthy();
    expect(inputs(await card(1))).toHaveLength(2);
  });

  it('shows an error and retries', async () => {
    listMine.mockRejectedValueOnce(new TypeError('network'));
    render(page());

    expect((await screen.findByRole('alert')).textContent).toContain(
      t.loadError,
    );
    fireEvent.click(
      screen.getByRole('button', { name: translations.pt.leaderboard.retry }),
    );
    expect(await screen.findAllByTestId('prediction-card')).toHaveLength(3);
  });

  it('shows an empty state without matches', async () => {
    mockData([]);
    render(page());
    expect(await screen.findByText(t.empty)).toBeTruthy();
    expect(screen.queryByRole('button', { name: t.save })).toBeNull();
  });
});

describe('cards', () => {
  it('has inputs only for open matches', async () => {
    mockData(
      [
        match(1),
        match(2, { status: 'LIVE', goals1: 0, goals2: 0 }),
        match(3, { status: 'FINISHED', goals1: 2, goals2: 1 }),
        match(4, { team1: '', team2: '', stage: 'FINAL', group: undefined }),
      ],
      [prediction(2, 1, 1), prediction(3, 2, 1, 10)],
    );
    render(page());

    expect(inputs(await card(1))).toHaveLength(2);
    for (const number of [2, 3, 4]) {
      expect(within(await card(number)).queryByRole('textbox')).toBeNull();
    }
    expect((await card(2)).textContent).toContain(t.states.awaiting);
    expect((await card(2)).textContent).toContain('1 x 1');
    expect((await card(3)).dataset.state).toBe('exact');
    expect((await card(3)).textContent).toContain('+10 pontos');
    expect((await card(4)).textContent).toContain(translations.pt.groups.tbd);
    // Only a finished match has public predictions.
    const links = screen.getAllByRole('link', {
      name: /Ver palpites de todos/,
    });
    expect(links.map((link) => link.getAttribute('href'))).toEqual([
      '/palpites/jogo/3',
    ]);
  });

  it('labels the inputs and accepts only 0 to 99', async () => {
    render(page());
    await card(1);
    const input = screen.getByLabelText(
      'Gols de A1 no jogo 1',
    ) as HTMLInputElement;

    fireEvent.change(input, { target: { value: '99' } });
    fireEvent.change(input, { target: { value: '100' } });
    fireEvent.change(input, { target: { value: '-1' } });
    expect(input.value).toBe('99');
    fireEvent.keyDown(input, { key: 'ArrowUp' });
    expect(input.value).toBe('99');
    fireEvent.keyDown(input, { key: 'ArrowDown' });
    expect(input.value).toBe('98');
  });

  it('switches between date and group sections', async () => {
    mockData([match(1), match(2, { group: 'B' })]);
    render(page());
    await card(1);
    fireEvent.click(screen.getByRole('button', { name: t.byGroup }));
    expect(
      screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent),
    ).toEqual(['Grupo A', 'Grupo B']);
  });

  it('locks a match that starts while the page is open', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    mockData([
      match(1, { date: new Date(Date.now() + 60_000).toISOString() }),
      match(2),
    ]);
    render(page());
    await type(1, '2', '1');

    await act(() => vi.advanceTimersByTimeAsync(70_000));

    const started = await card(1);
    expect(started.dataset.state).toBe('awaiting');
    expect(started.textContent).toContain('2 x 1 não foi salvo a tempo');
    save();
    expect(batchUpsert).not.toHaveBeenCalled();
  });
});

describe('saving', () => {
  it('sends only changed and complete predictions', async () => {
    mockData([match(1), match(2), match(3), match(4)], [prediction(1, 1, 0)]);
    render(page());
    await type(1, '1', '0');
    await type(2, '0', '0');
    await type(3, '2', '');
    save();

    expect((await feedback()).dataset.kind).toBe('success');
    expect(batchUpsert).toHaveBeenCalledExactlyOnceWith([
      { matchNumber: 2, goals1: 0, goals2: 0 },
    ]);
    expect(
      screen.getByText('1 palpite incompleto não será enviado'),
    ).toBeTruthy();
    expect(
      screen.getByRole('region', { name: t.summary }).textContent,
    ).toContain('2/4');

    // Nothing left to send.
    save();
    expect(batchUpsert).toHaveBeenCalledOnce();
  });

  it('ignores a second submit while saving and keeps what is typed meanwhile', async () => {
    let resolve: (value: BatchUpsertResponseDTO) => void = () => {};
    batchUpsert.mockReturnValue(
      new Promise((r) => {
        resolve = r;
      }),
    );
    render(page());
    await type(1, '1', '0');
    save();
    fireEvent.click(screen.getByRole('button', { name: t.saving }));
    await type(1, '3', '0');
    await act(async () => resolve({ saved: 1, rejected: [] }));

    expect(batchUpsert).toHaveBeenCalledOnce();
    expect(inputs(await card(1))[0].value).toBe('3');
    expect(screen.getByText('1 palpite para salvar')).toBeTruthy();
  });

  it('reports a partial failure and keeps the rejected draft', async () => {
    batchUpsert.mockResolvedValue({
      saved: 1,
      rejected: [
        {
          index: 1,
          matchNumber: 2,
          code: 'MATCH_NOT_FOUND',
          reason: 'match not found',
        },
      ],
    });
    render(page());
    await type(1, '1', '0');
    await type(2, '2', '2');
    save();

    const banner = await feedback();
    expect(banner.dataset.kind).toBe('partial');
    expect(banner.textContent).toContain('1 palpite salvo. 1 não foi aceito:');
    expect(banner.textContent).toContain(t.rejections.MATCH_NOT_FOUND);
    expect(banner.textContent).not.toContain('match not found');
    const rejected = await card(2);
    expect(inputs(rejected).map((i) => i.value)).toEqual(['2', '2']);
    expect(inputs(rejected)[0].getAttribute('aria-invalid')).toBe('true');

    await type(2, '2', '3');
    expect(inputs(rejected)[0].getAttribute('aria-invalid')).toBeNull();
    expect(screen.getByText('1 palpite para salvar')).toBeTruthy();
  });

  it('locks a match the backend refused as closed and reloads the list', async () => {
    batchUpsert.mockResolvedValue({
      saved: 0,
      rejected: [
        {
          index: 0,
          matchNumber: 1,
          code: 'PREDICTION_CLOSED',
          reason: 'predictions are closed for this match',
        },
      ],
    });
    render(page());
    await type(1, '1', '0');
    save();

    expect((await feedback()).dataset.kind).toBe('rejected');
    expect((await card(1)).dataset.state).toBe('awaiting');
    await waitFor(() => expect(listMatches).toHaveBeenCalledTimes(2));
  });

  it('keeps the drafts when the request fails', async () => {
    batchUpsert.mockRejectedValueOnce(new TypeError('network'));
    render(page());
    await type(1, '1', '0');
    save();

    expect((await feedback()).textContent).toContain(t.saveError);
    expect(inputs(await card(1)).map((i) => i.value)).toEqual(['1', '0']);
    save();
    await waitFor(() =>
      expect(screen.getByTestId('save-feedback').dataset.kind).toBe('success'),
    );
  });

  it('restores the drafts after an expired session', async () => {
    batchUpsert.mockRejectedValue(new ApiError(401, 'unauthorized', null));
    const view = render(page());
    await type(1, '4', '2');
    save();
    await feedback();

    view.rerender(page(null));
    expect(screen.getByRole('alert').textContent).toBe(t.sessionExpired);

    view.rerender(page());
    expect(inputs(await card(1)).map((i) => i.value)).toEqual(['4', '2']);

    // A later logout is not an expired session.
    view.rerender(page(null));
    expect(screen.queryByText(t.sessionExpired)).toBeNull();
  });
});
