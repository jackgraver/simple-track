import type { Ymd } from "~/utils/day";

export const progressKeys = {
    all: ['progress'] as const,
    settings: ['progress', 'settings'] as const,
    phases: ['progress', 'phases'] as const,
    goals: ['progress', 'goals'] as const,
    habitTargets: ['progress', 'habit-targets'] as const,
    weekNotes: ['progress', 'week-notes'] as const,
    weekNotesRange: (from: Ymd, to: Ymd) => ['progress', 'week-notes', from, to] as const,
    weekNote: (start: Ymd) => ['progress', 'week-notes', 'week', start] as const,
    /** The dashboard's per-week summary. Everything that changes a week's numbers invalidates this prefix. */
    weeks: ['progress', 'weeks'] as const,
    caloriePreview: (deltaKcal: number) => ['progress', 'calorie-preview', deltaKcal] as const,
    changes: ['progress', 'changes'] as const,
    changesRange: (from: Ymd | null, to: Ymd | null) => ['progress', 'changes', from, to] as const,
    week: (start: Ymd | 'current') => ['progress', 'weeks', start] as const,
};
