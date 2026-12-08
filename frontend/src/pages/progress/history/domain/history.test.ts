import { describe, expect, it } from 'vitest';
import type { ProgressChange, ProgressWeek } from '~/api/progress/types';
import {
    groupChangesByMonth,
    historyStart,
    monthLabel,
    pastWeekStarts,
    shortDay,
    sourceLabel,
    weekLink,
    weekRowDiet,
    weekRowPhase,
    weekRowSessions,
    weekRowSignals,
    weekRowBadges,
    weekRowStatus,
    weekRowWeight,
} from './history';

const change = (date: string, text = 't'): ProgressChange => ({ date, kind: 'k', text, reason: '', source: 'action' });

const week = (over: { phase?: boolean; trend?: number | null; rate?: number | null; target?: number | null; rating?: number | null; signals?: number; status?: ProgressWeek['status'] } = {}): ProgressWeek =>
    ({
        start: '2026-11-27',
        end: '2026-12-03',
        status: over.status ?? 'closed',
        summary: {
            phase: over.phase === false ? null : { kind: 'cut', started_on: '2026-10-01', week_number: 9, target_rate_lbs: -1, target_weight_lbs: null },
            weight: { trend_lbs: over.trend === undefined ? 182.44 : over.trend, rate_lbs_per_week: over.rate === undefined ? -0.8 : over.rate },
            week: { sessions: 3, sessions_target: over.target === undefined ? 4 : over.target, diet: { rating: over.rating === undefined ? 4 : over.rating } },
            signals: Array.from({ length: over.signals ?? 0 }, () => ({})),
        },
    }) as unknown as ProgressWeek;

describe('week list', () => {
    it('falls back to 12 weeks without phases', () => expect(historyStart([], '2026-12-04')).toBe('2026-09-11'));
    it('starts at the earliest phase', () =>
        expect(historyStart([{ started_on: '2026-11-01' }, { started_on: '2026-10-01' }], '2026-12-04')).toBe('2026-10-01'));
    it('lists past weeks newest first, excluding the current one', () => {
        expect(pastWeekStarts('2026-12-04', '2026-11-10')).toEqual(['2026-11-27', '2026-11-20', '2026-11-13', '2026-11-06']);
    });
    it('includes the week that contains the start day', () => {
        expect(pastWeekStarts('2026-12-04', '2026-11-12')).toContain('2026-11-06');
        expect(pastWeekStarts('2026-12-04', '2026-11-13')).not.toContain('2026-11-06');
    });
    it('is empty when history starts this week', () => expect(pastWeekStarts('2026-12-04', '2026-12-05')).toEqual([]));
    it('gives 12 weeks for the fallback', () => expect(pastWeekStarts('2026-12-04', historyStart([], '2026-12-04'))).toHaveLength(12));
});

describe('change log', () => {
    it('groups by month, newest first', () => {
        const g = groupChangesByMonth([change('2026-11-30'), change('2026-12-02', 'b'), change('2026-12-05', 'a'), change('2026-10-01')]);
        expect(g.map((x) => x.label)).toEqual(['December 2026', 'November 2026', 'October 2026']);
        expect(g[0]!.items.map((c) => c.text)).toEqual(['a', 'b']);
    });
    it('is empty for no changes', () => expect(groupChangesByMonth([])).toEqual([]));
    it('formats months, days and sources', () => {
        expect(monthLabel('2026-01-09')).toBe('January 2026');
        expect(shortDay('2026-12-04')).toBe('Dec 4');
        expect(sourceLabel('habits')).toBe('Habits');
    });
});

describe('week rows', () => {
    it('describes the phase', () => {
        expect(weekRowPhase(week())).toBe('Cut · week 9');
        expect(weekRowPhase(week({ phase: false }))).toBe('No phase');
    });
    it('describes weight', () => {
        expect(weekRowWeight(week())).toBe('182.4 lb · −0.8 lb/wk');
        expect(weekRowWeight(week({ rate: null }))).toBe('182.4 lb');
        expect(weekRowWeight(week({ trend: null }))).toBe('No weight trend');
    });
    it('describes sessions, diet, signals and status', () => {
        expect(weekRowSessions(week())).toBe('3 / 4 sessions');
        expect(weekRowSessions(week({ target: null }))).toBe('3 sessions');
        expect(weekRowDiet(week())).toBe('Diet 4/5');
        expect(weekRowDiet(week({ rating: null }))).toBe('Diet not rated');
        expect(weekRowSignals(week())).toBe('No signals');
        expect(weekRowSignals(week({ signals: 1 }))).toBe('1 signal');
        expect(weekRowSignals(week({ signals: 3 }))).toBe('3 signals');
        expect(weekRowStatus(week({ status: 'closing' }))).toBe('Closing');
        expect(weekRowStatus(week())).toBe('Closed');
        expect(weekRowBadges(week({ status: 'closing' })).map((b) => b.label)).toContain('Closing');
        expect(weekRowBadges(week()).map((b) => b.label)).not.toContain('Closed');
    });
    it('links to the week on home', () => expect(weekLink('2026-11-27')).toBe('/home?week=2026-11-27'));
});
