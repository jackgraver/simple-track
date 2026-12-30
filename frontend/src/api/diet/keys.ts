import type { Ymd } from "~/utils/day";

export const dietKeys = {
    all: ['diet'] as const,
    days: {
        /** Prefix covering per-day logs and month planned summaries. */
        all: ['diet', 'days'] as const,
        /** Keyed by the day, never a relative offset. */
        day: (date: Ymd) => ['diet', 'days', 'day', date] as const,
        /** One request for several days; its response is copied into each `day` entry. */
        range: (dates: Ymd[]) => ['diet', 'days', 'range', ...dates] as const,
        monthPlannedSummaryAll: ['diet', 'days', 'month-planned-summary'] as const,
        monthPlannedSummary: (month: string) =>
            ['diet', 'days', 'month-planned-summary', month] as const,
    },
    plans: {
        all: ['diet', 'plans'] as const,
    },
    foodTags: ['diet', 'food-tags'] as const,
    meals: {
        detail: (id: number) => ['diet', 'meals', 'detail', id] as const,
    },
    mutations: {
        logPlanned: () => ['diet', 'mutations', 'log-planned'] as const,
        unlog: () => ['diet', 'mutations', 'unlog'] as const,
        quickLog: () => ['diet', 'mutations', 'quick-log'] as const,
        addPlanned: () => ['diet', 'mutations', 'add-planned'] as const,
        deletePlanned: () => ['diet', 'mutations', 'delete-planned'] as const,
        restorePlanned: () => ['diet', 'mutations', 'restore-planned'] as const,
        skipPlanned: () => ['diet', 'mutations', 'skip-planned'] as const,
        reorderPlanned: () => ['diet', 'mutations', 'reorder-planned'] as const,
        copyPlannedDay: () => ['diet', 'mutations', 'copy-planned-day'] as const,
        logEditedOnDay: () => ['diet', 'mutations', 'log-edited-on-day'] as const,
        updateLoggedOnDay: () => ['diet', 'mutations', 'update-logged-on-day'] as const,
        updatePlanned: () => ['diet', 'mutations', 'update-planned'] as const,
    },
    foods: {
        /** Prefix of every "My foods" search; create, edit and delete invalidate it. */
        mine: ['diet', 'foods', 'mine'] as const,
    },
    savedMeals: {
        all: ['diet', 'saved-meals'] as const,
        list: () => ['diet', 'saved-meals', 'list'] as const,
        detail: (id: number) => ['diet', 'saved-meals', 'detail', id] as const,
    },
} as const;
