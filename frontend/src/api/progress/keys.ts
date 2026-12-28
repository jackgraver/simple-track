export const progressKeys = {
    all: ['progress'] as const,
    settings: ['progress', 'settings'] as const,
    phases: ['progress', 'phases'] as const,
    goals: ['progress', 'goals'] as const,
    habitTargets: ['progress', 'habit-targets'] as const,
    weekNotes: ['progress', 'week-notes'] as const,
    weekNotesRange: (from: string, to: string) => ['progress', 'week-notes', from, to] as const,
    weekNote: (start: string) => ['progress', 'week-notes', 'week', start] as const,
    /** The dashboard's per-week summary. Everything that changes a week's numbers invalidates this prefix. */
    weeks: ['progress', 'weeks'] as const,
    caloriePreview: (deltaKcal: number) => ['progress', 'calorie-preview', deltaKcal] as const,
    changes: ['progress', 'changes'] as const,
    changesRange: (from: string, to: string) => ['progress', 'changes', from, to] as const,
    week: (start: string) => ['progress', 'weeks', start] as const,
};
