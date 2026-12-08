import { describe, expect, it } from 'vitest';
import type { DietSummary, LiftSummary, WeightSummary } from '~/api/progress/types';
import {
    addDays,
    bestText,
    canRate,
    dietText,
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
    percent_of_goal: 97.2, achieved: false, achieved_on: null, stalled: false, trained_this_week: false, series: [],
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
        expect(statusLabel('closing')).toBe('Closing tonight · edits still count');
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
        expect(weighInsText(w({ weigh_ins: 2, low_confidence: true }))).toContain('low confidence');
        expect(weighInsText(w({ weigh_ins: 1 }))).toBe('1 weigh-in this week');
        expect(finishText(w({}))).toBe('Estimated finish Jan 19, 2027');
        expect(finishText(w({ finish_estimate: null }))).toBeNull();
    });
});

describe('lifts', () => {
    it('texts', () => {
        expect(bestText(lift())).toBe('best 200×5 (e1RM 233)');
        expect(goalText(lift())).toBe('goal 225×2 (e1RM 240)');
        expect(bestText(lift({ best: null }))).toContain('no sets');
    });
    it('markers', () => {
        expect(liftMarkers(lift({ stalled: true })).map((m) => m.label)).toEqual(['Stalled', 'Not trained this week']);
        expect(liftMarkers(lift({ achieved: true, achieved_on: '2026-12-01', trained_this_week: true })).map((m) => m.label)).toEqual(['Achieved Dec 1, 2026', 'Trained this week']);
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
        expect(dietText(diet({}))).toEqual(['logged 4/4 days', '2,348 / 2,500 kcal avg', '152 / 180 g protein avg']);
        expect(dietText(diet({ enough: false, complete_days: 1 }))).toEqual(['logged 1/4 days', 'Not enough data yet']);
    });
});
