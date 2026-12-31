import type { Page } from '@playwright/test';
import { QUERY_ATTEMPTS, expect, failAllAttempts, test, waitForApi } from '../../fixtures';
import { LEGS_PLAN, PUSH_PLAN } from './logger';

// Seed: the epoch is Thu 2026-01-15; the active program "Push Pull Legs" schedules Push on Monday,
// Pull on Wednesday and Legs (Back Squat 9, Romanian Deadlift 10, Leg Press 11, Leg Curl 12) on
// Thursday. Weeks start on Sunday. A finished day is checked at the end of blocks.spec.ts.
const TODAY = '2026-01-15';
const MONDAY = '2026-01-12';
const LAST_WEEK = '2026-01-08';
const LEGS_NAMES = ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl'];
const SWITCH = 'PATCH /workout/logs/switch-plan';

const planHeading = (page: Page, name: string) => page.getByRole('heading', { level: 2, name, exact: true });
const tile = (page: Page, weekday: string) =>
  page.getByRole('list', { name: 'Days this week' }).getByRole('link', { name: new RegExp(`^${weekday},`) });
const blockRows = (page: Page) => page.locator('#today-steps > li:not([id^="today-block-"])');
const blocksStatus = (page: Page, text: string) =>
  page.getByRole('region', { name: 'Blocks' }).getByText(text, { exact: true });

async function openHome(page: Page) {
  await page.goto('/gym');
  await expect(page.getByRole('list', { name: 'Days this week' })).toBeVisible();
}

/** Pick an entry from the Today card's plan menu ("Switch" or "Train anyway") and wait for the write. */
async function switchTo(page: Page, trigger: 'Switch workout' | 'Train anyway', item: string | RegExp) {
  await page.getByRole('button', { name: trigger }).click();
  const saved = waitForApi(page, SWITCH);
  await page.getByRole('menuitem', { name: item }).click();
  await saved;
}

test.describe('gym home: today card', { tag: ['@gym'] }, () => {
  test('fresh day: today\'s plan with its blocks, and Start workout opens it', { tag: ['@smoke'] }, async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'cardio', cardio_type: 'Bike', cardio_minutes: 10 });
    await openHome(page);
    await expect(page.getByText('Today · Thursday, Jan 15', { exact: true })).toBeVisible();
    await expect(planHeading(page, 'Legs')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'What to expect' })).toHaveCount(0); // nothing logged before
    await expect(blocksStatus(page, '2 blocks')).toBeVisible();
    await expect(blockRows(page)).toHaveText([
      /^1\s*Lifts\s*\(up next\)\s*4 exercises$/,
      /^2\s*Bike · Cardio\s*10 min planned$/,
    ]);
    await page.getByRole('link', { name: 'Start workout' }).click();
    await expect(page).toHaveURL(/\/gym\/logging$/);
    await expect(page.getByRole('heading', { level: 1, name: 'Legs' })).toBeVisible();
    for (const name of LEGS_NAMES) await expect(page.getByText(name, { exact: true }).first()).toBeVisible();
  });

  test('switch today: a pick replaces the plan, a rest day and back; the week still schedules Legs', async ({ page }) => {
    await openHome(page);
    await switchTo(page, 'Switch workout', 'Push');
    await expect(page.getByText('Switched to Push', { exact: true })).toBeVisible();
    await expect(planHeading(page, 'Push')).toBeVisible();
    await page.reload();
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(blocksStatus(page, '1 block')).toBeVisible();
    await expect(tile(page, 'Thursday')).toHaveAccessibleName(/, Legs, planned$/);

    await switchTo(page, 'Switch workout', 'Make it a rest day');
    await expect(page.getByText('Marked as a rest day', { exact: true })).toBeVisible();
    await page.reload();
    await expect(planHeading(page, 'Rest day')).toBeVisible();
    await switchTo(page, 'Train anyway', /^Legs/);
    await page.reload();
    await expect(planHeading(page, 'Legs')).toBeVisible();
    await expect(blocksStatus(page, '1 block')).toBeVisible();
  });

  test('other plans open inside the menu', async ({ page, api }) => {
    const { program } = await api.post<{ program: { ID: number } }>('/workout/programs', { name: 'Travel' });
    await api.createPlan(program.ID, 'Hotel gym');
    await openHome(page);
    await page.getByRole('button', { name: 'Switch workout' }).click();
    await expect(page.getByRole('menuitem', { name: 'Hotel gym' })).toHaveCount(0);
    await page.getByRole('menuitem', { name: 'Other plans' }).click();
    await expect(page.getByRole('group', { name: 'Travel' }).getByRole('menuitem', { name: 'Hotel gym' })).toBeVisible();
  });

  test('with several other programs, each opens to its own plans and back', async ({ page, api }) => {
    for (const [program, plan] of [['Travel', 'Hotel gym'], ['Strength', 'Workout A']]) {
      const r = await api.post<{ program: { ID: number } }>('/workout/programs', { name: program });
      await api.createPlan(r.program.ID, plan);
    }
    await openHome(page);
    await page.getByRole('button', { name: 'Switch workout' }).click();
    await page.getByRole('menuitem', { name: 'Other plans' }).click();
    await page.getByRole('menuitem', { name: /^Travel/ }).click();
    await expect(page.getByRole('menuitem', { name: 'Hotel gym' })).toBeVisible();
    await page.getByRole('menuitem', { name: 'Back from Travel' }).click();
    await page.getByRole('menuitem', { name: /^Strength/ }).click();
    await expect(page.getByRole('menuitem', { name: 'Hotel gym' })).toHaveCount(0);
    const saved = waitForApi(page, SWITCH);
    await page.getByRole('menuitem', { name: 'Workout A' }).click();
    await saved;
    await expect(planHeading(page, 'Workout A')).toBeVisible();
  });

  test('multiple plans: ticked together and saved once; the menu then opens with both ticked', async ({ page }) => {
    await openHome(page);
    const change = page.getByRole('button', { name: 'Switch workout' });
    const row = (name: string) => page.getByRole('menuitemcheckbox', { name });
    await change.click();
    await page.getByRole('menuitem', { name: 'Do multiple plans' }).click();
    await expect(row('Legs')).toBeChecked();
    await row('Push').click();
    const saved = waitForApi(page, SWITCH);
    await page.getByRole('menuitem', { name: 'Use Legs + Push' }).click();
    await saved;
    await expect(planHeading(page, 'Legs + Push')).toBeVisible();
    await expect(blocksStatus(page, '2 blocks')).toBeVisible();

    await change.click();
    await expect(row('Legs')).toBeChecked();
    await expect(row('Push')).toBeChecked();
    await page.getByRole('menuitem', { name: 'Pick just one' }).click();
    const single = waitForApi(page, SWITCH);
    await page.getByRole('menuitem', { name: /^Push/ }).click();
    await single;
    await page.reload();
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(blocksStatus(page, '1 block')).toBeVisible();
  });

  test('a slow switch shows the new plan at once, and Start waits for it to be saved', async ({ page, api, e2e }) => {
    await api.addPlanBlock(PUSH_PLAN, { type: 'cardio', cardio_type: 'Bike', cardio_minutes: 10 });
    await openHome(page);
    const gate = await e2e.hold(SWITCH);
    const preview = page.waitForResponse((r) => r.url().includes('switch-preview'));
    await page.getByRole('button', { name: 'Switch workout' }).click();
    await preview;
    await page.getByRole('menuitem', { name: 'Push' }).click();
    await gate.arrived();
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(blocksStatus(page, '2 blocks')).toBeVisible();
    await page.getByRole('button', { name: 'Start workout' }).click();
    await expect(page).toHaveURL(/\/gym$/);
    await gate.release();
    await expect(page).toHaveURL(/\/gym\/logging$/);
    await expect(page.getByRole('heading', { level: 1, name: 'Push' })).toBeVisible();
  });

  test('reopening the menu reuses its previews until the day changes', async ({ page }) => {
    let requests = 0;
    page.on('request', (r) => { if (r.url().includes('switch-preview')) requests++; });
    const trigger = page.getByRole('button', { name: 'Switch workout' });
    const push = page.getByRole('menuitem', { name: /^Push/ });
    await openHome(page);
    const first = page.waitForResponse((r) => r.url().includes('switch-preview'));
    await trigger.click();
    await first;
    await page.keyboard.press('Escape');
    await expect(push).toBeHidden();

    await trigger.click();
    const saved = waitForApi(page, SWITCH);
    await push.click();
    await saved;
    await expect(planHeading(page, 'Push')).toBeVisible();
    expect(requests).toBe(1);

    const second = page.waitForResponse((r) => r.url().includes('switch-preview'));
    await trigger.click();
    await second;
    expect(requests).toBe(2);
  });

  test('a failed switch goes back to the old plan and opens nothing', async ({ page, e2e }) => {
    await openHome(page);
    const gate = await e2e.hold(SWITCH);
    await page.getByRole('button', { name: 'Switch workout' }).click();
    await page.getByRole('menuitem', { name: 'Push' }).click();
    await gate.arrived();
    await page.getByRole('button', { name: 'Start workout' }).click();
    await gate.fail({ table: 'workout_log_plans', op: 'create' });
    await expect(planHeading(page, 'Legs')).toBeVisible();
    await expect(page.getByRole('link', { name: 'Start workout' })).toBeVisible();
    await expect(page).toHaveURL(/\/gym$/);
  });

  test('data loss: a started workout keeps its logged set when swapped away and back', async ({ page, api, db }) => {
    await api.logSet({ exerciseId: 9, reps: 8, weight: 100, date: TODAY });
    await openHome(page);
    await expect(page.getByRole('link', { name: 'Continue workout' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'So far' })).toBeVisible();
    await expect(blocksStatus(page, '0 of 1 done')).toBeVisible();
    await expect(page.locator('[id^="today-block-"]')).toContainText('Top set 100 lb × 8');

    await switchTo(page, 'Switch workout', 'Push');
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(blockRows(page)).toHaveText([/1 of \d+ done$/, /4 exercises$/]); // the started block stays
    await switchTo(page, 'Switch workout', /^Legs/);
    await page.reload();
    await expect(planHeading(page, 'Legs')).toBeVisible();
    await expect(blockRows(page)).toHaveText([/1 of 4 done$/]);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets WHERE deleted_at IS NULL`);
    expect(rows[0].n).toBe(1);
  });
});

test.describe('gym home: week strip', { tag: ['@gym'] }, () => {
  test('counts this week\'s sessions, and a trained day keeps the routine it ran when the schedule changes', async ({ page, api }) => {
    for (const date of [MONDAY, LAST_WEEK]) await api.logSet({ exerciseId: 1, reps: 8, weight: 100, date });
    await api.post(`/workout/plans/${LEGS_PLAN}/assign-day`, { day_of_week: 1 });
    await openHome(page);
    await expect(page.getByText('1 of 3 sessions · Push Pull Legs', { exact: true })).toBeVisible();
    const ring = page.getByRole('progressbar', { name: '1 of 3 sessions this week' });
    await expect(ring).toHaveAttribute('aria-valuenow', '1');
    await expect(ring).toHaveText('1/3');
    await expect(tile(page, 'Monday')).toHaveAccessibleName(/^Monday, January 12, Push, trained$/);
    await expect(tile(page, 'Wednesday')).toHaveAccessibleName(/^Wednesday, January 14, Pull, missed$/);
    await expect(tile(page, 'Thursday')).toHaveAccessibleName(/^Thursday, January 15, Legs, planned$/);
    await expect(tile(page, 'Thursday')).toHaveAttribute('aria-current', 'date');
    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(tile(page, 'Monday')).toHaveAccessibleName(/^Monday, January 19, Push \+ Legs, planned$/);
  });

  test('day and week navigation: a past day, tomorrow, next week and back to today', async ({ page }) => {
    await openHome(page);
    await tile(page, 'Monday').click();
    await expect(page).toHaveURL(/\/gym\?offset=3$/);
    await page.reload();
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(page.getByText('Monday · Jan 12', { exact: true })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Log this workout' })).toBeVisible();

    await tile(page, 'Friday').click();
    await expect(page).toHaveURL(/\/gym\?offset=-1$/);
    await expect(planHeading(page, 'Rest day')).toBeVisible();
    await expect(page.getByText('Tomorrow · Friday, Jan 16', { exact: true })).toBeVisible();

    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(page.getByRole('heading', { name: 'Jan 18 – Jan 24' })).toBeVisible();
    await tile(page, 'Monday').click();
    await expect(page).toHaveURL(/\/gym\?offset=-4$/);
    await expect(planHeading(page, 'Push')).toBeVisible();
    await expect(page.getByRole('link', { name: 'View plan' })).toHaveAttribute('href', /^\/gym\/plans\/\d+\/days\/1$/);

    await page.getByRole('button', { name: 'Previous week' }).click();
    await expect(page).toHaveURL(/\/gym$/);
    await expect(page.getByRole('heading', { name: 'This week' })).toBeVisible();
  });
});

test.describe('gym home: load failures', { tag: ['@gym'] }, () => {
  test('week fails to load, Retry recovers', async ({ page, e2e, api }) => {
    await api.logSet({ exerciseId: 1, reps: 8, weight: 100, date: MONDAY });
    // The activity query is the only raw statement on logged_sets.
    await e2e.fault({ table: 'logged_sets', op: 'row', times: QUERY_ATTEMPTS });
    await failAllAttempts(page, /\/api\/workout\/logs\/activity$/, () => page.goto('/gym'));
    const alert = page.getByRole('alert').filter({ hasText: "Couldn't load your week" });
    await expect(alert).toBeVisible();
    await expect(planHeading(page, 'Legs')).toBeVisible(); // the Today card is unaffected
    await alert.getByRole('button', { name: 'Retry' }).click();
    await expect(tile(page, 'Monday')).toHaveAccessibleName(/, Push, trained$/);
    await expect(alert).toHaveCount(0);
  });

  test('day fails to load, Retry recovers', async ({ page, e2e }) => {
    await e2e.fault({ table: 'workout_logs', op: 'query', times: QUERY_ATTEMPTS });
    await failAllAttempts(page, /\/api\/workout\/logs\/previous$/, () => page.goto('/gym'));
    const alert = page.getByRole('alert').filter({ hasText: "Couldn't load this day's workout" });
    await expect(alert).toBeVisible();
    await expect(tile(page, 'Thursday')).toBeVisible(); // the week strip is unaffected
    await alert.getByRole('button', { name: 'Retry' }).click();
    await expect(planHeading(page, 'Legs')).toBeVisible();
    await expect(alert).toHaveCount(0);
  });
});
