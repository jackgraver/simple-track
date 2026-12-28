import { computed, toValue, type MaybeRefOrGetter } from "vue";
import { offsetToDate } from "~/api/workout/dates";
import { ROLLING_YEAR_ACTIVITY, useWorkoutActivity, useWorkoutPrograms, useWorkoutSchedule } from "~/api/workout/queries";
import type { WorkoutPlan } from "~/api/workout/types";
import { DAY_NAMES, plansOnDay } from "~/pages/gym/plans/domain/week";
import { scheduleOf } from "~/pages/gym/plans/domain/cadence";
import { addDays, daysBetween, formatYmd, parseYmd, startOfWeek, weekdayOf, type Ymd } from "~/utils/day";

export type WeekDay = {
    key: Ymd;
    /** Gym `offset` query for this day: 0 = today, positive = past. */
    offset: number;
    weekday: string; // "Mon"
    dayOfMonth: number;
    scheduled: WorkoutPlan[];
    routines: string[];
    trained: boolean;
    isToday: boolean;
    isFuture: boolean;
    isSelected: boolean;
};

const WEEKDAY = new Intl.DateTimeFormat(undefined, { weekday: "short" });

/** The week, plus two weeks past its end for `nextScheduled`. */
const SCHEDULE_SPAN_DAYS = 21;

export type WeekProgress = { sessions: number; target: number; done: boolean; text: string };

/** Null without a target (no active program). */
export function weekProgress(sessions: number, target: number): WeekProgress | null {
    if (target <= 0) return null;
    const done = sessions >= target;
    const extra = sessions - target;
    let text = `${sessions} of ${target} sessions`;
    if (done) text = extra > 0 ? `Week done · ${extra} extra` : "Week done";
    return { sessions, target, done, text };
}

export function weekdayLong(day: Ymd): string {
    return formatYmd(day, { weekday: "long" });
}

/**
 * The week around the selected gym day: what the active program schedules on each day and
 * whether a session was logged. Also derives "sessions this week" from the same activity query
 * the heatmap uses (shared cache, no extra request).
 */
export function useGymWeek(offset: MaybeRefOrGetter<number>) {
    const programs = useWorkoutPrograms();
    // Same options as WorkoutActivityGraph's default view, so both read one cached response.
    const activity = useWorkoutActivity(ROLLING_YEAR_ACTIVITY);

    const today = computed(() => offsetToDate(0));
    const selected = computed(() => addDays(today.value, -toValue(offset)));

    const activeProgram = computed(() => {
        const list = programs.data.value?.programs ?? [];
        return list.find((p) => p.is_active && p.plans?.length) ?? null;
    });

    const weekStart = computed(() => startOfWeek(selected.value));
    const range = computed(() =>
        activeProgram.value
            ? { from: weekStart.value, to: addDays(weekStart.value, SCHEDULE_SPAN_DAYS - 1) }
            : null,
    );
    const schedule = useWorkoutSchedule(range);
    const plansById = computed(() => new Map((activeProgram.value?.plans ?? []).map((p) => [p.ID, p])));

    // Until the schedule loads, plain weekly routines are placed by weekday so the strip doesn't flash
    // empty; routines on any other cadence wait for the server, which owns those rules.
    const weeklyTemplate = computed(() => {
        const plans = (activeProgram.value?.plans ?? []).filter((p) => {
            const s = scheduleOf(p);
            return s.kind === "weekly" && s.every === 1;
        });
        return new Map(DAY_NAMES.map((_, d) => [d, plansOnDay(plans, d)] as const));
    });

    const scheduledOn = (day: Ymd): WorkoutPlan[] => {
        if (!activeProgram.value) return [];
        const ids = schedule.data.value?.days[day];
        if (!ids) return weeklyTemplate.value.get(weekdayOf(day)) ?? [];
        return ids.flatMap((id) => plansById.value.get(id) ?? []);
    };

    const trainedSet = computed(() => new Set(activity.data.value?.active_dates ?? []));

    const days = computed<WeekDay[]>(() => {
        const logged = activity.data.value?.day_plans ?? {};
        return Array.from({ length: 7 }, (_, i) => {
            const key = addDays(weekStart.value, i);
            const scheduled = scheduledOn(key);
            const ran = key < today.value ? logged[key] : undefined;
            return {
                key,
                offset: daysBetween(key, today.value),
                weekday: WEEKDAY.format(parseYmd(key)),
                dayOfMonth: parseYmd(key).getDate(),
                scheduled,
                routines: ran ?? scheduled.map((p) => p.name),
                trained: trainedSet.value.has(key),
                isToday: key === today.value,
                isFuture: key > today.value,
                isSelected: key === selected.value,
            };
        });
    });

    const isCurrentWeek = computed(() => days.value.some((d) => d.isToday));
    const sessionsThisWeek = computed(() => days.value.filter((d) => d.trained).length);
    const progress = computed(() => weekProgress(sessionsThisWeek.value, days.value.filter((d) => d.scheduled.length).length));

    /** The next scheduled training day after the selected one, within two weeks. */
    const nextScheduled = computed(() => {
        for (let i = 1; i <= 14; i++) {
            const day = addDays(selected.value, i);
            const plans = scheduledOn(day);
            if (plans.length) return { day, plans, inDays: i };
        }
        return null;
    });

    return {
        days,
        selected,
        activeProgram,
        isCurrentWeek,
        sessionsThisWeek,
        progress,
        nextScheduled,
        scheduledFor: scheduledOn,
        isPending: computed(() => programs.isPending.value || activity.isPending.value),
        isError: computed(() => programs.isError.value || activity.isError.value),
        error: computed(() => programs.error.value ?? activity.error.value),
        refetch: () => Promise.all([programs.refetch(), activity.refetch()]),
    };
}
