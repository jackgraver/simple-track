import { describe, expect, it } from 'vitest';
import type { DietSummary, LiftSummary, Summary, WeekSummary, WeightSummary } from '~/api/progress/types';
import {
    actionPreview,
    calorieDelta,
    calorieLines,
    addDays,
    changeMarkers,
    closingText,
    dateSpan,
    parseWeekParam,
    canAct,
    bestText,
    canRate,
    changeText,
    liftChartData,
    scorecard,
    weekChange,
    type ScoreRow,
    dietRows,
    dietShortfallText,
    splitEvidence,
    toGoText,
    finishText,
    goalText,
    liftMarkers,
    paceText,
    phaseHeadline,
    ratioText,
    statusLabel,
    stepWeek,
    weekRange,
    weighInsText,
    compositionText,
    trajectoryText,
} from './home';

const lift = (over: Partial<LiftSummary> = {}): LiftSummary => ({
    goal_id: 1, exercise_id: 1, exercise_name: 'Bench', goal_weight: 225, goal_reps: 2, goal_e1rm: 240,
    best: { weight: 200, reps: 5, e1rm: 233.3, date: '2026-11-30' },
    percent_of_goal: 97.2, achieved: false, achieved_on: null, stalled: false, holding: false, trained_this_week: false, series: [],
    ...over,
});

describe('week navigation', () => {
    it('adds days across months', () => expect(addDays('2026-12-28', 7)).toBe('2027-01-04'));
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
        expect(liftMarkers(lift({ holding: true, trained_this_week: true })).map((m) => m.label)).toEqual(['Holding']);
    });
    it('chart data aligns series on shared dates', () => {
        const a = lift({ goal_id: 1, series: [{ date: '2026-11-01', e1rm: 1, percent: 50 }, { date: '2026-11-08', e1rm: 1, percent: 60 }] });
        const b = lift({ goal_id: 2, series: [{ date: '2026-11-08', e1rm: 1, percent: 70 }] });
        const d = liftChartData([a, b]);
        expect(d.labels).toEqual(['2026-11-01', '2026-11-08']);
        expect(d.series[1]).toMatchObject({ id: 2, values: [null, 70] });
    });
    it('change since last week compares the best e1RM of each week', () => {
        const pt = (date: string, e1rm: number) => ({ date, e1rm, percent: 0 });
        const l = { series: [pt('2026-11-20', 300), pt('2026-11-28', 190), pt('2026-12-01', 191.2), pt('2026-12-05', 198.4)] };
        expect(weekChange(l, '2026-12-04')).toBe(7);
        expect(weekChange({ series: [pt('2026-12-05', 1)] }, '2026-12-04')).toBeNull();
        expect(weekChange({ series: [pt('2026-12-01', 1)] }, '2026-12-04')).toBeNull();
        expect([changeText(7), changeText(-3), changeText(0), changeText(null)]).toEqual(['+7', '−3', '±0', '–']);
    });
});

describe('this week', () => {
    const diet = (o: Partial<DietSummary>): DietSummary => ({
        complete_days: 4, days_elapsed: 4, kcal_avg: 2348, protein_avg: 152, kcal_target: 2500, protein_target: 180, enough: true, rating: null, ...o,
    });
    it('ratio and percent', () => {
        expect(ratioText(7406, 8000)).toBe('7,406 / 8,000');
        expect(ratioText(30, null, 'min')).toBe('30 min');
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
    describe('scorecard', () => {
        const week = (o: Partial<WeekSummary> = {}): WeekSummary => ({
            sessions: 4, sessions_target: 3, steps_avg: null, steps_days_logged: 0, steps_target: 9000, cardio_minutes: 5, cardio_target: null,
            diet: diet({ enough: false, complete_days: 0, days_elapsed: 5 }), ...o,
        });
        const weight = (o: Partial<WeightSummary> = {}): WeightSummary => ({
            trend_lbs: 166, rate_lbs_per_week: 0.63, weigh_ins: 1, low_confidence: true, on_pace: null, band: null, finish_estimate: null, series: [], ...o,
        });
        const phase = { kind: 'gain' as const, started_on: '2026-11-13', week_number: 4, target_rate_lbs: 0.5, target_weight_lbs: null };
        const pt = (date: string, e1rm: number) => ({ date, e1rm, percent: 0 });
        const up = lift({ trained_this_week: true, series: [pt('2026-12-01', 100), pt('2026-12-05', 104)] });
        const sum = (o: Partial<Summary> = {}) => ({ week_start: '2026-12-04', phase, weight: weight(), lifts: [up, lift({ stalled: true, trained_this_week: true })], week: week(), ...o });
        const view = (rows: ScoreRow[]) => rows.map((r) => [r.label, r.value, r.status, r.tone]);

        it('has the same rows every week, cardio only with a target', () => {
            expect(view(scorecard(sum(), 'live'))).toEqual([
                ['Lifts', '1 of 2 up', '1 stalled', 'watch'],
                ['Body weight', '+0.63 lb/wk', 'Too few weigh-ins', 'none'],
                ['Sessions', '4 / 3', 'Met', 'good'],
                ['Steps', '–', 'Not logged', 'none'],
                ['Diet', '0/5 days logged', 'Too few days', 'none'],
            ]);
            expect(scorecard(sum({ week: week({ cardio_target: 60 }) }), 'live').map((r) => r.label)).toContain('Cardio');
        });
        it('a shortfall is only missed once the week is closed', () => {
            const w = week({ sessions: 2, steps_avg: 7000, steps_days_logged: 5 });
            const live = scorecard(sum({ week: w }), 'live');
            const closed = scorecard(sum({ week: w }), 'closed');
            expect([live[2]!.status, live[3]!.status]).toEqual(['In progress', 'Below so far']);
            expect([closed[2]!.status, closed[3]!.status, closed[3]!.tone]).toEqual(['Missed', 'Below target', 'watch']);
        });
        it('lifts and weight states', () => {
            expect(scorecard(sum({ lifts: [up] }), 'live')[0]!.status).toBe('Progressing');
            expect(scorecard(sum({ lifts: [] }), 'live')[0]!.status).toBe('No goal lifts');
            expect(scorecard(sum({ weight: weight({ on_pace: false, low_confidence: false }) }), 'live')[1]!.status).toBe('Off pace');
            expect(scorecard(sum({ phase: null }), 'live')[1]!.status).toBe('No phase');
        });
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
    const s = { steps_target: 8000, cardio_target: null };
    const act = (kind: any, params: Record<string, unknown>) => ({ kind, label: 'x', params, reason: '' });
    it('previews before and after', () => {
        expect(actionPreview(act('steps_target', { steps_per_day: 9000 }), s)).toEqual(['Steps target 8,000 → 9,000 per day']);
        expect(actionPreview(act('cardio_target', { minutes_per_week: 90 }), s)).toEqual(['Cardio target 90 min per week']);
        expect(actionPreview(act('end_phase', {}), s)).toEqual(['End the current phase']);
    });
    it('lists the calorie and macro targets of a calorie preview', () => {
        const before = { calories: 2500, protein: 180, fiber: 30, carbs: 250, fat: 70 };
        const after = { ...before, calories: 2350, carbs: 227, fat: 64 };
        expect(calorieLines({ before, after })).toEqual([
            'Calories 2,500 → 2,350 kcal',
            'Protein stays at 180 g',
            'Carbs 250 → 227 g',
            'Fat 70 → 64 g',
        ]);
    });
    it('only a calorie action has a calorie change', () => {
        expect(calorieDelta(act('calories', { delta_kcal: -150 }))).toBe(-150);
        expect(calorieDelta(act('steps_target', { steps_per_day: 9000 }))).toBeNull();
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

describe('trajectoryText', () => {
    it('shows the bodyweight ratio and the projected goal date', () => {
        expect(trajectoryText(lift({ bodyweight_ratio: 1.386, projected_on: '2027-01-10' }), 'progress')).toBe('1.39× BW · goal around Jan 10 at this rate');
    });
    it('follows the strength goal when there is no projection', () => {
        expect(trajectoryText(lift({ bodyweight_ratio: 1.2 }), 'hold')).toBe('1.20× BW · aiming to hold');
        expect(trajectoryText(lift({ bodyweight_ratio: 1.2 }), 'accept_loss')).toBe('1.20× BW · some loss is OK this phase');
    });
    it('says when there is no upward trend', () => {
        expect(trajectoryText(lift({ e1rm_per_week: -1 }), 'progress')).toBe('no upward trend yet');
    });
    it('stays quiet for an achieved goal or a snapshot without the fields', () => {
        expect(trajectoryText(lift({ achieved: true, projected_on: '2027-01-10' }), null)).toBeNull();
        expect(trajectoryText(lift(), null)).toBeNull();
    });
});

describe('compositionText', () => {
    it('picks the composition highlight', () => {
        expect(compositionText({ highlights: [{ kind: 'weight', text: 'x' }, { kind: 'composition', text: 'Down 2 lb' }] })).toBe('Down 2 lb');
        expect(compositionText({ highlights: null })).toBeNull();
    });
});
