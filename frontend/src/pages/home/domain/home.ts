import type {
    Day,
    DietSummary,
    LiftSummary,
    PhaseInfo,
    ProgressWeek,
    WeekStatus,
    WeekSummary,
    WeightSummary,
} from '~/api/progress/types';
import { formatDay, kindLabel, rateLabel } from '~/pages/progress/setup/domain/setup';

export const E1RM_EXPLAINER =
    'e1RM is an estimated one-rep max (Epley: weight × (1 + reps / 30)). It is taken from sets of 12 reps or fewer, using the best set of the last 4 weeks, so lifts at different rep counts can be compared.';

// ---- week navigation

export function addDays(day: Day, n: number): Day {
    const d = new Date(`${day}T00:00:00Z`);
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

export type DayTile = { key: Day; isSelected: boolean; isToday: boolean; weekday: string; date: number };

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

/** Seven day tiles from a week start; dates only, no fetching. */
export function weekTiles(start: Day, today: Day | null): DayTile[] {
    return Array.from({ length: 7 }, (_, i) => {
        const key = addDays(start, i);
        const d = new Date(`${key}T00:00:00Z`);
        return { key, isSelected: false, isToday: key === today, weekday: WEEKDAYS[d.getUTCDay()]!, date: d.getUTCDate() };
    });
}

/** "Dec 4 – Dec 10". */
export function weekRange(start: Day, end: Day): string {
    const short = (d: Day) => formatDay(d).replace(/, \d{4}$/, '');
    return `${short(start)} – ${short(end)}`;
}

/** The week to ask for after stepping `dir` weeks from `from`; null when that is the current week. */
export function stepWeek(from: Day, dir: 1 | -1, currentStart: Day): Day | null {
    const next = addDays(from, dir * 7);
    return next >= currentStart ? null : next;
}

// ---- header

export function statusLabel(status: WeekStatus): string {
    if (status === 'closing') return 'Closing tonight · edits still count';
    if (status === 'closed') return 'Closed';
    return 'Live';
}

export function statusTone(status: WeekStatus): 'success' | 'warn' | 'neutral' {
    return status === 'live' ? 'success' : status === 'closing' ? 'warn' : 'neutral';
}

export function phaseHeadline(p: PhaseInfo | null): string {
    return p ? `${kindLabel(p.kind)} · week ${p.week_number}` : 'No phase';
}

export function phaseSubline(p: PhaseInfo | null): string {
    if (!p) return '';
    const target = p.target_weight_lbs != null ? ` · target ${p.target_weight_lbs} lb` : '';
    return `${rateLabel(p.target_rate_lbs)}${target}`;
}

// ---- body weight

const lb = (n: number) => `${Math.round(n * 10) / 10}`;

export function trendText(w: WeightSummary): string {
    return w.trend_lbs == null ? '–' : lb(w.trend_lbs);
}

export function weightRateText(w: WeightSummary): string {
    return w.rate_lbs_per_week == null ? 'No rate yet' : rateLabel(w.rate_lbs_per_week);
}

export function paceText(w: WeightSummary): { text: string; tone: 'success' | 'warn' | 'neutral' } {
    if (w.on_pace == null) return { text: 'Pace unknown', tone: 'neutral' };
    return w.on_pace ? { text: 'On pace', tone: 'success' } : { text: 'Off pace', tone: 'warn' };
}

export function weighInsText(w: WeightSummary): string {
    const n = w.weigh_ins;
    const base = `${n} ${n === 1 ? 'weigh-in' : 'weigh-ins'} this week`;
    return w.low_confidence ? `${base} · low confidence, weigh in more for a firmer trend` : base;
}

export function finishText(w: WeightSummary): string | null {
    return w.finish_estimate ? `Estimated finish ${formatDay(w.finish_estimate)}` : null;
}

// ---- lifts

export function setText(weight: number, reps: number): string {
    return `${Math.round(weight * 10) / 10}×${reps}`;
}

export function bestText(l: LiftSummary): string {
    return l.best ? `best ${setText(l.best.weight, l.best.reps)} (e1RM ${Math.round(l.best.e1rm)})` : 'no sets in the last 4 weeks';
}

export function goalText(l: LiftSummary): string {
    return `goal ${setText(l.goal_weight, l.goal_reps)} (e1RM ${Math.round(l.goal_e1rm)})`;
}

export function percentText(l: LiftSummary): string {
    return l.percent_of_goal == null ? '–' : `${Math.round(l.percent_of_goal)}%`;
}

export type Marker = { label: string; tone: 'success' | 'warn' | 'neutral' };

export function liftMarkers(l: LiftSummary): Marker[] {
    const out: Marker[] = [];
    if (l.achieved) out.push({ label: l.achieved_on ? `Achieved ${formatDay(l.achieved_on)}` : 'Achieved', tone: 'success' });
    if (l.stalled) out.push({ label: 'Stalled', tone: 'warn' });
    out.push(l.trained_this_week ? { label: 'Trained this week', tone: 'neutral' } : { label: 'Not trained this week', tone: 'neutral' });
    return out;
}

/** One series per lift on shared, sorted date labels. */
export function liftChartData(lifts: LiftSummary[]): { labels: Day[]; series: { name: string; values: (number | null)[] }[] } {
    const dates = new Set<Day>();
    for (const l of lifts) for (const p of l.series ?? []) dates.add(p.date);
    const labels = [...dates].sort();
    return {
        labels,
        series: lifts.map((l) => {
            const by = new Map((l.series ?? []).map((p) => [p.date, p.percent]));
            return { name: l.exercise_name, values: labels.map((d) => by.get(d) ?? null) };
        }),
    };
}

// ---- this week

export function ratioText(value: number, target: number | null, unit = ''): string {
    const u = unit ? ` ${unit}` : '';
    return target == null ? `${Math.round(value).toLocaleString()}${u}` : `${Math.round(value).toLocaleString()} / ${Math.round(target).toLocaleString()}${u}`;
}

/** 0–100 for a progress bar; 0 without a target. */
export function percentOf(value: number, target: number | null): number {
    if (target == null || target <= 0) return 0;
    return Math.max(0, Math.min(100, (value / target) * 100));
}

export function stepsText(w: WeekSummary): string {
    if (w.steps_avg == null) return 'No steps logged';
    return `${ratioText(w.steps_avg, w.steps_target)} avg · ${w.steps_days_logged} ${w.steps_days_logged === 1 ? 'day' : 'days'} logged`;
}

export function dietCoverage(d: DietSummary): string {
    return `logged ${d.complete_days}/${d.days_elapsed} days`;
}

export function dietText(d: DietSummary): string[] {
    if (!d.enough) return [`${dietCoverage(d)}`, 'Not enough data yet'];
    const lines = [dietCoverage(d)];
    if (d.kcal_avg != null) lines.push(`${ratioText(d.kcal_avg, d.kcal_target)} kcal avg`);
    if (d.protein_avg != null) lines.push(`${ratioText(d.protein_avg, d.protein_target)} g protein avg`);
    return lines;
}

export function canRate(week: Pick<ProgressWeek, 'status'>): boolean {
    return week.status !== 'closed';
}
