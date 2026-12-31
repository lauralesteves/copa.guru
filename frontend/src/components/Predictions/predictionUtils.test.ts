import { describe, expect, it } from 'vitest';
import { translations } from '../../i18n/translations';
import type { MatchDTO, RejectionCode } from '../../types/api';
import {
  cardState,
  isChanged,
  isOpen,
  parseGoals,
  rejectionMessage,
  sectionsByDate,
  sectionsByGroup,
} from './predictionUtils';

const NOW = Date.parse('2026-06-20T12:00:00Z');

function match(overrides: Partial<MatchDTO> = {}): MatchDTO {
  return {
    id: 'm1',
    matchNumber: 1,
    team1: 'MEX',
    team2: 'RSA',
    goals1: null,
    goals2: null,
    date: '2026-06-21T12:00:00Z',
    group: 'A',
    stage: 'GROUP_STAGE',
    status: 'SCHEDULED',
    updatedAt: '2026-06-01T00:00:00Z',
    ...overrides,
  };
}

describe('isOpen', () => {
  it('accepts only scheduled matches that have not started', () => {
    expect(isOpen(match(), NOW)).toBe(true);
    expect(isOpen(match({ date: '2026-06-20T12:00:00Z' }), NOW)).toBe(false);
    expect(isOpen(match({ status: 'LIVE' }), NOW)).toBe(false);
    expect(isOpen(match({ status: 'POSTPONED' }), NOW)).toBe(false);
  });

  it('refuses a knockout match with an undecided team', () => {
    expect(isOpen(match({ team2: '' }), NOW)).toBe(false);
  });
});

describe('cardState', () => {
  const finished = match({ status: 'FINISHED', goals1: 2, goals2: 0 });

  it.each([
    ['open', match(), undefined],
    ['undecided', match({ team1: '', team2: '' }), undefined],
    ['awaiting', match({ date: '2026-06-20T11:59:00Z' }), undefined],
    ['awaiting', match({ status: 'LIVE', goals1: 1, goals2: 0 }), undefined],
    ['postponed', match({ status: 'POSTPONED' }), undefined],
    ['cancelled', match({ status: 'CANCELLED' }), undefined],
    ['missed', finished, undefined],
    ['scoring', finished, { goals1: 2, goals2: 0, points: null }],
    ['exact', finished, { goals1: 2, goals2: 0, points: 10 }],
    ['correct', finished, { goals1: 1, goals2: 0, points: 5 }],
    ['wrong', finished, { goals1: 0, goals2: 1, points: 0 }],
  ] as const)('is %s', (expected, m, saved) => {
    expect(cardState(m, saved, NOW)).toBe(expected);
  });

  it('is awaiting when the backend closed a match the local clock keeps open', () => {
    expect(cardState(match(), undefined, NOW, true)).toBe('awaiting');
  });
});

describe('parseGoals', () => {
  it('normalizes scores from 0 to 99 and refuses the rest', () => {
    expect(['', '0', '07', '99'].map(parseGoals)).toEqual(['', '0', '7', '99']);
    expect(['100', '-1', '1.5', '1e1', 'a'].map(parseGoals)).toEqual(
      Array(5).fill(null),
    );
  });
});

describe('isChanged', () => {
  const saved = { goals1: 0, goals2: 0, points: null };

  it('tells a missing score from zero', () => {
    expect(isChanged({ goals1: '0', goals2: '0' }, saved)).toBe(false);
    expect(isChanged({ goals1: '0', goals2: '0' }, undefined)).toBe(true);
    expect(isChanged({ goals1: '', goals2: '' }, undefined)).toBe(false);
    expect(isChanged(undefined, saved)).toBe(false);
  });
});

describe('sections', () => {
  it('groups by the calendar day of the time zone', () => {
    // 01:00 UTC on the 12th is still the 11th in São Paulo.
    const matches = [
      match({ matchNumber: 2, date: '2026-06-12T01:00:00Z' }),
      match({ matchNumber: 1, date: '2026-06-11T19:00:00Z' }),
    ];
    const keys = (zone: string) =>
      sectionsByDate(matches, zone).map((s) => [
        s.key,
        s.matches.map((m) => m.matchNumber),
      ]);

    expect(keys('America/Sao_Paulo')).toEqual([['2026-06-11', [1, 2]]]);
    expect(keys('UTC')).toEqual([
      ['2026-06-11', [1]],
      ['2026-06-12', [2]],
    ]);
  });

  it('orders the groups before the knockout stages', () => {
    const sections = sectionsByGroup([
      match({ matchNumber: 104, stage: 'FINAL', group: undefined }),
      match({ matchNumber: 73, stage: 'ROUND_OF_32', group: undefined }),
      match({ matchNumber: 5, group: 'B' }),
      match({ matchNumber: 1, group: 'A' }),
    ]);
    expect(sections.map((s) => s.key)).toEqual([
      'A',
      'B',
      'ROUND_OF_32',
      'FINAL',
    ]);
  });
});

describe('rejectionMessage', () => {
  it('falls back to a generic message for an unknown code', () => {
    const t = translations.pt;
    expect(rejectionMessage('PREDICTION_CLOSED', t)).toBe(
      t.myPredictions.rejections.PREDICTION_CLOSED,
    );
    expect(rejectionMessage('SOMETHING_NEW' as RejectionCode, t)).toBe(
      t.myPredictions.rejectedUnknown,
    );
  });
});
