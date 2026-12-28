import type {
    CaloriePreview,
    Day,
    DietSummary,
    LiftSummary,
    PhaseInfo,
    PhaseKind,
    StrengthGoal,
    ProgressChange,
    ProgressWeek,
    SignalAction,
    Summary,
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

/** "Dec 4": a day without its year. */
export function shortDay(d: Day): string {
    return formatDay(d).replace(/, \d{4}$/, '');
}

/** "Dec 4 – Dec 10". */
export function weekRange(start: Day, end: Day): string {
    return `${shortDay(start)} – ${shortDay(end)}`;
}

/** The week to ask for after stepping `dir` weeks from `from`; null when that is the current week. */
export function stepWeek(from: Day, dir: 1 | -1, currentStart: Day): Day | null {
    const next = addDays(from, dir * 7);
    return next >= currentStart ? null : next;
}

// ---- header

export function statusLabel(status: WeekStatus): string {
    if (status === 'closing') return 'Closing tonight';
    if (status === 'closed') return 'Closed';
    return 'Live';
}

/** "Closes tonight at 21:30 · edits still count" for a closing week, "Closed" for a closed one, else null. */
export function closingText(week: Pick<ProgressWeek, 'status' | 'closes_at'>): string | null {
    if (week.status === 'closed') return 'Closed';
    if (week.status !== 'closing') return null;
    const at = week.closes_at ? new Date(week.closes_at) : null;
    if (!at || Number.isNaN(at.getTime())) return 'Closes tonight · edits still count';
    const hh = String(at.getHours()).padStart(2, '0');
    const mm = String(at.getMinutes()).padStart(2, '0');
    return `Closes tonight at ${hh}:${mm} · edits still count`;
}

// ---- week in the URL

const DAY_RE = /^\d{4}-\d{2}-\d{2}$/;

/** The `?week=` value as a week start, or null (the current week) when absent, malformed or not before the current week. */
export function parseWeekParam(raw: unknown, currentStart: Day | null): Day | null {
    const v = Array.isArray(raw) ? raw[0] : raw;
    if (typeof v !== 'string' || !DAY_RE.test(v) || Number.isNaN(new Date(`${v}T00:00:00Z`).getTime())) return null;
    if (currentStart && v >= currentStart) return null;
    return v;
}

// ---- quick actions

/** Actions apply to what is true now, so only a week that is not closed offers them. */
export function canAct(week: Pick<ProgressWeek, 'status'>): boolean {
    return week.status !== 'closed';
}

const n0 = (n: number) => Math.round(n).toLocaleString('en-US');

function change(label: string, before: number | null | undefined, after: number, unit = ''): string {
    const u = unit ? ` ${unit}` : '';
    return before == null ? `${label} ${n0(after)}${u}` : `${label} ${n0(before)} → ${n0(after)}${u}`;
}

/** The server's preview of a calorie action, as lines like "Carbs 250 → 227 g". */
export function calorieLines({ before, after }: CaloriePreview): string[] {
    const macro = (label: string, from: number, to: number) =>
        n0(from) === n0(to) ? `${label} stays at ${n0(to)} g` : change(label, from, to, 'g');
    return [
        change('Calories', before.calories, after.calories, 'kcal'),
        macro('Protein', before.protein, after.protein),
        macro('Carbs', before.carbs, after.carbs),
        macro('Fat', before.fat, after.fat),
    ];
}

/** The change a calorie action asks for, or null for any other action. */
export function calorieDelta(action: SignalAction): number | null {
    const delta = action.params.delta_kcal;
    return action.kind === 'calories' && typeof delta === 'number' ? delta : null;
}

/** What confirming the action changes, as lines like "Steps target 8,000 → 9,000 per day". */
export function actionPreview(action: SignalAction, s: Pick<WeekSummary, 'steps_target' | 'cardio_target'>): string[] {
    const p = action.params;
    const num = (k: string) => (typeof p[k] === 'number' ? (p[k] as number) : null);
    switch (action.kind) {
        case 'calories':
            return [action.label];
        case 'steps_target': {
            const to = num('steps_per_day');
            return [to == null ? action.label : change('Steps target', s.steps_target, to, 'per day')];
        }
        case 'cardio_target': {
            const to = num('minutes_per_week');
            return [to == null ? action.label : change('Cardio target', s.cardio_target, to, 'min per week')];
        }
        case 'end_phase':
            return ['End the current phase'];
        case 'start_phase': {
            const kind = typeof p.kind === 'string' ? kindLabel(p.kind as PhaseKind) : 'a new';
            const rate = num('target_rate_lbs');
            return [`Start ${kind} phase${rate != null ? ` at ${rateLabel(rate)}` : ''}`];
        }
    }
}

// ---- chart markers

export type ChangeMarker = { index: number; date: Day; items: { text: string; reason: string }[] };

/** The inclusive date span a chart covers, or null when it has no dates. */
export function dateSpan(...dateLists: Day[][]): { from: Day; to: Day } | null {
    const all = dateLists.flat().sort();
    return all.length ? { from: all[0]!, to: all[all.length - 1]! } : null;
}

/**
 * Pins each change to the last chart date on or before it, so a change on a day with no point
 * still shows. Changes outside the span are dropped; same-day (and same-point) changes group, oldest first.
 */
export function changeMarkers(changes: ProgressChange[], dates: Day[]): ChangeMarker[] {
    if (!dates.length) return [];
    const byIndex = new Map<number, ChangeMarker>();
    for (const c of [...changes].sort((a, b) => a.date.localeCompare(b.date))) {
        let idx = -1;
        for (let i = 0; i < dates.length; i++) if (dates[i]! <= c.date) idx = i;
        if (idx < 0 || c.date > dates[dates.length - 1]!) continue;
        const m = byIndex.get(idx) ?? { index: idx, date: c.date, items: [] };
        m.items.push({ text: c.text, reason: c.reason });
        byIndex.set(idx, m);
    }
    return [...byIndex.values()].sort((a, b) => a.index - b.index);
}

export function markerLabel(m: ChangeMarker): string {
    return `${shortDay(m.date)}: ${m.items.map((i) => (i.reason ? `${i.text} (${i.reason})` : i.text)).join('; ')}`;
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
    return `${n} this week`;
}

/** Shown under the weigh-in count when the week's rate rests on too few weigh-ins. */
export const LOW_CONFIDENCE_TEXT = 'Too few weigh-ins this week for a firm rate.';

export function finishText(w: WeightSummary): string | null {
    return w.finish_estimate ? formatDay(w.finish_estimate) : null;
}

/** "4.7 lb to go" toward the phase's target weight, "Target reached", or null without a target or trend. */
export function toGoText(w: WeightSummary, p: PhaseInfo | null): string | null {
    if (!p || p.target_weight_lbs == null || w.trend_lbs == null) return null;
    const gap = p.target_weight_lbs - w.trend_lbs;
    const reached = p.kind === 'cut' ? gap >= 0 : p.kind === 'gain' ? gap <= 0 : Math.abs(gap) < 0.05;
    if (reached) return `Target ${lb(p.target_weight_lbs)} lb reached`;
    return `${lb(Math.abs(gap))} lb to ${lb(p.target_weight_lbs)} lb`;
}

// ---- lifts

export function setText(weight: number, reps: number): string {
    return `${Math.round(weight * 10) / 10}×${reps}`;
}

export function bestText(l: LiftSummary): string {
    return l.best ? `Best ${setText(l.best.weight, l.best.reps)} · e1RM ${Math.round(l.best.e1rm)}` : 'No sets in the last 4 weeks';
}

export function goalText(l: LiftSummary): string {
    return `Goal ${setText(l.goal_weight, l.goal_reps)} · e1RM ${Math.round(l.goal_e1rm)}`;
}

export function percentText(l: LiftSummary): string {
    return l.percent_of_goal == null ? '–' : `${Math.round(l.percent_of_goal)}%`;
}

/** The engine's reading of what the weight change is made of, if it has one. */
export function compositionText(s: Pick<Summary, 'highlights'>): string | null {
    return s.highlights?.find((h) => h.kind === 'composition')?.text ?? null;
}

/** "1.39× BW · goal around Jan 10 at this rate", "1.20× BW · aiming to hold". */
export function trajectoryText(l: LiftSummary, strength: StrengthGoal | null): string | null {
    const parts: string[] = [];
    if (l.bodyweight_ratio != null) parts.push(`${l.bodyweight_ratio.toFixed(2)}× BW`);
    if (!l.achieved) {
        if (l.projected_on) parts.push(`goal around ${shortDay(l.projected_on)} at this rate`);
        else if (strength === 'hold') parts.push('aiming to hold');
        else if (strength === 'accept_loss') parts.push('some loss is OK this phase');
        else if (l.e1rm_per_week != null && l.e1rm_per_week <= 0) parts.push('no upward trend yet');
    }
    return parts.length ? parts.join(' · ') : null;
}

export type Marker = { label: string; tone: 'success' | 'warn' | 'neutral' };

export function liftMarkers(l: LiftSummary): Marker[] {
    const out: Marker[] = [];
    if (l.achieved) out.push({ label: l.achieved_on ? `Achieved ${formatDay(l.achieved_on)}` : 'Achieved', tone: 'success' });
    if (l.stalled) out.push({ label: 'Stalled', tone: 'warn' });
    if (l.holding) out.push({ label: 'Holding', tone: 'neutral' });
    if (!l.trained_this_week && !l.achieved) out.push({ label: 'Not trained this week', tone: 'neutral' });
    return out;
}

/** One % of goal series per lift on shared, sorted date labels. */
export function liftChartData(lifts: LiftSummary[]): { labels: Day[]; series: { id: number; name: string; values: (number | null)[] }[] } {
    const dates = new Set<Day>();
    for (const l of lifts) for (const p of l.series ?? []) dates.add(p.date);
    const labels = [...dates].sort();
    return {
        labels,
        series: lifts.map((l) => {
            const by = new Map((l.series ?? []).map((p) => [p.date, p.percent]));
            return { id: l.goal_id, name: l.exercise_name, values: labels.map((d) => by.get(d) ?? null) };
        }),
    };
}

/** Best e1RM this week minus the best of the seven days before it; null unless both have a session. */
export function weekChange(l: Pick<LiftSummary, 'series'>, weekStart: Day): number | null {
    const prevStart = addDays(weekStart, -7);
    let cur: number | null = null;
    let prev: number | null = null;
    for (const p of l.series ?? []) {
        if (p.date >= weekStart) cur = Math.max(cur ?? p.e1rm, p.e1rm);
        else if (p.date >= prevStart) prev = Math.max(prev ?? p.e1rm, p.e1rm);
    }
    return cur == null || prev == null ? null : Math.round(cur - prev);
}

export function changeText(n: number | null): string {
    if (n == null) return '–';
    if (n === 0) return '±0';
    return n > 0 ? `+${n}` : `−${-n}`;
}

// ---- this week

export function ratioText(value: number, target: number | null, unit = ''): string {
    const u = unit ? ` ${unit}` : '';
    return target == null ? `${Math.round(value).toLocaleString()}${u}` : `${Math.round(value).toLocaleString()} / ${Math.round(target).toLocaleString()}${u}`;
}

export function dietCoverage(d: DietSummary): string {
    return `${d.complete_days}/${d.days_elapsed} days logged`;
}

export type MeterRow = { label: string; text: string; value: number; target: number | null; met: boolean };

/** Calorie and protein averages over the complete days, once there are enough of them. */
export function dietRows(d: DietSummary): MeterRow[] {
    if (!d.enough) return [];
    const rows: MeterRow[] = [];
    if (d.kcal_avg != null) rows.push({ label: 'Calories', text: `${ratioText(d.kcal_avg, d.kcal_target)} kcal`, value: d.kcal_avg, target: d.kcal_target, met: false });
    if (d.protein_avg != null)
        rows.push({ label: 'Protein', text: `${ratioText(d.protein_avg, d.protein_target)} g`, value: d.protein_avg, target: d.protein_target, met: d.protein_target != null && d.protein_avg >= d.protein_target });
    return rows;
}

export function dietShortfallText(d: DietSummary): string | null {
    if (d.enough) return null;
    return 'Not enough diet data yet: a day counts once it reaches 60% of the calorie target, and 4 are needed.';
}

export type ScoreTone = 'good' | 'watch' | 'none';
export type ScoreRow = { label: string; value: string; status: string; tone: ScoreTone };

const row = (label: string, value: string, status: string, tone: ScoreTone): ScoreRow => ({ label, value, status, tone });

function targetRow(label: string, value: number, target: number | null, closed: boolean, unit = ''): ScoreRow {
    const text = ratioText(value, target, unit);
    if (target == null || target <= 0) return row(label, text, 'No target', 'none');
    if (value >= target) return row(label, text, 'Met', 'good');
    return closed ? row(label, text, 'Missed', 'watch') : row(label, text, 'In progress', 'none');
}

/** The same rows every week, so weeks read alike: lifts, body weight, habits and diet. */
export function scorecard(s: Pick<Summary, 'week_start' | 'phase' | 'weight' | 'lifts' | 'week'>, status: WeekStatus): ScoreRow[] {
    const closed = status === 'closed';
    const w = s.week;
    const rows: ScoreRow[] = [liftsRow(s.lifts ?? [], s.week_start, closed), weightRow(s.weight, s.phase), targetRow('Sessions', w.sessions, w.sessions_target, closed)];

    if (w.steps_avg == null) rows.push(row('Steps', '–', 'Not logged', 'none'));
    else if (w.steps_target == null) rows.push(row('Steps', `${ratioText(w.steps_avg, null)} avg`, 'No target', 'none'));
    else if (w.steps_avg >= w.steps_target) rows.push(row('Steps', `${ratioText(w.steps_avg, w.steps_target)} avg`, 'Met', 'good'));
    else rows.push(row('Steps', `${ratioText(w.steps_avg, w.steps_target)} avg`, closed ? 'Below target' : 'Below so far', closed ? 'watch' : 'none'));

    if (w.cardio_target != null) rows.push(targetRow('Cardio', w.cardio_minutes, w.cardio_target, closed, 'min'));

    const d = w.diet;
    const days = dietCoverage(d);
    if (!d.enough) rows.push(row('Diet', days, 'Too few days', 'none'));
    else rows.push(row('Diet', d.kcal_avg != null ? `${ratioText(d.kcal_avg, d.kcal_target)} kcal` : days, 'Enough data', 'good'));
    return rows;
}

function liftsRow(lifts: LiftSummary[], weekStart: Day, closed: boolean): ScoreRow {
    if (!lifts.length) return row('Lifts', '–', 'No goal lifts', 'none');
    const up = lifts.filter((l) => (weekChange(l, weekStart) ?? 0) > 0).length;
    const stalled = lifts.filter((l) => l.stalled).length;
    const value = `${up} of ${lifts.length} up`;
    if (stalled) return row('Lifts', value, `${stalled} stalled`, 'watch');
    if (up) return row('Lifts', value, 'Progressing', 'good');
    if (!lifts.some((l) => l.trained_this_week)) return row('Lifts', value, 'Not trained', closed ? 'watch' : 'none');
    return row('Lifts', value, closed ? 'Flat' : 'No gains yet', 'none');
}

function weightRow(w: WeightSummary, p: PhaseInfo | null): ScoreRow {
    const value = w.rate_lbs_per_week == null ? '–' : weightRateText(w);
    if (!p) return row('Body weight', value, 'No phase', 'none');
    if (w.on_pace === true) return row('Body weight', value, 'On pace', 'good');
    if (w.on_pace === false) return row('Body weight', value, 'Off pace', 'watch');
    return row('Body weight', value, w.low_confidence ? 'Too few weigh-ins' : 'Pace unknown', 'none');
}

/** A signal's evidence, with the "Done: …" lines of actions already taken split out. */
export function splitEvidence(evidence: string[] | null): { evidence: string[]; done: string[] } {
    const out = { evidence: [] as string[], done: [] as string[] };
    for (const line of evidence ?? []) {
        if (line.startsWith('Done: ')) out.done.push(line.slice(6));
        else out.evidence.push(line);
    }
    return out;
}

export function canRate(week: Pick<ProgressWeek, 'status'>): boolean {
    return week.status !== 'closed';
}
