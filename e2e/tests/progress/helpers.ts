import type { Page } from '@playwright/test';
import type { Api } from '../../fixtures/api';

export const TODAY = '2026-01-15'; // Thursday; the fixtures' clock
export const BENCH = 1; // seeded "Barbell Bench Press"
export const ZONE = 'America/Toronto';

export function addDays(day: string, n: number): string {
  const d = new Date(`${day}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

/** Every day from `from` to `to`, inclusive. */
export function daysBetween(from: string, to: string): string[] {
  const out: string[] = [];
  for (let d = from; d <= to; d = addDays(d, 1)) out.push(d);
  return out;
}

export const progress = (page: Page) => ({
  main: page.getByRole('main'),
  section: (name: string) => page.getByRole('region', { name }),
});

/** Settings in the app's zone, a cut that started 2025-12-15, and a bench goal of 225x2. */
export async function arrangeProgram(api: Api, o: { weekStartsOn: number; stepsTarget?: number | null; sessionsTarget?: number | null }) {
  await api.put('/progress/settings', { week_starts_on: o.weekStartsOn, timezone: ZONE });
  await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
  await api.post('/progress/goals', { exercise_id: BENCH, weight_lbs: 225, reps: 2 });
  await api.post('/progress/habit-targets', {
    effective_from: '2025-12-15',
    steps_per_day: o.stepsTarget ?? null,
    sessions_per_week: o.sessionsTarget ?? null,
    reason: 'start',
  });
}

export async function logWeights(api: Api, from: string, to: string, lbs: number) {
  await Promise.all(daysBetween(from, to).map((d) => api.saveWeight(d, lbs)));
}

export async function logSteps(api: Api, from: string, to: string, steps: number) {
  await Promise.all(daysBetween(from, to).map((d) => api.post('/tracking/steps', { date: d, steps })));
}

/** Below lg the history page shows its two lists as tabs; from lg both are on screen. */
export async function openChangeLog(page: Page) {
  await page.goto('/progress/history');
  const narrow = (page.viewportSize()?.width ?? 1280) < 1024;
  if (narrow) await page.getByRole('group', { name: 'History view' }).getByRole('button', { name: 'Change log' }).click();
  return page.getByRole('region', { name: 'Change log' });
}
