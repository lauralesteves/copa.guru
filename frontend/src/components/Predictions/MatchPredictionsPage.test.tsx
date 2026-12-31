// @vitest-environment happy-dom
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { translations } from '../../i18n/translations';
import { ApiError, predictionsApi } from '../../lib/api';
import type { MatchDTO, MatchPredictionDTO } from '../../types/api';
import { MatchPredictionsPage } from './MatchPredictionsPage';

vi.mock('../../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../lib/api')>()),
  predictionsApi: { listByMatch: vi.fn() },
}));
vi.mock('../../data/fetchData', () => ({
  fetchWorldCupData: vi.fn().mockResolvedValue(null),
}));

const listByMatch = vi.mocked(predictionsApi.listByMatch);
const t = translations.pt.matchPredictions;

const match: MatchDTO = {
  id: 'm7',
  matchNumber: 7,
  team1: 'BRA',
  team2: 'MAR',
  goals1: 2,
  goals2: 1,
  date: '2026-06-13T22:00:00Z',
  stadium: 'MetLife Stadium',
  city: 'New Jersey',
  group: 'C',
  stage: 'GROUP_STAGE',
  status: 'FINISHED',
  updatedAt: '2026-06-14T00:00:00Z',
};

function prediction(
  userName: string,
  goals1: number,
  goals2: number,
  points: number | null,
): MatchPredictionDTO {
  return {
    prediction: {
      id: userName,
      matchId: 'm7',
      matchNumber: 7,
      goals1,
      goals2,
      points,
      createdAt: '2026-06-01T00:00:00Z',
      updatedAt: '2026-06-01T00:00:00Z',
    },
    userName,
    userPicture: '',
  };
}

function renderPage(id = '7') {
  return render(
    <MemoryRouter initialEntries={[`/palpites/jogo/${id}`]}>
      <Routes>
        <Route path="/palpites/jogo/:id" element={<MatchPredictionsPage />} />
      </Routes>
    </MemoryRouter>,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('MatchPredictionsPage', () => {
  it('shows the result and the predictions, best first', async () => {
    listByMatch.mockResolvedValue({
      match,
      predictions: [
        prediction('Bia', 0, 0, 0),
        prediction('Davi', 1, 0, null),
        prediction('Caio', 1, 0, 5),
        prediction('Ana', 2, 1, 10),
      ],
    });
    renderPage();
    expect(screen.getByTestId('match-predictions-loading')).toBeTruthy();

    const rows = await screen.findAllByTestId('match-prediction');
    expect(rows.map((row) => row.dataset.state)).toEqual([
      'exact',
      'correct',
      'wrong',
      'scoring',
    ]);
    expect(rows[0].textContent).toContain('Ana');
    expect(rows[0].textContent).toContain('2 x 1');
    expect(rows[0].textContent).toContain('+10 pontos');
    expect(screen.getByText('4 palpites')).toBeTruthy();
    expect(
      screen.getByRole('region', { name: 'Resultado' }).textContent,
    ).toContain('2 x 1');
    expect(listByMatch.mock.calls[0][0]).toBe(7);
    expect(document.title).toBe('Palpites do jogo 7 | Copa.Guru');
  });

  it('tells when nobody predicted', async () => {
    listByMatch.mockResolvedValue({ match, predictions: [] });
    renderPage();
    expect(await screen.findByText(t.empty)).toBeTruthy();
  });

  it.each([
    [400, t.invalid],
    [403, t.notFinished],
    [404, t.notFound],
  ])('explains a %i without offering a retry', async (status, message) => {
    listByMatch.mockRejectedValue(new ApiError(status, 'reason', null));
    renderPage();
    expect(await screen.findByText(message)).toBeTruthy();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it.each(['abc', '0', '-1', '1.5'])(
    'does not ask the backend for match "%s"',
    async (id) => {
      renderPage(id);
      expect(await screen.findByText(t.invalid)).toBeTruthy();
      expect(listByMatch).not.toHaveBeenCalled();
    },
  );

  it('retries after a failure', async () => {
    listByMatch.mockRejectedValueOnce(new TypeError('network'));
    listByMatch.mockResolvedValue({ match, predictions: [] });
    renderPage();
    expect((await screen.findByRole('alert')).textContent).toContain(t.error);
    fireEvent.click(
      screen.getByRole('button', { name: translations.pt.leaderboard.retry }),
    );
    expect(await screen.findByText(t.empty)).toBeTruthy();
  });
});
