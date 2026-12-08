import type { ProgressChange, ChangeSource, Day, Phase, ProgressWeek } from '~/api/progress/types';
import { addDays, paceText, statusLabel, statusTone } from '~/pages/home/domain/home';
import { kindLabel, rateLabel } from '~/pages/progress/setup/domain/setup';

export const FALLBACK_WEEKS = 12;
export const PAGE_SIZE = 6;

/** Where the history starts: the earliest phase start, or `FALLBACK_WEEKS` weeks before the current week. */
export function historyStart(phases: Pick<Phase, 'started_on'>[], currentStart: Day): Day {
    const earliest = phases.map((p) => p.started_on).sort()[0];
    return earliest ?? addDays(currentStart, -FALLBACK_WEEKS * 7);
}

/**
 * Week starts from the week before the current one back to the week that contains `from`, newest
 * first. Weeks sit on the current week's boundary, so they match what the server accepts.
 */
export function pastWeekStarts(currentStart: Day, from: Day): Day[] {
    const out: Day[] = [];
    for (let s = addDays(currentStart, -7); addDays(s, 6) >= from; s = addDays(s, -7)) out.push(s);
    return out;
}

// ---- change log

export type ChangeGroup = { key: string; label: string; items: ProgressChange[] };

const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

export function monthLabel(day: Day): string {
    const [y, m] = day.split('-').map(Number);
    return y && m ? `${MONTHS[m - 1]} ${y}` : day;
}

/** Changes grouped by month, newest month first; within a month the input order is kept. */
export function groupChangesByMonth(changes: ProgressChange[]): ChangeGroup[] {
    const groups = new Map<string, ChangeGroup>();
    for (const c of [...changes].sort((a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0))) {
        const key = c.date.slice(0, 7);
        let g = groups.get(key);
        if (!g) groups.set(key, (g = { key, label: monthLabel(c.date), items: [] }));
        g.items.push(c);
    }
    return [...groups.values()];
}

/** "Dec 4". */
export function shortDay(day: Day): string {
    const [, m, d] = day.split('-').map(Number);
    return m && d ? `${MONTHS[m - 1]!.slice(0, 3)} ${d}` : day;
}

const SOURCE_LABELS: Record<ChangeSource, string> = { action: 'Action', phase: 'Phase', diet: 'Diet', habits: 'Habits' };

export function sourceLabel(source: ChangeSource): string {
    return SOURCE_LABELS[source] ?? source;
}

// ---- week rows

export function weekRowPhase(week: ProgressWeek): string {
    const p = week.summary.phase;
    return p ? `${kindLabel(p.kind)} · week ${p.week_number}` : 'No phase';
}

export function weekRowWeight(week: ProgressWeek): string {
    const w = week.summary.weight;
    if (w.trend_lbs == null) return 'No weight trend';
    const trend = `${Math.round(w.trend_lbs * 10) / 10} lb`;
    return w.rate_lbs_per_week == null ? trend : `${trend} · ${rateLabel(w.rate_lbs_per_week)}`;
}

export function weekRowSessions(week: ProgressWeek): string {
    const { sessions, sessions_target: target } = week.summary.week;
    return target == null ? `${sessions} sessions` : `${sessions} / ${target} sessions`;
}

export function weekRowDiet(week: ProgressWeek): string {
    const r = week.summary.week.diet.rating;
    return r == null ? 'Diet not rated' : `Diet ${r}/5`;
}

export function weekRowSignals(week: ProgressWeek): string {
    const n = week.summary.signals?.length ?? 0;
    return n === 0 ? 'No signals' : `${n} ${n === 1 ? 'signal' : 'signals'}`;
}

export function weekRowStatus(week: ProgressWeek): string {
    return week.status === 'closing' ? 'Closing' : statusLabel(week.status);
}

export type RowBadge = { label: string; tone: 'success' | 'warn' | 'neutral' };

/** The week's pace, plus its status while it is still open; a closed week needs no status badge. */
export function weekRowBadges(week: ProgressWeek): RowBadge[] {
    const out: RowBadge[] = [];
    if (week.status !== 'closed') out.push({ label: weekRowStatus(week), tone: statusTone(week.status) });
    if (week.summary.phase && week.summary.weight.on_pace != null) out.push({ label: paceText(week.summary.weight).text, tone: paceText(week.summary.weight).tone });
    return out;
}

export function weekLink(start: Day): string {
    return `/home?week=${start}`;
}
