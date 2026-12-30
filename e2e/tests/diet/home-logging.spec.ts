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

// /diet day view on a phone: ticking a planned meal off (and back), Log next, and unlogging a meal. All
// optimistic (the row changes before the request), so every persistence check waits for the response
// (or holds it) before reloading.
// Seed: Maintenance plan 2500 kcal / P180 / C280 / F70; no meals until a test plans them.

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
  test('Log next and the circle log meals; the circle and Unlog put them back; totals follow', async ({ page, api, db }) => {
    const breakfast = await planMeal(api, BREAKFAST);
    const bowl = await planMeal(api, BOWL);
    await page.goto('/diet');
    await expect(mealsHeading(page)).toHaveText('Meals · 2 to go');
    await expect(kcalLeft(page)).toHaveText(/^2,500\s*kcal left$/);
    await expect(macro(page, 'Protein')).toHaveAttribute('aria-valuetext', '0 → 48 / 180'); // 13.9 + 33.7 planned
    await expect(logNext(page)).toContainText(BREAKFAST.name);
    // Pinned: in view without scrolling, on a screen shorter than the day.
    const viewport = page.viewportSize()!;
    await page.setViewportSize({ ...viewport, height: 400 });
    await expect(logNext(page)).toBeInViewport({ ratio: 1 });
    await page.setViewportSize(viewport);

    let saved = waitForApi(page, LOG_PLANNED);
    await logNext(page).click();
    await expect(eatenButton(page, BREAKFAST.name)).toBeVisible();
    await expect(logNext(page)).toContainText(BOWL.name);
    await expect(kcalLeft(page)).toHaveText(/^2,251\s*kcal left$/); // 2500 - 249
    await expect(macro(page, 'Protein')).toHaveAttribute('aria-valuetext', '14 → 48 / 180');
    expect(await rowNames(page)).toEqual([BREAKFAST.name, BOWL.name]); // rows keep their place until a reload
    await saved;
    await page.reload();
    await expect(eatenButton(page, BREAKFAST.name)).toBeVisible();
    expect(await rowNames(page)).toEqual([BOWL.name, BREAKFAST.name]); // what's next on top

    saved = waitForApi(page, LOG_PLANNED);
    await logButton(page, BOWL.name).click();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(mealsHeading(page)).toHaveText('Meals'); // nothing to go
    await expect(logNext(page)).toHaveCount(0);
    await saved;
    await page.reload();
    await expect(kcalLeft(page)).toHaveText(/^1,956\s*kcal left$/); // minus 295
    await expect(macro(page, 'Protein')).toHaveAttribute('aria-valuetext', '48 / 180');
    expect([await logCount(db, BREAKFAST.name), await logCount(db, BOWL.name)]).toEqual([1, 1]);

    let deleted = waitForApi(page, DELETE_LOGGED);
    await eatenButton(page, BREAKFAST.name).click();
    await expect(logButton(page, BREAKFAST.name)).toBeVisible();
    await deleted;
    deleted = waitForApi(page, DELETE_LOGGED);
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Unlog', exact: true }).click();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    await deleted;

    await page.reload();
    await expect(mealsHeading(page)).toHaveText('Meals · 2 to go'); // unlogged meals are planned again, not gone
    await expect(kcalLeft(page)).toHaveText(/^2,500\s*kcal left$/);
    expect(await logCount(db)).toBe(0);
    // Unlogging leaves the foods and the saved meals alone.
    const foods = await db.query(`SELECT count(*)::int AS n FROM foods WHERE deleted_at IS NULL`);
    expect(foods.rows[0].n).toBe(8);
    const library = (await api.savedMeals()).saved_meals;
    expect(library.map((m) => [m.ID, m.items.length]).sort()).toEqual([[breakfast.savedMealId, 2], [bowl.savedMealId, 2]]);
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
});
