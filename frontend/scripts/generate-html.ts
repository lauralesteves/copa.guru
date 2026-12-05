import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { translations } from '../src/i18n/translations';
import type { Locale } from '../src/i18n/translations';

const DIST = join(import.meta.dirname, '..', 'dist');
const BASE_URL = 'https://copa.guru';

const template = readFileSync(join(DIST, 'index.html'), 'utf-8');

interface Route {
  path: string;
  locale: Locale;
  /** Page title; defaults to the site title of the locale. */
  title?: (t: (typeof translations)[Locale]) => string;
}

const leaderboardTitle: Route['title'] = (t) => t.leaderboard.pageTitle;

const routes: Route[] = [
  { path: 'index.html', locale: 'pt' },
  { path: 'privacidade/index.html', locale: 'pt' },
  { path: 'termos/index.html', locale: 'pt' },
  { path: 'palpites/index.html', locale: 'pt' },
  { path: 'palpites/callback/index.html', locale: 'pt' },
  {
    path: 'palpites/leaderboard/index.html',
    locale: 'pt',
    title: leaderboardTitle,
  },
  { path: 'en/index.html', locale: 'en' },
  {
    path: 'en/palpites/leaderboard/index.html',
    locale: 'en',
    title: leaderboardTitle,
  },
  { path: 'es/index.html', locale: 'es' },
  {
    path: 'es/palpites/leaderboard/index.html',
    locale: 'es',
    title: leaderboardTitle,
  },
];

for (const route of routes) {
  const t = translations[route.locale];
  const slug = route.path.replace(/\/?index\.html$/, '');
  const url = slug ? `${BASE_URL}/${slug}` : BASE_URL;

  const html = template
    .replace(/%LANG%/g, t.lang)
    .replace(/%TITLE%/g, route.title ? route.title(t) : t.siteTitle)
    .replace(/%DESCRIPTION%/g, t.metaDescription)
    .replace(/%URL%/g, url);

  const filePath = join(DIST, route.path);
  mkdirSync(dirname(filePath), { recursive: true });
  writeFileSync(filePath, html);
  console.log(`✓ ${route.path} (${route.locale})`);
}
