import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import {
  BOWL,
  BREAKFAST,
  DELETE_LOGGED,
  LOG_PLANNED,
  eatenButton,
  kcalLeft,
  logButton,
  logNext,
  loggedRow,
  macro,
  mealsHeading,
  planMeal,
} from './home-helpers';

// /diet day view: ticking a planned meal off (and back), Log next, and deleting a logged meal. All
// optimistic (the row changes before the request), so every persistence check waits for the response
// (or holds it) before reloading.
// Seed: Maintenance plan 2500 kcal / P180 / C280 / F70; no meals until a test plans them.

const failedLog = (page: Page) =>
  page.waitForResponse((r) => r.request().method() === 'POST' && r.url().includes('/meal/log-planned') && r.status() === 500);

async function logCount(db: import('pg').Client, name?: string) {
  const { rows } = await db.query(
    `SELECT count(*)::int AS n FROM day_logs dl JOIN meals m ON m.id = dl.meal_id
     WHERE dl.deleted_at IS NULL AND ($1::text IS NULL OR m.name = $1)`,
    [name ?? null],
  );
  return rows[0].n as number;
}

/** Meal names in list order. */
const rowNames = (page: Page) =>
  page.getByRole('region', { name: /^Meals/ }).locator('button[aria-pressed]').evaluateAll((els) =>
    els.map((e) => (e.getAttribute('aria-label') ?? '').replace(/ eaten$/, '')),
  );

test.describe('diet home: log a planned meal', { tag: ['@diet'] }, () => {
  test('the circle logs it, updates the totals, and persists once', async ({ page, api, db }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    await expect(mealsHeading(page)).toHaveText('Meals · 1 to go');

    const saved = waitForApi(page, LOG_PLANNED);
    await logButton(page, BOWL.name).click();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(mealsHeading(page)).toHaveText('Meals');
    await expect(kcalLeft(page)).toHaveText(/^2,205\s*kcal left$/);
    await saved;

    await page.reload();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(mealsHeading(page)).toHaveText('Meals'); // no "N to go"
    expect(await logCount(db, BOWL.name)).toBe(1);
  });

  test('tapping the ticked circle again un-logs it', async ({ page, api, db }) => {
    const p = await planMeal(api, BOWL);
    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.goto('/diet');

    const deleted = waitForApi(page, DELETE_LOGGED);
    await eatenButton(page, BOWL.name).click();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    await expect(kcalLeft(page)).toHaveText(/^2,500\s*kcal left$/);
    await deleted;

    await page.reload();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    await expect(mealsHeading(page)).toHaveText('Meals · 1 to go');
    expect(await logCount(db)).toBe(0);
  });

  test('Log next logs the first planned meal; rows keep their place until a reload', async ({ page, api }) => {
    test.skip(!test.info().project.use.isMobile, 'the Log next bar is phone only');
    await planMeal(api, BREAKFAST);
    await planMeal(api, BOWL);
    await page.goto('/diet');
    await expect(logNext(page)).toContainText(BREAKFAST.name);
    expect(await rowNames(page)).toEqual([BREAKFAST.name, BOWL.name]);

    const saved = waitForApi(page, LOG_PLANNED);
    await logNext(page).click();
    await expect(eatenButton(page, BREAKFAST.name)).toBeVisible();
    await expect(logNext(page)).toContainText(BOWL.name);
    expect(await rowNames(page)).toEqual([BREAKFAST.name, BOWL.name]);
    await saved;

    await page.reload();
    await expect(eatenButton(page, BREAKFAST.name)).toBeVisible();
    expect(await rowNames(page)).toEqual([BOWL.name, BREAKFAST.name]); // what's next on top
  });

  test('phone: the Log next bar is in view without scrolling, even with a long day', async ({ page, api, isMobile }) => {
    test.skip(!isMobile, 'the bar is phone only');
    for (let i = 0; i < 6; i++) await planMeal(api, { ...BOWL, name: `${BOWL.name} ${i + 1}` });
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/diet');
    await expect(logNext(page)).toContainText(`${BOWL.name} 1`);
    await expect(logNext(page)).toBeInViewport({ ratio: 1 });
    await page.mouse.wheel(0, 2000);
    await expect(logNext(page)).toBeInViewport({ ratio: 1 });
  });

  test('double tap with the request held: logs, then un-logs behind it, and nothing is left', async ({ page, api, e2e, db }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    const requests: string[] = [];
    page.on('request', (r) => r.url().includes('/meal/log') && requests.push(`${r.method()} ${new URL(r.url()).pathname}`));

    const gate = await e2e.hold(LOG_PLANNED);
    await logButton(page, BOWL.name).dblclick();
    await gate.arrived();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    const deleted = waitForApi(page, DELETE_LOGGED);
    await gate.release();
    await deleted;

    await page.reload();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    expect(requests).toEqual(['POST /api/diet/meals/meal/log-planned', 'DELETE /api/diet/meals/meal/logged']);
    expect(await logCount(db)).toBe(0);
  });

  // A replay is de-duplicated by (day, meal) on the server; this pins it.
  test('dropped response: the retry does not duplicate the log', async ({ page, api, e2e, db }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    const gate = await e2e.hold(LOG_PLANNED, { phase: 'after' });
    await logButton(page, BOWL.name).click();
    await gate.arrived(); // committed; the response is held
    const saved = waitForApi(page, LOG_PLANNED);
    await gate.drop();
    await page.clock.fastForward(5_000);
    await saved;

    await page.reload();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    expect(await logCount(db)).toBe(1);
  });

  test('DB fault: the tick rolls back with a Retry toast, and Retry persists it', async ({ page, api, e2e, db }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    await e2e.fault({ table: 'day_logs', op: 'create', times: 2 }); // the first try and its one automatic retry
    const first = failedLog(page);
    await logButton(page, BOWL.name).click();
    await expect(eatenButton(page, BOWL.name)).toBeVisible(); // optimistic
    await first;
    const second = failedLog(page);
    await page.clock.runFor(5_000); // skip the retry backoff
    await second;

    const retry = page.getByRole('button', { name: 'Retry' });
    await expect(retry).toBeVisible();
    await expect(page.getByText('Couldn’t log that meal', { exact: true })).toBeVisible();
    await expect(logButton(page, BOWL.name)).toBeVisible(); // rolled back
    expect(await logCount(db)).toBe(0);

    const saved = waitForApi(page, LOG_PLANNED);
    await retry.click();
    await saved;
    await page.reload();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    expect(await logCount(db, BOWL.name)).toBe(1);
  });
});

test.describe('diet home: delete a logged meal', { tag: ['@diet'] }, () => {
  async function remove(page: Page, name: string) {
    await loggedRow(page, name).click();
    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await page.getByRole('dialog', { name: 'Delete Logged Meal' }).getByRole('button', { name: 'Confirm' }).click();
  }

  test('a logged planned meal: back to planned; its foods and saved meal survive', async ({ page, api, db }) => {
    const p = await planMeal(api, BOWL);
    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.goto('/diet');
    await expect(eatenButton(page, BOWL.name)).toBeVisible();

    const deleted = waitForApi(page, DELETE_LOGGED);
    await remove(page, BOWL.name);
    await expect(logButton(page, BOWL.name)).toBeVisible();
    await deleted;

    await page.reload();
    await expect(mealsHeading(page)).toHaveText('Meals · 1 to go'); // simple-track-61
    await expect(logButton(page, BOWL.name)).toBeVisible();
    expect(await logCount(db)).toBe(0);
    const foods = await db.query(`SELECT count(*)::int AS n FROM foods WHERE deleted_at IS NULL`);
    expect(foods.rows[0].n).toBe(8);
    const saved = await db.query(`SELECT count(*)::int AS n FROM saved_meals WHERE id = $1 AND deleted_at IS NULL`, [p.savedMealId]);
    expect(saved.rows[0].n).toBe(1);
    const items = await db.query(`SELECT count(*)::int AS n FROM saved_meal_items WHERE saved_meal_id = $1`, [p.savedMealId]);
    expect(items.rows[0].n).toBe(2);
  });

  test('a row still saving: deleted behind its log, nothing left after release and reload', async ({ page, api, e2e, db }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    const gate = await e2e.hold(LOG_PLANNED);
    await logButton(page, BOWL.name).click();
    await gate.arrived();
    await expect(page.getByRole('listitem').filter({ hasText: BOWL.name })).toHaveAttribute('aria-busy', 'true');

    await remove(page, BOWL.name); // queued behind the held log
    await expect(logButton(page, BOWL.name)).toBeVisible();
    const deleted = waitForApi(page, DELETE_LOGGED);
    await gate.release();
    await deleted;

    await page.reload();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    expect(await logCount(db)).toBe(0);
  });

  test('totals: logging moves eaten and what is still planned, deleting restores them', async ({ page, api }) => {
    await planMeal(api, BOWL);
    await planMeal(api, BREAKFAST);
    await page.goto('/diet');
    const value = (label: 'Protein' | 'Carbs' | 'Fat') => macro(page, label);
    await expect(kcalLeft(page)).toHaveText(/^2,500\s*kcal left$/);
    await expect(value('Protein')).toHaveAttribute('aria-valuetext', '0 → 48 / 180'); // 33.7 + 13.9 planned

    let saved = waitForApi(page, LOG_PLANNED);
    await logButton(page, BOWL.name).click();
    await expect(kcalLeft(page)).toHaveText(/^2,205\s*kcal left$/); // 2500 - 295
    await expect(value('Protein')).toHaveAttribute('aria-valuetext', '34 → 48 / 180');
    await expect(value('Carbs')).toHaveAttribute('aria-valuetext', '28 → 56 / 280');
    await expect(value('Fat')).toHaveAttribute('aria-valuetext', '4 → 14 / 70');
    await saved;

    saved = waitForApi(page, LOG_PLANNED);
    await logButton(page, BREAKFAST.name).click();
    await expect(kcalLeft(page)).toHaveText(/^1,956\s*kcal left$/); // minus 249
    await saved;
    await page.reload();
    await expect(kcalLeft(page)).toHaveText(/^1,956\s*kcal left$/);
    await expect(value('Protein')).toHaveAttribute('aria-valuetext', '48 / 180'); // nothing planned left

    const deleted = waitForApi(page, DELETE_LOGGED);
    await remove(page, BREAKFAST.name);
    await expect(kcalLeft(page)).toHaveText(/^2,205\s*kcal left$/);
    await deleted;
    await page.reload();
    await expect(kcalLeft(page)).toHaveText(/^2,205\s*kcal left$/);
    await expect(value('Protein')).toHaveAttribute('aria-valuetext', '34 → 48 / 180');
    await expect(value('Carbs')).toHaveAttribute('aria-valuetext', '28 → 56 / 280');
    await expect(value('Fat')).toHaveAttribute('aria-valuetext', '4 → 14 / 70');
  });
});
