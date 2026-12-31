// @vitest-environment happy-dom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import App from './App';
import { AuthContext, type AuthContextValue } from './hooks/useAuth';
import { translations } from './i18n/translations';
import { ApiError, leaderboardApi, predictionsApi } from './lib/api';

vi.mock('./lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./lib/api')>()),
  leaderboardApi: { list: vi.fn(), getUser: vi.fn() },
  predictionsApi: { listByMatch: vi.fn() },
}));
vi.mock('./data/fetchData', () => ({
  fetchWorldCupData: vi
    .fn()
    .mockResolvedValue({ teams: [], groups: [], matches: [] }),
}));
// WebGL and D3 sections of the home page.
vi.mock('./components/Hero/Hero', () => ({ Hero: () => <p>home hero</p> }));
vi.mock('./components/Groups/GroupStage', () => ({
  GroupStage: () => <section id="grupos" />,
}));
vi.mock('./components/Knockout/KnockoutStage', () => ({
  KnockoutStage: () => null,
}));
vi.mock('./components/Globe/WorldGlobe', () => ({ WorldGlobe: () => null }));
vi.mock('./components/Teams/TeamGrid', () => ({ TeamGrid: () => null }));
vi.mock('./components/Stats/StatsSection', () => ({
  StatsSection: () => null,
}));

let url = '';
function LocationSpy() {
  const { pathname, hash } = useLocation();
  url = pathname + hash;
  return null;
}

const anonymous: AuthContextValue = {
  status: 'anonymous',
  user: null,
  accessToken: null,
  isAuthenticated: false,
  login: vi.fn(),
  logout: vi.fn(),
  refresh: vi.fn(),
};

function renderApp(path: string) {
  return render(
    <AuthContext.Provider value={anonymous}>
      <MemoryRouter initialEntries={[path]}>
        <App />
        <LocationSpy />
      </MemoryRouter>
    </AuthContext.Provider>,
  );
}

const nav = () => within(screen.getByRole('navigation'));

beforeEach(() => {
  vi.mocked(leaderboardApi.list).mockResolvedValue({ entries: [], total: 0 });
  vi.mocked(predictionsApi.listByMatch).mockRejectedValue(
    new ApiError(403, 'forbidden', null),
  );
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe.each([
  ['', translations.pt],
  ['/en', translations.en],
  ['/es', translations.es],
])('routes under "%s"', (prefix, t) => {
  it('opens the predictions page', async () => {
    renderApp(`${prefix}/palpites`);
    expect(
      await screen.findByRole('heading', { name: t.auth.loginTitle }),
    ).toBeTruthy();
    expect(document.title).toBe(t.myPredictions.pageTitle);
  });

  it('opens the leaderboard', async () => {
    renderApp(`${prefix}/palpites/leaderboard`);
    expect(await screen.findByText(t.leaderboard.empty)).toBeTruthy();
  });

  it('opens the predictions of a match', async () => {
    renderApp(`${prefix}/palpites/jogo/5`);
    expect(
      await screen.findByText(t.matchPredictions.notFinished),
    ).toBeTruthy();
  });

  it('links the home page to the predictions area', async () => {
    renderApp(prefix || '/');
    const cta = await screen.findByRole('link', {
      name: t.predictions.ctaButton,
    });
    expect(cta.getAttribute('href')).toBe(`${prefix}/palpites`);
    expect(
      screen
        .getByRole('link', { name: t.footer.leaderboard })
        .getAttribute('href'),
    ).toBe(`${prefix}/palpites/leaderboard`);
    for (const link of nav().getAllByRole('link', {
      name: t.nav.predictions,
    })) {
      expect(link.getAttribute('href')).toBe(`${prefix}/palpites`);
    }
  });

  it('leads the section links back home', async () => {
    renderApp(`${prefix}/palpites`);
    const [link] = nav().getAllByRole('link', { name: t.nav.groups });
    fireEvent.click(link);
    expect(await screen.findByText('home hero')).toBeTruthy();
    expect(url).toBe(`${prefix || '/'}#grupos`);
  });
});

describe('navigation', () => {
  it('stays on the page, with its title, when the language changes', async () => {
    renderApp('/palpites');
    await screen.findByRole('heading', {
      name: translations.pt.auth.loginTitle,
    });
    fireEvent.click(nav().getAllByRole('link', { name: 'English' })[0]);

    expect(
      await screen.findByRole('heading', {
        name: translations.en.auth.loginTitle,
      }),
    ).toBeTruthy();
    expect(url).toBe('/en/palpites');
    expect(document.title).toBe(translations.en.myPredictions.pageTitle);
  });

  it('opens a new page at the top, but not a new language', async () => {
    const scrollTo = vi.spyOn(window, 'scrollTo').mockImplementation(() => {});
    renderApp('/palpites');
    fireEvent.click(nav().getAllByRole('link', { name: 'Español' })[0]);
    expect(scrollTo).not.toHaveBeenCalled();

    fireEvent.click(
      screen.getByRole('link', { name: translations.es.footer.leaderboard }),
    );
    await waitFor(() => expect(scrollTo).toHaveBeenCalledOnce());
    scrollTo.mockRestore();
  });
});
