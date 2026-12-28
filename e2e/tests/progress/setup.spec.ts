import type { Page } from '@playwright/test';
import { expect, expectAnnounced, test, waitForApi } from '../../fixtures';
import { dragReorder } from '../../fixtures/drag';
import { BENCH, logWeights, openChangeLog } from './helpers';


test.describe('progress: first run and setup', { tag: ['@progress'] }, () => {
  test('a fresh user is walked through the setup flow and lands on the dashboard', { tag: ['@smoke'] }, async ({ page }) => {
    await page.goto('/home');
    await expect(page.getByRole('heading', { name: 'Set up your progress' })).toBeVisible();

    await page.getByRole('button', { name: 'Next' }).click();
    await page.getByRole('button', { name: 'Cut', exact: true }).click();
    const started = waitForApi(page, 'POST /progress/phases');
    await page.getByRole('button', { name: 'Start moderate cut' }).click();
    await started;

    await page.getByRole('combobox', { name: 'Search exercises…' }).fill('Bench');
    await page.getByRole('option', { name: 'Barbell Bench Press' }).click();
    // a barbell goal is set by its plates, as on the logging screen: two 45s a side on the bar
    const plates = page.getByRole('region', { name: 'Plates' });
    await plates.getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await plates.getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await expect(plates.getByText('225 lb', { exact: true })).toBeVisible();
    await page.getByRole('spinbutton', { name: 'Reps', exact: true }).fill('2');
    const goal = waitForApi(page, 'POST /progress/goals');
    await page.getByRole('button', { name: 'Add goal' }).click();
    await goal;
    await expect(page.getByRole('listitem').filter({ hasText: 'Barbell Bench Press' })).toContainText('225');
    await page.getByRole('button', { name: 'Continue' }).click();

    await page.getByRole('combobox', { name: 'Week starts on' }).selectOption({ label: 'Friday' });
    const saved = waitForApi(page, 'PUT /progress/settings');
    await page.getByRole('button', { name: 'Save settings' }).click();
    await saved;

    await expect(page.getByRole('heading', { name: 'Cut · week 1' })).toBeVisible();
    await expect(page.getByRole('radio', { name: /Barbell Bench Press/ })).toBeVisible();
    await expect(page.getByRole('region', { name: 'This week' })).toBeVisible();

    await page.reload();
    await expect(page.getByRole('heading', { name: 'Cut · week 1' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Set up your progress' })).toHaveCount(0);
    const settings = await page.request.get('/api/progress/settings');
    expect((await settings.json()).settings.week_starts_on).toBe(5);
  });

  test('goal rows: tap to open and save, drag to reorder, delete', async ({ page, api, isMobile }) => {
    await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
    for (const [id, weight] of [[BENCH, 225], [4, 80], [9, 315]] as const) {
      await api.post('/progress/goals', { exercise_id: id, weight_lbs: weight, reps: 5 });
    }
    await page.goto('/progress/setup');
    const rows = page.getByRole('region', { name: 'Goal lifts' }).getByRole('listitem');
    const names = () => rows.locator('button[aria-expanded]').allInnerTexts();
    await expect(rows).toHaveCount(3);

    const pushdown = page.getByRole('button', { name: /^Triceps Pushdown/ });
    await pushdown.click();
    await expect(pushdown).toHaveAttribute('aria-expanded', 'true');
    await rows.filter({ hasText: 'Triceps Pushdown' }).getByRole('spinbutton', { name: 'Weight' }).fill('90');
    const saved = waitForApi(page, 'PATCH /progress/goals/:id');
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await saved;
    await expect(pushdown).toHaveAttribute('aria-expanded', 'false');
    await expect(pushdown).toContainText('90 lb × 5');

    const reordered = waitForApi(page, 'PUT /progress/goals/order');
    await dragReorder(page, rows.filter({ hasText: 'Back Squat' }), rows.filter({ hasText: 'Barbell Bench Press' }), isMobile);
    await reordered;
    await expect(rows.locator('button[aria-expanded="true"]')).toHaveCount(0);
    await expect.poll(async () => (await names()).map((n) => n.split('\n')[0])).toEqual(['Back Squat', 'Barbell Bench Press', 'Triceps Pushdown']);
    await page.reload();
    await expect.poll(async () => (await names()).map((n) => n.split('\n')[0])).toEqual(['Back Squat', 'Barbell Bench Press', 'Triceps Pushdown']);

    // an open row folds up when it is picked up, and still moves (up: rows above it don't shift as it folds)
    const bench = page.getByRole('button', { name: /^Barbell Bench Press/ });
    await bench.click();
    await expect(bench).toHaveAttribute('aria-expanded', 'true');
    const movedOpen = waitForApi(page, 'PUT /progress/goals/order');
    await dragReorder(page, bench, rows.filter({ hasText: 'Back Squat' }), isMobile);
    await movedOpen;
    await expect(bench).toHaveAttribute('aria-expanded', 'false');
    await expect.poll(async () => (await names()).map((n) => n.split('\n')[0])).toEqual(['Barbell Bench Press', 'Back Squat', 'Triceps Pushdown']);
    await bench.click();
    const removed = waitForApi(page, 'DELETE /progress/goals/:id');
    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await removed;
    await expect(rows).toHaveCount(2);

    // Undo puts it back on top, where it was.
    const restored = waitForApi(page, 'POST /progress/goals');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect.poll(async () => (await names()).map((n) => n.split('\n')[0])).toEqual(['Barbell Bench Press', 'Back Squat', 'Triceps Pushdown']);
    await expect(bench).toContainText('225 lb × 5');
  });

  test('add a goal: choosing a different exercise starts the picker over', async ({ page, api }) => {
    await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
    await page.goto('/progress/setup');
    const box = page.getByRole('combobox', { name: 'Search exercises…' });
    await box.fill('dumbell');
    await expect(page.getByRole('option', { name: 'Face Pull' })).toHaveCount(0);
    await page.getByRole('option', { name: 'Dumbbell Curl' }).click();
    await page.getByRole('button', { name: 'Choose a different exercise' }).click();
    await box.click();
    await expect(box).toHaveValue('');
    await expect(page.getByRole('option', { name: 'Face Pull' })).toBeVisible();
  });

  test('setup page: new habit target version, then end the phase', async ({ page, api }) => {
    await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
    await api.post('/progress/habit-targets', { effective_from: '2026-01-01', steps_per_day: 8000, reason: 'first' });
    await page.goto('/progress/setup');
    await expect(page.getByRole('heading', { name: 'Habit targets' })).toBeVisible();
    await expect(page.getByRole('spinbutton', { name: 'Steps per day' })).toHaveValue(/8.?000/);

    await page.getByRole('spinbutton', { name: 'Steps per day' }).fill('9500');
    await page.getByRole('textbox', { name: 'Why the change (optional)' }).fill('more walking');
    const saved = waitForApi(page, 'POST /progress/habit-targets');
    await page.getByRole('button', { name: 'Save targets' }).click();
    await saved;
    await expect(page.getByRole('button', { name: 'Targets saved' })).toBeVisible();
    await expectAnnounced(page, 'Targets saved');
    await expect(page.getByRole('listitem').filter({ hasText: 'more walking' })).toContainText('Current');
    await expect(page.getByRole('listitem').filter({ hasText: 'first' })).toBeVisible();

    await page.reload();
    await expect(page.getByRole('spinbutton', { name: 'Steps per day' })).toHaveValue(/9.?500/);

    // Delete an old version, then Undo: same start date, targets and reason.
    const versions = async () =>
      (await api.get<{ targets: Record<string, unknown>[] }>('/progress/habit-targets')).targets.map((t) => [t.effective_from, t.steps_per_day, t.reason]);
    const before = await versions();
    const deleted = waitForApi(page, 'DELETE /progress/habit-targets/:id');
    await page.getByRole('listitem').filter({ hasText: 'first' }).getByRole('button', { name: /^Delete the version/ }).click();
    await deleted;
    await expect(page.getByRole('listitem').filter({ hasText: 'first' })).toHaveCount(0);
    const restored = waitForApi(page, 'POST /progress/habit-targets');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(page.getByRole('listitem').filter({ hasText: 'first' })).toBeVisible();
    expect(await versions()).toEqual(before);

    await expect((await openChangeLog(page)).getByText('more walking', { exact: true })).toBeVisible();

    await page.goto('/progress/setup');
    await page.getByRole('button', { name: 'End phase' }).click();
    const ended = waitForApi(page, 'POST /progress/phases/:id/end');
    await page.getByRole('dialog').getByRole('button', { name: 'End phase' }).click();
    await ended;
    await expect(page.getByRole('button', { name: 'Next' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Past phases' })).toBeVisible();

  });

  test('setup page: start a maintain phase over the running cut', async ({ page, api }) => {
    await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
    await page.goto('/progress/setup');
    await page.getByRole('button', { name: 'Start new phase' }).click();
    await page.getByRole('button', { name: 'Next' }).click();
    await page.getByRole('button', { name: 'Maintain', exact: true }).click();
    const started = waitForApi(page, 'POST /progress/phases');
    await page.getByRole('button', { name: 'Start maintain', exact: true }).click();
    await started;
    await expectAnnounced(page, 'Maintain phase started');

    await page.reload();
    await expect(page.getByRole('button', { name: 'Start new phase' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Past phases' })).toBeVisible();
    const phases = (await api.get<{ phases: { kind: string; ended_on: string | null }[] }>('/progress/phases')).phases;
    expect(phases.filter((p) => p.ended_on == null).map((p) => p.kind)).toEqual(['maintain']);
    expect(phases.find((p) => p.kind === 'cut')?.ended_on).toBe('2026-01-14'); // the cut ends the day before
  });

  test('setup page: end the phase, then start a maintain phase the same day', async ({ page, api }) => {
    await api.post('/progress/phases', { kind: 'cut', target_rate_lbs: -0.75, started_on: '2025-12-15' });
    await page.goto('/progress/setup');
    await page.getByRole('button', { name: 'End phase' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'End phase' }).click();
    await page.getByRole('button', { name: 'Next' }).click();
    await page.getByRole('button', { name: 'Maintain', exact: true }).click();
    await page.getByRole('button', { name: 'Start maintain', exact: true }).click();
    await expectAnnounced(page, 'Maintain phase started');
  });

  test('setup page: a target below the trend offers cut plans, and the aggressive one saves its pace and strength goal', async ({ page, api }) => {
    await logWeights(api, '2026-01-01', '2026-01-15', 180);
    await page.goto('/progress/setup');
    const target = page.getByLabel('Where do you want your weight to be?');
    await expect(target).toHaveValue('180');
    await target.fill('170');
    await page.getByRole('button', { name: 'Next' }).click();

    await expect(page.getByText('Cut plan', { exact: true })).toBeVisible();
    await expect(page.getByText(/^180 → 170\s*lb$/)).toBeVisible();
    await expect(page.getByText(/^10 lb to lose/)).toBeVisible();
    await page.getByText('Aggressive', { exact: true }).click();
    await expect(page.getByRole('radio', { name: /^Aggressive/ })).toBeChecked();
    await expect(page.getByText(/^1,000\s*kcal\/day$/)).toBeVisible();
    await expect(page.getByText('below maintenance · 2 lb a week', { exact: true })).toBeVisible();
    await expect(page.getByText('Some loss is OK', { exact: true })).toBeVisible();
    const started = waitForApi(page, 'POST /progress/phases');
    await page.getByRole('button', { name: 'Start aggressive cut' }).click();
    await started;

    const phases = (await api.get<{ phases: { kind: string; target_rate_lbs: number; target_weight_lbs: number; strength_goal: string }[] }>('/progress/phases')).phases;
    expect(phases[0]).toMatchObject({ kind: 'cut', target_rate_lbs: -2, target_weight_lbs: 170, strength_goal: 'accept_loss' });
  });
});
