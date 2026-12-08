import type { Day, HabitTarget, Phase, PhaseKind } from '~/api/progress/types';

export const PHASE_KINDS: { value: PhaseKind; label: string }[] = [
    { value: 'cut', label: 'Cut' },
    { value: 'gain', label: 'Gain' },
    { value: 'maintain', label: 'Maintain' },
];

export const DEFAULT_RATES: Record<PhaseKind, number> = { cut: -0.75, gain: 0.25, maintain: 0 };

export const MAX_RATE = 3;

export function kindLabel(kind: PhaseKind): string {
    return PHASE_KINDS.find((k) => k.value === kind)?.label ?? kind;
}

export function defaultRateFor(kind: PhaseKind): number {
    return DEFAULT_RATES[kind];
}

/** "−0.75 lb/wk", "+0.25 lb/wk", "0 lb/wk". */
export function rateLabel(rate: number): string {
    const n = Math.round(Math.abs(rate) * 100) / 100;
    if (n === 0) return '0 lb/wk';
    return `${rate < 0 ? '−' : '+'}${n} lb/wk`;
}

/** What the rate means, in plain words: the sign must match the kind. */
export function rateRuleHint(kind: PhaseKind): string {
    if (kind === 'cut') return 'Negative: pounds lost per week.';
    if (kind === 'gain') return 'Positive: pounds gained per week.';
    return 'Zero: hold your weight.';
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

/** The server answers `UTC` until settings are saved, and a saved UTC looks the same. Offer the browser's zone then. */
export function suggestTimezone(saved: string, browser: string | null): { timezone: string; fromBrowser: boolean } {
    if (saved === 'UTC' && browser && browser !== 'UTC' && isValidTimezone(browser)) {
        return { timezone: browser, fromBrowser: true };
    }
    return { timezone: saved, fromBrowser: false };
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

/** Writes that move goal `index` one step up or down: the list is renumbered 0..n-1, only changed rows returned. */
export function moveGoalWrites(
    goals: { ID: number; position: number }[],
    index: number,
    dir: -1 | 1,
): { id: number; position: number }[] {
    const other = index + dir;
    if (index < 0 || other < 0 || index >= goals.length || other >= goals.length) return [];
    const order = [...goals];
    [order[index], order[other]] = [order[other]!, order[index]!];
    return order.flatMap((g, position) => (g.position === position ? [] : [{ id: g.ID, position }]));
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

/** Today's date in `timezone` as YYYY-MM-DD. */
export function todayIn(timezone: string, now: Date = new Date()): Day {
    try {
        return new Intl.DateTimeFormat('en-CA', {
            timeZone: timezone,
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
        }).format(now);
    } catch {
        return now.toISOString().slice(0, 10);
    }
}
