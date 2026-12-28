import { describe, expect, it } from 'vitest';
import type { HabitTarget } from '~/api/progress/types';
import {
    browserTimezone,
    currentHabitTarget,
    daysBetween,
    dailyKcalFor,
    defaultStrengthFor,
    formatDay,
    habitSummary,
    hasErrors,
    kindForTarget,
    isValidTimezone,
    macroRangesEqual,
    macroRangesOf,
    movedGoalIds,
    PLAN_PRESETS,
    planLabel,
    phaseStats,
    phaseSpan,
    rateLabel,
    suggestTimezone,
    validateGoal,
    validateHabits,
    validateMacroRanges,
    validatePhase,
    weekRangeLabel,
    weekdayLabel,
    weeksToTarget,
} from './setup';

describe('rates', () => {
    it('offers plans whose rate fits the kind', () => {
        expect(PLAN_PRESETS.cut.every((p) => p.rate < 0)).toBe(true);
        expect(PLAN_PRESETS.gain.every((p) => p.rate > 0 && p.strength === 'progress')).toBe(true);
        expect(PLAN_PRESETS.maintain.every((p) => p.rate === 0)).toBe(true);
        for (const kind of ['cut', 'gain', 'maintain'] as const) {
            for (const p of PLAN_PRESETS[kind]) expect(hasErrors(validatePhase({ kind, rate: p.rate, targetWeight: null }))).toBe(false);
        }
    });
    it('names a phase that matches a plan', () => {
        expect(planLabel({ kind: 'cut', target_rate_lbs: -2, strength_goal: 'accept_loss' })).toBe('Aggressive cut');
        expect(planLabel({ kind: 'cut', target_rate_lbs: -1.5, strength_goal: null })).toBe('Moderate cut');
        expect(planLabel({ kind: 'maintain', target_rate_lbs: 0, strength_goal: 'progress' })).toBe('Recomp');
        expect(planLabel({ kind: 'cut', target_rate_lbs: -0.75, strength_goal: null })).toBeNull();
    });
    it('labels with a sign', () => {
        expect(rateLabel(-0.75)).toBe('−0.75 lb/wk');
        expect(rateLabel(0.25)).toBe('+0.25 lb/wk');
        expect(rateLabel(0)).toBe('0 lb/wk');
    });
});

describe('goal-first phase', () => {
    it('derives the kind from the target and the trend', () => {
        expect(kindForTarget(185, 175)).toBe('cut');
        expect(kindForTarget(175, 185)).toBe('gain');
        expect(kindForTarget(180, 181.5)).toBe('maintain');
        expect(kindForTarget(180, 178)).toBe('maintain');
        expect(kindForTarget(null, 175)).toBeNull();
        expect(kindForTarget(180, null)).toBeNull();
    });
    it('converts a rate to daily calories', () => {
        expect(dailyKcalFor(-1)).toBe(-500);
        expect(dailyKcalFor(0.25)).toBe(130);
    });
    it('counts weeks only when the rate heads to the target', () => {
        expect(weeksToTarget(185, 175, -1.5)).toBe(7);
        expect(weeksToTarget(185, 175, 0.5)).toBeNull();
        expect(weeksToTarget(null, 175, -1)).toBeNull();
    });
    it('previews the phase', () => {
        const cut = phaseStats({ kind: 'cut', rate: -1, strength: 'hold', trend: 185, target: 175, today: '2026-12-13' });
        expect(cut.map((x) => [x.id, x.icon, x.value, x.unit ?? null, x.label])).toEqual([
            ['kcal', 'down', '500', 'kcal/day', 'below maintenance · 1 lb a week'],
            ['weight', 'target', '185 → 175', 'lb', '10 lb to lose · around Feb 21'],
            ['strength', 'strength', 'Hold', null, 'if lifts hold, the loss is mostly fat'],
        ]);
        const gain = phaseStats({ kind: 'gain', rate: 0.25, strength: 'progress', trend: null, target: null, today: '2026-12-13' });
        expect(gain[0]).toMatchObject({ icon: 'up', value: '130', label: 'above maintenance · 0.25 lb a week' });
        expect(gain[1]).toMatchObject({ value: 'No target', label: 'open-ended' });
        const maintain = phaseStats({ kind: 'maintain', rate: 0, strength: 'hold', trend: 180, target: null, today: '2026-12-13' });
        expect(maintain.map((x) => x.value)).toEqual(['Maintenance', '180', 'Hold']);
        expect(phaseStats({ kind: 'cut', rate: null, strength: 'hold', trend: 185, target: 175, today: '2026-12-13' }).map((x) => x.id)).toEqual(['weight', 'strength']);
    });
    it('prefers the engine finish estimate for a running phase', () => {
        const [, weight] = phaseStats({ kind: 'cut', rate: -1, strength: 'hold', trend: 180, target: 175, today: '2026-12-13', finishOn: '2027-01-10' });
        expect(weight!.label).toBe('5 lb to lose · around Jan 10');
    });
    it('defaults the strength goal by kind', () => {
        expect(defaultStrengthFor('cut')).toBe('hold');
        expect(defaultStrengthFor('gain')).toBe('progress');
        expect(defaultStrengthFor('maintain')).toBe('progress');
    });
});

describe('validatePhase', () => {
    it('accepts the defaults', () => {
        for (const [kind, rate] of [['cut', -1], ['gain', 0.25], ['maintain', 0]] as const) {
            expect(hasErrors(validatePhase({ kind, rate, targetWeight: null }))).toBe(false);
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

describe('movedGoalIds', () => {
    const goals = [{ ID: 1 }, { ID: 2 }, { ID: 3 }];
    it('moves one goal and shifts the rest', () => {
        expect(movedGoalIds(goals, 0, 2)).toEqual([2, 3, 1]);
        expect(movedGoalIds(goals, 2, 0)).toEqual([3, 1, 2]);
        expect(movedGoalIds(goals, 1, 0)).toEqual([2, 1, 3]);
    });
    it('returns null when nothing moves', () => {
        expect(movedGoalIds(goals, 1, 1)).toBeNull();
        expect(movedGoalIds(goals, 0, -1)).toBeNull();
        expect(movedGoalIds(goals, 2, 3)).toBeNull();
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

describe('macro ranges', () => {
    const none = macroRangesOf(undefined);
    it('are optional, and a minimum above its maximum is an error', () => {
        expect(validateMacroRanges(none)).toEqual({});
        expect(validateMacroRanges({ ...none, protein_min_g: 140, fat_min_g: 60, fat_max_g: 60 })).toEqual({});
        expect(validateMacroRanges({ ...none, fat_min_g: 80, fat_max_g: 50 })).toEqual({ fat: expect.any(String) });
    });
    it('compare bound by bound', () => {
        expect(macroRangesEqual(none, { ...none })).toBe(true);
        expect(macroRangesEqual(none, { ...none, fat_min_g: 0 })).toBe(false);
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
});
