import { describe, expect, it } from 'vitest';
import type { HabitTarget } from '~/api/progress/types';
import {
    browserTimezone,
    currentHabitTarget,
    daysBetween,
    defaultRateFor,
    formatDay,
    habitSummary,
    hasErrors,
    isValidTimezone,
    moveGoalWrites,
    phaseSpan,
    rateLabel,
    suggestTimezone,
    todayIn,
    validateGoal,
    validateHabits,
    validatePhase,
    weekRangeLabel,
    weekdayLabel,
} from './setup';

describe('rates', () => {
    it('defaults per kind', () => {
        expect(defaultRateFor('cut')).toBe(-0.75);
        expect(defaultRateFor('gain')).toBe(0.25);
        expect(defaultRateFor('maintain')).toBe(0);
    });
    it('labels with a sign', () => {
        expect(rateLabel(-0.75)).toBe('−0.75 lb/wk');
        expect(rateLabel(0.25)).toBe('+0.25 lb/wk');
        expect(rateLabel(0)).toBe('0 lb/wk');
    });
});

describe('validatePhase', () => {
    it('accepts the defaults', () => {
        for (const kind of ['cut', 'gain', 'maintain'] as const) {
            expect(hasErrors(validatePhase({ kind, rate: defaultRateFor(kind), targetWeight: null }))).toBe(false);
        }
    });
    it('rejects a rate whose sign does not match the kind', () => {
        expect(validatePhase({ kind: 'cut', rate: 0.5, targetWeight: null }).rate).toMatch(/negative/);
        expect(validatePhase({ kind: 'gain', rate: -0.5, targetWeight: null }).rate).toMatch(/positive/);
        expect(validatePhase({ kind: 'maintain', rate: 0.1, targetWeight: null }).rate).toMatch(/0/);
    });
    it('rejects a missing, huge rate or bad target weight', () => {
        expect(validatePhase({ kind: 'cut', rate: null, targetWeight: null }).rate).toBeDefined();
        expect(validatePhase({ kind: 'cut', rate: -4, targetWeight: null }).rate).toMatch(/3 lb/);
        expect(validatePhase({ kind: 'cut', rate: -1, targetWeight: -5 }).targetWeight).toBeDefined();
    });
});

describe('week settings', () => {
    it('names the week', () => {
        expect(weekRangeLabel(5)).toBe('Fri–Thu');
        expect(weekRangeLabel(1)).toBe('Mon–Sun');
        expect(weekRangeLabel(0)).toBe('Sun–Sat');
        expect(weekdayLabel(6)).toBe('Saturday');
    });
    it('checks timezones', () => {
        expect(isValidTimezone('America/Toronto')).toBe(true);
        expect(isValidTimezone('Nowhere/Land')).toBe(false);
        expect(isValidTimezone('')).toBe(false);
        expect(isValidTimezone('Local')).toBe(false);
    });
    it('suggests the browser zone only over the UTC default', () => {
        expect(suggestTimezone('UTC', false, 'America/Toronto')).toEqual({ timezone: 'America/Toronto', fromBrowser: true });
        expect(suggestTimezone('Europe/Paris', true, 'America/Toronto')).toEqual({ timezone: 'Europe/Paris', fromBrowser: false });
        expect(suggestTimezone('UTC', true, 'America/Toronto')).toEqual({ timezone: 'UTC', fromBrowser: false });
        expect(suggestTimezone('UTC', false, null)).toEqual({ timezone: 'UTC', fromBrowser: false });
        expect(suggestTimezone('UTC', false, 'Bogus/Zone')).toEqual({ timezone: 'UTC', fromBrowser: false });
    });
    it('reads a browser timezone', () => {
        expect(typeof browserTimezone()).toBe('string');
    });
});

describe('validateGoal', () => {
    it('requires an exercise only when adding', () => {
        const d = { exerciseId: null, weight: 225, reps: 5 };
        expect(validateGoal(d, { needsExercise: true }).exercise).toBeDefined();
        expect(hasErrors(validateGoal(d, { needsExercise: false }))).toBe(false);
    });
    it('bounds weight and reps', () => {
        const e = validateGoal({ exerciseId: 1, weight: 0, reps: 13 }, { needsExercise: true });
        expect(e.weight).toBeDefined();
        expect(e.reps).toBeDefined();
        expect(validateGoal({ exerciseId: 1, weight: 100, reps: 2.5 }, { needsExercise: true }).reps).toBeDefined();
    });
});

describe('moveGoalWrites', () => {
    const goals = [
        { ID: 1, position: 0 },
        { ID: 2, position: 1 },
        { ID: 3, position: 4 },
    ];
    it('swaps neighbours and closes gaps', () => {
        expect(moveGoalWrites(goals, 1, -1)).toEqual([
            { id: 2, position: 0 },
            { id: 1, position: 1 },
            { id: 3, position: 2 },
        ]);
    });
    it('does nothing at the ends', () => {
        expect(moveGoalWrites(goals, 0, -1)).toEqual([]);
        expect(moveGoalWrites(goals, 2, 1)).toEqual([]);
    });
});

describe('habits', () => {
    it('needs one target and sane values', () => {
        expect(validateHabits({ steps: null, cardio: null, sessions: null }).any).toBeDefined();
        expect(validateHabits({ steps: 8000, cardio: null, sessions: null })).toEqual({});
        expect(validateHabits({ steps: -1, cardio: 1.5, sessions: 20 })).toMatchObject({
            steps: expect.any(String),
            cardio: expect.any(String),
            sessions: expect.any(String),
        });
    });
    const t = (effective_from: string, steps: number | null): HabitTarget => ({
        ID: 1,
        effective_from,
        steps_per_day: steps,
        cardio_minutes_per_week: null,
        sessions_per_week: 4,
        reason: '',
    });
    it('picks the version in force', () => {
        const list = [t('2026-12-20', 12000), t('2026-11-01', 9000)];
        expect(currentHabitTarget(list, '2026-12-07')?.steps_per_day).toBe(9000);
        expect(currentHabitTarget(list, '2026-12-20')?.steps_per_day).toBe(12000);
        expect(currentHabitTarget(list, '2026-01-01')).toBeNull();
    });
    it('summarises, skipping unset targets', () => {
        expect(habitSummary(t('2026-11-01', 9000))).toBe('9,000 steps/day · 4 sessions/wk');
    });
});

describe('dates', () => {
    it('formats without timezone shifts', () => {
        expect(formatDay('2026-12-07')).toBe('Dec 7, 2026');
        expect(phaseSpan({ started_on: '2026-10-01', ended_on: null })).toBe('since Oct 1, 2026');
        expect(phaseSpan({ started_on: '2026-10-01', ended_on: '2026-11-30' })).toBe('Oct 1, 2026 – Nov 30, 2026');
    });
    it('counts days', () => {
        expect(daysBetween('2026-12-01', '2026-12-08')).toBe(7);
    });
    it('finds today in a zone', () => {
        const now = new Date('2026-12-07T03:00:00Z');
        expect(todayIn('UTC', now)).toBe('2026-12-07');
        expect(todayIn('America/Toronto', now)).toBe('2026-12-06');
    });
});
