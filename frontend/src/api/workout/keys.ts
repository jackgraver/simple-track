import type { WorkoutActivityOpts, WorkoutTimingOpts } from './types';
import type { Ymd } from '~/utils/day';

/** One root (`['workout']`). Day-scoped keys use the absolute date, never the offset. */
export const workoutKeys = {
    all: ['workout'] as const,
    days: {
        all: ['workout', 'days'] as const,
        /** `GET /workout/logs/previous` for one date. Readers needing a slice use `select`. */
        day: (date: Ymd) => ['workout', 'days', 'day', date] as const,
    },
    switchPreviews: (date: Ymd, options: readonly number[][]) => ['workout', 'switch-preview', date, options] as const,
    activity: {
        all: ['workout', 'activity'] as const,
        list: (opts: WorkoutActivityOpts) =>
            ['workout', 'activity', opts.mode, opts.weeks, opts.days] as const,
    },
    timing: {
        all: ['workout', 'timing'] as const,
        list: (opts: WorkoutTimingOpts) => ['workout', 'timing', opts.days, opts.planIds.join(','), opts.before] as const,
    },
    exercises: {
        all: ['workout', 'exercises'] as const,
        /** Picker search base keys (one per exclusion set); `useServerSearch` appends the query. */
        search: (exclude: string) => ['workout', 'exercises', 'search', exclude] as const,
        searchPages: (exclude: string) => ['workout', 'exercises', 'search-pages', exclude] as const,
        progression: (id: number) => ['workout', 'exercises', 'progression', id] as const,
    },
    plans: {
        all: ['workout', 'plans'] as const,
        list: () => ['workout', 'plans', 'all'] as const,
    },
    programs: ['workout', 'programs'] as const,
    /** Under `programs` so every routine or program change, which invalidates `programs`, refreshes it too. */
    schedule: (from: Ymd | null, to: Ymd | null) => ['workout', 'programs', 'schedule', from, to] as const,
    /** Under `days` so logging a session, which invalidates the day, refreshes it too. */
    planSessions: (planId: number, date: Ymd) => ['workout', 'days', 'plan-sessions', planId, date] as const,
    /** Mutation keys (not query keys): pending/failed state is read from the mutation cache. */
    mutations: {
        sets: ['workout', 'mutations', 'sets'] as const,
        logSet: () => ['workout', 'mutations', 'sets', 'create'] as const,
        updateSet: () => ['workout', 'mutations', 'sets', 'update'] as const,
        deleteSet: () => ['workout', 'mutations', 'sets', 'delete'] as const,
        notes: () => ['workout', 'mutations', 'sets', 'notes'] as const,
        addExercise: () => ['workout', 'mutations', 'exercise', 'add'] as const,
        removeExercise: () => ['workout', 'mutations', 'exercise', 'remove'] as const,
        switchPlan: () => ['workout', 'mutations', 'switch-plan'] as const,
        blockDone: () => ['workout', 'mutations', 'block', 'done'] as const,
        blockSkip: () => ['workout', 'mutations', 'block', 'skip'] as const,
        blockMobility: () => ['workout', 'mutations', 'block', 'mobility'] as const,
        blockCardio: () => ['workout', 'mutations', 'block', 'cardio'] as const,
        blockAddExercise: () => ['workout', 'mutations', 'block', 'exercise', 'add'] as const,
        blockRemoveExercise: () => ['workout', 'mutations', 'block', 'exercise', 'remove'] as const,
        blockAdd: () => ['workout', 'mutations', 'block', 'add'] as const,
        blockMobilityItems: () => ['workout', 'mutations', 'block', 'mobility-items'] as const,
    },
} as const;
