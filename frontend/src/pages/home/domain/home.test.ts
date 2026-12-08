import { describe, expect, it } from 'vitest';
import type { DietSummary, LiftSummary, WeightSummary } from '~/api/progress/types';
import {
    actionPreview,
    addDays,
    changeMarkers,
    closingText,
    dateSpan,
    parseWeekParam,
    canAct,
    bestText,
    canRate,
    dietRows,
    dietShortfallText,
    habitRows,
    splitEvidence,
    toGoText,
    finishText,
    goalText,
    liftChartData,
    liftMarkers,
    paceText,
    percentOf,
    phaseHeadline,
    ratioText,
    statusLabel,
    stepWeek,
    weekRange,
    weekTiles,
    weighInsText,
} from './home';

const lift = (over: Partial<LiftSummary> = {}): LiftSummary => ({
    goal_id: 1, exercise_id: 1, exercise_name: 'Bench', goal_weight: 225, goal_reps: 2, goal_e1rm: 240,
    best: { weight: 200, reps: 5, e1rm: 233.3, date: '2026-11-30' },
    percent_of_goal: 97.2, achieved: false, achieved_on: null, stalled: false, holding: false, trained_this_week: false, series: [],
    ...over,
});

describe('week navigation', () => {
    it('adds days across months', () => expect(addDays('2026-12-28', 7)).toBe('2027-01-04'));
    it('builds seven tiles and marks today', () => {
        const t = weekTiles('2026-12-04', '2026-12-06');
        expect(t.map((d) => d.date)).toEqual([4, 5, 6, 7, 8, 9, 10]);
        expect(t[0]!.weekday).toBe('Fri');
        expect(t.filter((d) => d.isToday).map((d) => d.key)).toEqual(['2026-12-06']);
    });
    it('formats the range without years', () => expect(weekRange('2026-12-04', '2026-12-10')).toBe('Dec 4 – Dec 10'));
    it('steps back to a start and forward to current as null', () => {
        expect(stepWeek('2026-12-04', -1, '2026-12-04')).toBe('2026-11-27');
        expect(stepWeek('2026-11-27', 1, '2026-12-04')).toBeNull();
    });
});

describe('status and headers', () => {
    it('labels every status', () => {
        expect(statusLabel('live')).toBe('Live');
        expect(statusLabel('closing')).toBe('Closing tonight');
        expect(statusLabel('closed')).toBe('Closed');
    });
    it('only closed weeks lock the rating', () => {
        expect(canRate({ status: 'closing' })).toBe(true);
        expect(canRate({ status: 'closed' })).toBe(false);
    });
    it('headline', () => {
        expect(phaseHeadline({ kind: 'cut', started_on: '2026-10-26', week_number: 7, target_rate_lbs: -0.75, target_weight_lbs: null })).toBe('Cut · week 7');
        expect(phaseHeadline(null)).toBe('No phase');
    });
});

describe('weight', () => {
    const w = (o: Partial<WeightSummary>): WeightSummary => ({
        trend_lbs: 179.74, rate_lbs_per_week: -0.78, weigh_ins: 4, low_confidence: false, on_pace: true,
        band: null, finish_estimate: '2027-01-19', series: [], ...o,
    });
    it('pace', () => {
        expect(paceText(w({})).text).toBe('On pace');
        expect(paceText(w({ on_pace: false })).tone).toBe('warn');
        expect(paceText(w({ on_pace: null })).text).toBe('Pace unknown');
    });
    it('low confidence and finish', () => {
        expect(weighInsText(w({ weigh_ins: 1 }))).toBe('1 this week');
        expect(finishText(w({}))).toBe('Jan 19, 2027');
        expect(finishText(w({ finish_estimate: null }))).toBeNull();
    });
    it('distance to the target weight', () => {
        const cut = { kind: 'cut', started_on: '2026-10-26', week_number: 7, target_rate_lbs: -0.75, target_weight_lbs: 175 } as const;
        expect(toGoText(w({ trend_lbs: 179.74 }), cut)).toBe('4.7 lb to 175 lb');
        expect(toGoText(w({ trend_lbs: 174.9 }), cut)).toBe('Target 175 lb reached');
        expect(toGoText(w({ trend_lbs: 174.9 }), { ...cut, kind: 'gain', target_rate_lbs: 0.25 })).toBe('0.1 lb to 175 lb');
        expect(toGoText(w({}), { ...cut, target_weight_lbs: null })).toBeNull();
        expect(toGoText(w({}), null)).toBeNull();
    });
});

describe('lifts', () => {
    it('texts', () => {
        expect(bestText(lift())).toBe('Best 200×5 · e1RM 233');
        expect(goalText(lift())).toBe('Goal 225×2 · e1RM 240');
        expect(bestText(lift({ best: null }))).toBe('No sets in the last 4 weeks');
    });
    it('markers', () => {
        expect(liftMarkers(lift({ stalled: true })).map((m) => m.label)).toEqual(['Stalled', 'Not trained this week']);
        expect(liftMarkers(lift({ achieved: true, achieved_on: '2026-12-01' })).map((m) => m.label)).toEqual(['Achieved Dec 1, 2026']);
        expect(liftMarkers(lift({ holding: true, trained_this_week: true })).map((m) => m.label)).toEqual(['Holding on the cut']);
    });
    it('chart data aligns series on shared dates', () => {
        const a = lift({ exercise_name: 'A', series: [{ date: '2026-11-01', e1rm: 1, percent: 50 }, { date: '2026-11-08', e1rm: 1, percent: 60 }] });
        const b = lift({ exercise_name: 'B', series: [{ date: '2026-11-08', e1rm: 1, percent: 70 }] });
        const d = liftChartData([a, b]);
        expect(d.labels).toEqual(['2026-11-01', '2026-11-08']);
        expect(d.series[1]!.values).toEqual([null, 70]);
    });
});

describe('this week', () => {
    const diet = (o: Partial<DietSummary>): DietSummary => ({
        complete_days: 4, days_elapsed: 4, kcal_avg: 2348, protein_avg: 152, kcal_target: 2500, protein_target: 180, enough: true, rating: null, ...o,
    });
    it('ratio and percent', () => {
        expect(ratioText(7406, 8000)).toBe('7,406 / 8,000');
        expect(ratioText(30, null, 'min')).toBe('30 min');
        expect(percentOf(150, 100)).toBe(100);
        expect(percentOf(5, null)).toBe(0);
    });
    it('diet', () => {
        expect(dietRows(diet({})).map((r) => [r.label, r.text, r.met])).toEqual([
            ['Calories', '2,348 / 2,500 kcal', false],
            ['Protein', '152 / 180 g', false],
        ]);
        expect(dietRows(diet({ protein_avg: 185 }))[1]!.met).toBe(true);
        expect(dietRows(diet({ enough: false, complete_days: 1 }))).toEqual([]);
        expect(dietShortfallText(diet({ enough: false }))).toContain('4 are needed');
        expect(dietShortfallText(diet({}))).toBeNull();
    });
    it('habit rows mark a met target', () => {
        const rows = habitRows({
            sessions: 4, sessions_target: 4, steps_avg: 7406, steps_target: 8000, steps_days_logged: 4, cardio_minutes: 0, cardio_target: null, diet: diet({}),
        });
        expect(rows.map((r) => [r.label, r.text, r.met])).toEqual([
            ['Sessions', '4 / 4', true],
            ['Steps', '7,406 / 8,000 avg', false],
            ['Cardio', '0 min', false],
        ]);
    });
    it('splits the done lines out of a signal', () => {
        expect(splitEvidence(['Averaged 5,000', 'Done: Steps target 10,000 → 6,000/day'])).toEqual({ evidence: ['Averaged 5,000'], done: ['Steps target 10,000 → 6,000/day'] });
        expect(splitEvidence(null)).toEqual({ evidence: [], done: [] });
    });
});

describe('closing text', () => {
    it('shows the local closing time for a closing week', () => {
        const at = new Date(2026, 11, 7, 21, 5).toISOString();
        expect(closingText({ status: 'closing', closes_at: at })).toBe('Closes tonight at 21:05 · edits still count');
    });
    it('says Closed for a closed week and nothing for a live one', () => {
        expect(closingText({ status: 'closed' })).toBe('Closed');
        expect(closingText({ status: 'live' })).toBeNull();
    });
    it('falls back without a time', () => {
        expect(closingText({ status: 'closing' })).toBe('Closes tonight · edits still count');
    });
});

describe('week param', () => {
    it('accepts a past week start', () => expect(parseWeekParam('2026-11-23', '2026-11-30')).toBe('2026-11-23'));
    it('maps the current or a future week, and junk, to null', () => {
        expect(parseWeekParam('2026-11-30', '2026-11-30')).toBeNull();
        expect(parseWeekParam('2026-12-07', '2026-11-30')).toBeNull();
        expect(parseWeekParam('nope', '2026-11-30')).toBeNull();
        expect(parseWeekParam(undefined, '2026-11-30')).toBeNull();
        expect(parseWeekParam('2026-13-45', null)).toBeNull();
    });
    it('keeps a past week until the current week is known', () => expect(parseWeekParam('2026-11-23', null)).toBe('2026-11-23'));
});

describe('actions', () => {
    const s = { steps_target: 8000, cardio_target: null, diet: { kcal_target: 2500 } as DietSummary };
    const act = (kind: any, params: Record<string, unknown>) => ({ kind, label: 'x', params, reason: '' });
    it('previews before and after', () => {
        expect(actionPreview(act('calories', { delta_kcal: -150 }), s)).toEqual(['Calories 2,500 → 2,350 kcal']);
        expect(actionPreview(act('steps_target', { steps_per_day: 9000 }), s)).toEqual(['Steps target 8,000 → 9,000 per day']);
        expect(actionPreview(act('cardio_target', { minutes_per_week: 90 }), s)).toEqual(['Cardio target 90 min per week']);
        expect(actionPreview(act('end_phase', {}), s)).toEqual(['End the current phase']);
    });
    it('only a week that is not closed can act', () => {
        expect(canAct({ status: 'live' })).toBe(true);
        expect(canAct({ status: 'closing' })).toBe(true);
        expect(canAct({ status: 'closed' })).toBe(false);
    });
});

describe('chart markers', () => {
    const ch = (date: string, text: string) => ({ date, kind: 'k', text, reason: 'r', source: 'action' as const });
    const dates = ['2026-12-01', '2026-12-02', '2026-12-04'];
    it('pins to the last date on or before, groups same point, drops out of range', () => {
        const m = changeMarkers([ch('2026-12-03', 'b'), ch('2026-12-02', 'a'), ch('2026-11-20', 'old'), ch('2026-12-09', 'future')], dates);
        expect(m).toHaveLength(1);
        expect(m[0]!.index).toBe(1);
        expect(m[0]!.items.map((i) => i.text)).toEqual(['a', 'b']);
    });
    it('is empty without dates', () => expect(changeMarkers([ch('2026-12-02', 'a')], [])).toEqual([]));
    it('spans the dates of several lists', () => {
        expect(dateSpan(['2026-12-03'], ['2026-12-01', '2026-12-05'])).toEqual({ from: '2026-12-01', to: '2026-12-05' });
        expect(dateSpan([], [])).toBeNull();
    });
});
