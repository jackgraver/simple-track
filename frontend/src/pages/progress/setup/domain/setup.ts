import type { Day, HabitTarget, MacroRanges, Phase, PhaseKind, StrengthGoal } from '~/api/progress/types';

export const PHASE_KINDS: { value: PhaseKind; label: string }[] = [
    { value: 'cut', label: 'Cut' },
    { value: 'gain', label: 'Gain' },
    { value: 'maintain', label: 'Maintain' },
];

export const MAX_RATE = 3;

export function kindLabel(kind: PhaseKind): string {
    return PHASE_KINDS.find((k) => k.value === kind)?.label ?? kind;
}

/** "−0.75 lb/wk", "+0.25 lb/wk", "0 lb/wk". */
export function rateLabel(rate: number): string {
    const n = Math.round(Math.abs(rate) * 100) / 100;
    if (n === 0) return '0 lb/wk';
    return `${rate < 0 ? '−' : '+'}${n} lb/wk`;
}

/** A target this close to the trend weight is a maintain. */
export const MAINTAIN_WITHIN_LBS = 2;

const KCAL_PER_LB = 3500;

/** The phase a target weight implies from the current trend, or null when either is unknown. */
export function kindForTarget(trend: number | null, target: number | null): PhaseKind | null {
    if (trend == null || target == null) return null;
    const gap = target - trend;
    if (Math.abs(gap) <= MAINTAIN_WITHIN_LBS) return 'maintain';
    return gap < 0 ? 'cut' : 'gain';
}

/** Rough daily calorie change from maintenance for a weekly rate, to the nearest 10. */
export function dailyKcalFor(rate: number): number {
    return Math.round((rate * KCAL_PER_LB) / 7 / 10) * 10;
}

/** Whole weeks to reach the target at the rate, or null when the rate doesn't head there. */
export function weeksToTarget(trend: number | null, target: number | null, rate: number | null): number | null {
    if (trend == null || target == null || rate == null || rate === 0) return null;
    const weeks = (target - trend) / rate;
    return weeks > 0 ? Math.ceil(weeks) : null;
}

export type StatTone = 'accent' | 'success' | 'info' | 'warn' | 'neutral';

/** One tile of a phase's outlook: an icon, a big value and a line under it. */
export type PhaseStat = {
    id: 'kcal' | 'weight' | 'strength';
    icon: 'down' | 'up' | 'flat' | 'target' | 'strength';
    tone: StatTone;
    value: string;
    unit?: string;
    label: string;
};

function addDays(day: Day, n: number): Day {
    return new Date(Date.parse(`${day}T00:00:00Z`) + n * 86_400_000).toISOString().slice(0, 10);
}

const lb = (n: number) => `${Math.round(n * 10) / 10}`;

export type StatsInput = {
    kind: PhaseKind;
    rate: number | null;
    strength: StrengthGoal;
    trend: number | null;
    target: number | null;
    today: Day;
    /** The engine's estimate from the actual trend; preferred over the plan's pace when given. */
    finishOn?: Day | null;
};

/** The calorie, weight and strength tiles for a phase, planned or running. */
export function phaseStats(i: StatsInput): PhaseStat[] {
    const stats: PhaseStat[] = [];
    if (i.kind === 'maintain') {
        stats.push({ id: 'kcal', icon: 'flat', tone: 'accent', value: 'Maintenance', label: 'calories stay level' });
    } else if (i.rate != null && i.rate !== 0) {
        const kcal = Math.abs(dailyKcalFor(i.rate)).toLocaleString('en-US');
        const pace = `${Math.round(Math.abs(i.rate) * 100) / 100} lb a week`;
        stats.push({ id: 'kcal', icon: i.rate < 0 ? 'down' : 'up', tone: 'accent', value: kcal, unit: 'kcal/day', label: `${i.rate < 0 ? 'below' : 'above'} maintenance · ${pace}` });
    }
    stats.push(weightStat(i));
    const g = STRENGTH_GOALS.find((x) => x.value === i.strength);
    stats.push({ id: 'strength', icon: 'strength', tone: STRENGTH_TONE[i.strength], value: g?.label ?? i.strength, label: strengthNote(i.kind, i.strength) });
    return stats;
}

function weightStat(i: StatsInput): PhaseStat {
    const base = { id: 'weight', icon: 'target', tone: 'neutral', unit: 'lb' } as const;
    if (i.target == null) {
        return i.trend != null
            ? { ...base, value: lb(i.trend), label: i.kind === 'maintain' ? 'hold around here' : 'no target weight' }
            : { ...base, value: 'No target', unit: undefined, label: 'open-ended' };
    }
    if (i.trend == null) return { ...base, value: lb(i.target), label: 'target' };
    const gap = Math.abs(i.target - i.trend);
    if (gap < 0.1) return { ...base, value: lb(i.target), label: 'hold around here' };
    const value = `${lb(i.trend)} → ${lb(i.target)}`;
    if (i.kind === 'maintain') return { ...base, value, label: 'hold around the target' };
    const weeks = weeksToTarget(i.trend, i.target, i.rate);
    const finish = i.finishOn ?? (weeks != null ? addDays(i.today, weeks * 7) : null);
    const when = finish ? ` · around ${formatDay(finish).replace(/, \d{4}$/, '')}` : '';
    return { ...base, value, label: `${lb(gap)} lb to ${i.target < i.trend ? 'lose' : 'gain'}${when}` };
}

const STRENGTH_TONE: Record<StrengthGoal, StatTone> = { progress: 'success', hold: 'info', accept_loss: 'warn' };

function strengthNote(kind: PhaseKind, goal: StrengthGoal): string {
    if (goal === 'progress') return kind === 'cut' ? 'lifts climb slowly at best' : 'goal lifts keep climbing';
    if (goal === 'hold') return kind === 'cut' ? 'if lifts hold, the loss is mostly fat' : 'stalls are fine, drops get flagged';
    return 'lifts can slip about 10%';
}

export const STRENGTH_GOALS: { value: StrengthGoal; label: string; short: string; hint: string }[] = [
    { value: 'accept_loss', label: 'Some loss is OK', short: 'Some loss', hint: 'Lifts can slip up to about 10% before it gets flagged.' },
    { value: 'hold', label: 'Hold', short: 'Hold', hint: 'Stalls are fine; a drop of more than 5% gets flagged.' },
    { value: 'progress', label: 'Keep progressing', short: 'Progress', hint: 'Stalls get flagged, and each goal lift gets a projected date.' },
];

export type PlanPreset = { id: string; label: string; short: string; rate: number; strength: StrengthGoal; hint: string };

/** Named pace + strength combinations per kind, in the order offered. The middle one is the default. */
export const PLAN_PRESETS: Record<PhaseKind, PlanPreset[]> = {
    cut: [
        { id: 'aggressive', label: 'Aggressive cut', short: 'Aggressive', rate: -2, strength: 'accept_loss', hint: '2 lb a week. Some strength loss is OK.' },
        { id: 'moderate', label: 'Moderate cut', short: 'Moderate', rate: -1.5, strength: 'hold', hint: '1.5 lb a week while holding strength.' },
        { id: 'minimal', label: 'Minimal cut', short: 'Minimal', rate: -1, strength: 'progress', hint: '1 lb a week while lifts keep climbing.' },
    ],
    gain: [
        { id: 'lean', label: 'Lean gain', short: 'Lean', rate: 0.1, strength: 'progress', hint: '0.1 lb a week: barely above maintenance, lifts climbing.' },
        { id: 'moderate', label: 'Moderate gain', short: 'Moderate', rate: 0.25, strength: 'progress', hint: '0.25 lb a week, lifts climbing.' },
        { id: 'fast', label: 'Fast gain', short: 'Fast', rate: 0.5, strength: 'progress', hint: '0.5 lb a week for faster strength, with more fat.' },
    ],
    maintain: [
        { id: 'recomp', label: 'Recomp', short: 'Recomp', rate: 0, strength: 'progress', hint: 'Hold weight while lifts keep climbing.' },
        { id: 'maintain', label: 'Maintain', short: 'Maintain', rate: 0, strength: 'hold', hint: 'Hold weight and strength.' },
        { id: 'break', label: 'Break', short: 'Break', rate: 0, strength: 'accept_loss', hint: 'Time off or a deload: some strength loss is OK.' },
    ],
};

export function defaultPlan(kind: PhaseKind): PlanPreset {
    return PLAN_PRESETS[kind][1]!;
}

/** The named plan a phase matches, e.g. "Aggressive cut", or null for a custom one. */
export function planLabel(p: Pick<Phase, 'kind' | 'target_rate_lbs' | 'strength_goal'>): string | null {
    const strength = p.strength_goal ?? defaultStrengthFor(p.kind);
    return PLAN_PRESETS[p.kind].find((x) => x.rate === p.target_rate_lbs && x.strength === strength)?.label ?? null;
}

export const STRENGTH_OPTIONS = STRENGTH_GOALS.map((g) => ({ value: g.value, label: g.short }));

export function defaultStrengthFor(kind: PhaseKind): StrengthGoal {
    return kind === 'cut' ? 'hold' : 'progress';
}

export function strengthLabel(goal: StrengthGoal): string {
    return STRENGTH_GOALS.find((g) => g.value === goal)?.label ?? goal;
}

export type PhaseDraft = { kind: PhaseKind; rate: number | null; targetWeight: number | null };

export type PhaseErrors = { rate?: string; targetWeight?: string };

export function validatePhase(d: PhaseDraft): PhaseErrors {
    const errors: PhaseErrors = {};
    if (d.rate == null || !Number.isFinite(d.rate)) errors.rate = 'Enter a weekly rate.';
    else if (Math.abs(d.rate) > MAX_RATE) errors.rate = `Keep it within ${MAX_RATE} lb a week.`;
    else if (d.kind === 'cut' && d.rate >= 0) errors.rate = 'A cut loses weight: use a negative rate.';
    else if (d.kind === 'gain' && d.rate <= 0) errors.rate = 'A gain adds weight: use a positive rate.';
    else if (d.kind === 'maintain' && d.rate !== 0) errors.rate = 'Maintain holds weight: use 0.';
    if (d.targetWeight != null && (!Number.isFinite(d.targetWeight) || d.targetWeight <= 0 || d.targetWeight > 1500)) {
        errors.targetWeight = 'Enter a weight between 1 and 1500 lb.';
    }
    return errors;
}

export const hasErrors = (e: object) => Object.keys(e).length > 0;

// ---- week settings

export const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'] as const;
const WEEKDAYS_SHORT = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'] as const;

export const WEEKDAY_OPTIONS = WEEKDAYS.map((label, value) => ({ label, value }));

export function weekdayLabel(day: number): string {
    return WEEKDAYS[((day % 7) + 7) % 7] ?? '';
}

/** The week that starts on `startsOn`, e.g. 5 -> "Fri–Thu". */
export function weekRangeLabel(startsOn: number): string {
    const start = ((startsOn % 7) + 7) % 7;
    return `${WEEKDAYS_SHORT[start]}–${WEEKDAYS_SHORT[(start + 6) % 7]}`;
}

export function browserTimezone(): string | null {
    try {
        return Intl.DateTimeFormat().resolvedOptions().timeZone || null;
    } catch {
        return null;
    }
}

export function isValidTimezone(tz: string): boolean {
    if (!tz || tz === 'Local') return false;
    try {
        new Intl.DateTimeFormat('en-US', { timeZone: tz });
        return true;
    } catch {
        return false;
    }
}

/** Until settings are saved, offer the browser's zone instead of the default. */
export function suggestTimezone(current: string, saved: boolean, browser: string | null): { timezone: string; fromBrowser: boolean } {
    if (!saved && browser && browser !== 'UTC' && isValidTimezone(browser)) {
        return { timezone: browser, fromBrowser: true };
    }
    return { timezone: current, fromBrowser: false };
}

export function timezoneOptions(current: string): { label: string; value: string }[] {
    let zones: string[] = [];
    try {
        zones = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.('timeZone') ?? [];
    } catch {
        zones = [];
    }
    const set = new Set(zones);
    set.add('UTC');
    if (current) set.add(current);
    return [...set].sort().map((z) => ({ label: z.replace(/_/g, ' '), value: z }));
}

export function validateTimezone(tz: string): string | undefined {
    return isValidTimezone(tz) ? undefined : 'Pick an IANA timezone like America/Toronto.';
}

// ---- goals

export type GoalDraft = { exerciseId: number | null; weight: number | null; reps: number | null };
export type GoalErrors = { exercise?: string; weight?: string; reps?: string };

export function validateGoal(d: GoalDraft, opts: { needsExercise: boolean }): GoalErrors {
    const errors: GoalErrors = {};
    if (opts.needsExercise && d.exerciseId == null) errors.exercise = 'Pick an exercise.';
    if (d.weight == null || !Number.isFinite(d.weight) || d.weight <= 0 || d.weight > 2000) {
        errors.weight = 'Enter a weight between 1 and 2000 lb.';
    }
    if (d.reps == null || !Number.isInteger(d.reps) || d.reps < 1 || d.reps > 12) {
        errors.reps = 'Reps must be 1 to 12.';
    }
    return errors;
}

export function goalLabel(weight: number, reps: number): string {
    return `${Math.round(weight * 100) / 100} lb × ${reps}`;
}

/** Goal ids in their new order after moving `from` to `to`; null when nothing moves. */
export function movedGoalIds(goals: { ID: number }[], from: number, to: number): number[] | null {
    if (from === to || from < 0 || to < 0 || from >= goals.length || to >= goals.length) return null;
    const ids = goals.map((g) => g.ID);
    const [moved] = ids.splice(from, 1);
    ids.splice(to, 0, moved!);
    return ids;
}

// ---- habit targets

export type HabitDraft = { steps: number | null; cardio: number | null; sessions: number | null };
export type HabitErrors = { steps?: string; cardio?: string; sessions?: string; any?: string };

export function validateHabits(d: HabitDraft): HabitErrors {
    const errors: HabitErrors = {};
    if (d.steps != null && (!Number.isInteger(d.steps) || d.steps < 0 || d.steps > 100000)) {
        errors.steps = 'Steps must be 0 to 100,000.';
    }
    if (d.cardio != null && (!Number.isInteger(d.cardio) || d.cardio < 0 || d.cardio > 100000)) {
        errors.cardio = 'Minutes must be a whole number of 0 or more.';
    }
    if (d.sessions != null && (!Number.isInteger(d.sessions) || d.sessions < 0 || d.sessions > 14)) {
        errors.sessions = 'Sessions must be 0 to 14.';
    }
    if (!hasErrors(errors) && d.steps == null && d.cardio == null && d.sessions == null) {
        errors.any = 'Set at least one target.';
    }
    return errors;
}

export function habitDraftEqual(a: HabitDraft, b: HabitDraft): boolean {
    return a.steps === b.steps && a.cardio === b.cardio && a.sessions === b.sessions;
}

export function habitDraftOf(t: HabitTarget | null | undefined): HabitDraft {
    return {
        steps: t?.steps_per_day ?? null,
        cardio: t?.cardio_minutes_per_week ?? null,
        sessions: t?.sessions_per_week ?? null,
    };
}

/** The version in force on `today`: the newest one that has started. The list is newest first. */
export function currentHabitTarget(targets: HabitTarget[], today: Day): HabitTarget | null {
    return targets.find((t) => t.effective_from <= today) ?? null;
}

export function habitSummary(t: HabitTarget): string {
    const parts: string[] = [];
    if (t.steps_per_day != null) parts.push(`${t.steps_per_day.toLocaleString('en-US')} steps/day`);
    if (t.cardio_minutes_per_week != null) parts.push(`${t.cardio_minutes_per_week} min cardio/wk`);
    if (t.sessions_per_week != null) parts.push(`${t.sessions_per_week} sessions/wk`);
    return parts.join(' · ') || 'No targets';
}

// ---- macro ranges

export const MAX_RANGE_GRAMS = 1000;

export type MacroRangeErrors = { protein?: string; fat?: string };

export function validateMacroRanges(r: MacroRanges): MacroRangeErrors {
    const errors: MacroRangeErrors = {};
    const above = (min: number | null, max: number | null) => min != null && max != null && min > max;
    if (above(r.protein_min_g, r.protein_max_g)) errors.protein = "The minimum can't be above the maximum.";
    if (above(r.fat_min_g, r.fat_max_g)) errors.fat = "The minimum can't be above the maximum.";
    return errors;
}

export function macroRangesOf(s: MacroRanges | undefined): MacroRanges {
    return {
        protein_min_g: s?.protein_min_g ?? null,
        protein_max_g: s?.protein_max_g ?? null,
        fat_min_g: s?.fat_min_g ?? null,
        fat_max_g: s?.fat_max_g ?? null,
    };
}

export function macroRangesEqual(a: MacroRanges, b: MacroRanges): boolean {
    return (
        a.protein_min_g === b.protein_min_g &&
        a.protein_max_g === b.protein_max_g &&
        a.fat_min_g === b.fat_min_g &&
        a.fat_max_g === b.fat_max_g
    );
}

// ---- dates

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** "2026-12-07" -> "Dec 7, 2026", without going through a Date (no timezone shifts). */
export function formatDay(day: Day): string {
    const [y, m, d] = day.split('-').map(Number);
    if (!y || !m || !d) return day;
    return `${MONTHS[m - 1]} ${d}, ${y}`;
}

export function phaseSpan(p: Pick<Phase, 'started_on' | 'ended_on'>): string {
    return p.ended_on ? `${formatDay(p.started_on)} – ${formatDay(p.ended_on)}` : `since ${formatDay(p.started_on)}`;
}

/** Whole days from `from` to `to` (both YYYY-MM-DD), by UTC arithmetic. */
export function daysBetween(from: Day, to: Day): number {
    return Math.round((Date.parse(`${to}T00:00:00Z`) - Date.parse(`${from}T00:00:00Z`)) / 86_400_000);
}
