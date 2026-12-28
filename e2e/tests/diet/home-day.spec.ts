import { expect, expectAnnounced, test, waitForApi } from '../../fixtures';
import { BREAKFAST, BOWL, dayPicker, eatenButton, logButton, loggedRow, mealsHeading, planMeal } from './home-helpers';

// /diet day view: day navigation, the week strip (desktop), water, empty states and load errors.
// Epoch: Thursday 2026-01-15 (week Sun Jan 11 - Sat Jan 17). `?offset=N` is N days in the past.

const tile = (page: import('@playwright/test').Page, label: RegExp) =>
  page.getByRole('list', { name: 'Days this week' }).getByRole('link', { name: label });

test.describe('diet home: day navigation', { tag: ['@diet'] }, () => {
  test('quick log on yesterday lands on yesterday, not today', async ({ page, api }) => {
    await page.goto('/diet');
    await expect(page.getByText('Nothing planned', { exact: true })).toBeVisible();
    await dayPicker(page, /^Wednesday, January 14/).click();
    await expect(page).toHaveURL(/offset=1/);
    await expect(page.getByRole('heading', { level: 1, name: /^Wed(nesday)?,? (Jan(uary)? 14|14 Jan(uary)?)$/ })).toBeVisible();

    await page.getByRole('button', { name: 'Quick log', exact: true }).click();
    const dialog = page.getByRole('dialog');
    await dialog.getByLabel('Name').fill('Late snack');
    await dialog.getByLabel('Calories').fill('300');
    const saved = waitForApi(page, 'POST /diet/meals/quick-log');
    await dialog.getByRole('button', { name: 'Log meal' }).click();
    await expect(loggedRow(page, 'Late snack')).toBeVisible();
    await saved;

    await page.reload();
    await expect(page).toHaveURL(/offset=1/);
    await expect(loggedRow(page, 'Late snack')).toBeVisible();
    await dayPicker(page, /^Thursday, January 15/).click();
    await expect(page).not.toHaveURL(/offset=/);
    await expect(page.getByText('Nothing planned', { exact: true })).toBeVisible();
    await expect(loggedRow(page, 'Late snack')).toHaveCount(0);
    expect((await api.dietDay(1)).day.loggedMeals).toHaveLength(1);
    expect((await api.dietDay(0)).day.loggedMeals).toHaveLength(0);
  });

  test('the planned circle logs on a past day too', async ({ page, api }) => {
    await planMeal(api, BREAKFAST, 1);
    await page.goto('/diet?offset=1');
    await expect(mealsHeading(page)).toHaveText('Meals · 1 to go');

    const saved = waitForApi(page, 'POST /diet/meals/meal/log-planned');
    await logButton(page, BREAKFAST.name).click(); // simple-track-64
    await saved;
    await expect(eatenButton(page, BREAKFAST.name)).toBeVisible();
    expect((await api.dietDay(1)).day.loggedMeals.map((l) => l.meal.name)).toEqual([BREAKFAST.name]);
    expect((await api.dietDay(0)).day.loggedMeals).toHaveLength(0);
  });
});

test.describe('diet home: week strip', { tag: ['@diet'] }, () => {
  test.skip(({ isMobile }) => isMobile, 'the week strip is desktop only; phones get the day switcher');
  test('tiles show their kcal, the summary counts logged days, and paging works', async ({ page, api }) => {
    await api.quickLog({ name: 'Today meal', calories: 500, daysAgo: 0 });
    await api.quickLog({ name: 'Yesterday meal', calories: 700, daysAgo: 1 });
    await api.quickLog({ name: 'Last week meal', calories: 400, daysAgo: 8 }); // Thu Jan 7
    await page.goto('/diet');

    await expect(page.getByRole('heading', { name: 'This week' })).toBeVisible();
    await expect(tile(page, /^Thursday, January 15, 500 of 2,500 kcal/)).toBeVisible();
    await expect(tile(page, /^Wednesday, January 14, 700 of 2,500 kcal/)).toBeVisible();
    await expect(tile(page, /^Tuesday, January 13, nothing logged/)).toBeVisible();
    await expect(tile(page, /^Thursday, January 15/)).toHaveAttribute('aria-current', 'date');
    await expect(page.getByText('avg 600 / 2,500 kcal · 2 days logged')).toBeVisible();

    await page.getByRole('button', { name: 'Previous week' }).click();
    await expect(page).toHaveURL(/offset=11/); // lands on Sunday Jan 4
    await expect(page.getByRole('heading', { name: 'Jan 4 – Jan 10' })).toBeVisible();
    await expect(tile(page, /^Wednesday, January 7, 400 of 2,500 kcal/)).toBeVisible();
    await expect(page.getByText('avg 400 / 2,500 kcal · 1 day logged')).toBeVisible();

    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(page.getByRole('heading', { name: 'This week' })).toBeVisible();
    await expect(page.getByText('avg 600 / 2,500 kcal · 2 days logged')).toBeVisible();
    await expect(page).not.toHaveURL(/offset=/);
  });

  // Reading a day (`/diet/logs/today` or `/diet/logs/days`) creates its row with the plan in force now,
  // so the strip must not read future days (simple-track-43).
  test('viewing the week creates no rows for future days', async ({ page, db }) => {
    await page.goto('/diet');
    await expect(tile(page, /^Saturday, January 17/)).toBeVisible(); // the strip has loaded all 7 days
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM days WHERE date >= '2026-01-16'`);
    expect(rows[0].n).toBe(0);
  });

  test('a week with nothing logged says so', async ({ page }) => {
    await page.goto('/diet?offset=7');
    await expect(page.getByText('Nothing logged this week')).toBeVisible();
  });
});

test.describe('diet home: water', { tag: ['@diet'] }, () => {
  test('a preset logs a drink, the entries dialog lists it, deleting persists', async ({ page, api }) => {
    await api.createDrinkSize('Glass', 8);
    await page.goto('/diet');
    const saved = waitForApi(page, 'POST /tracking/water');
    await page.getByRole('button', { name: 'Log Glass, 8 oz of water' }).click();
    await expectAnnounced(page, 'Logged 8 oz of water');
    await saved;

    await page.reload();
    const entries = page.getByRole('button', { name: /^Water entries for/ });
    await entries.click();
    const dialog = page.getByRole('dialog');
    await expect(dialog.getByText('8 oz', { exact: true })).toBeVisible();
    await expect(dialog.getByRole('button', { name: 'Delete water entry 8 oz' })).toHaveCount(1);

    const deleted = waitForApi(page, 'DELETE /tracking/water/:id');
    await dialog.getByRole('button', { name: 'Delete water entry 8 oz' }).click();
    await expect(dialog.getByText('No water logged')).toBeVisible();
    await deleted;

    await page.reload();
    await entries.click();
    await expect(page.getByRole('dialog').getByText('No water logged')).toBeVisible();
  });
});

// The day view loads `GET /diet/logs/today` and the week strip one `GET /diet/logs/days` (Sun to Thu: it
// skips future days). Queries retry twice on 5xx (3 attempts, ~1s then ~2s backoff), and a failing request
// stops at its first `days` SELECT, so a fault with `times: 2 * 3` fails every attempt of both requests and
// is used up exactly; which request takes which hit does not matter.
const REQUESTS = 2;
const ATTEMPTS = 3;
const dayRead = (r: import('@playwright/test').Response) =>
  r.request().method() === 'GET' && /\/api\/diet\/logs\/(today|days)$/.test(new URL(r.url()).pathname);

test.describe('diet home: load error', { tag: ['@diet'] }, () => {
  test.skip(({ isMobile }) => isMobile, 'counts the week strip\'s requests, which phones do not make');
  test('"Couldn\'t load this day" recovers with Retry', async ({ page, api, e2e }) => {
    await api.quickLog({ name: 'Lunch', calories: 600 });
    await e2e.fault({ table: 'days', op: 'query', times: REQUESTS * ATTEMPTS });
    let failures = 0;
    page.on('response', (r) => {
      if (dayRead(r) && r.status() === 500) failures++;
    });
    await page.goto('/diet');
    for (let round = 1; round <= ATTEMPTS; round++) {
      await expect.poll(() => failures).toBeGreaterThanOrEqual(round * REQUESTS); // a retry may beat the poll
      if (round < ATTEMPTS) await page.clock.runFor(5_000);
    }

    const dayError = page.getByRole('alert').filter({ hasText: "Couldn't load this day" });
    await expect(dayError).toBeVisible();
    await expect(page.getByRole('alert').filter({ hasText: "Couldn't load this week" })).toBeVisible();
    await expect(loggedRow(page, 'Lunch')).toHaveCount(0);

    await dayError.getByRole('button', { name: 'Retry' }).click();
    await expect(dayError).toHaveCount(0);
    await expect(loggedRow(page, 'Lunch')).toBeVisible();

    const weekError = page.getByRole('alert').filter({ hasText: "Couldn't load this week" });
    await weekError.getByRole('button', { name: 'Retry' }).click();
    await expect(weekError).toHaveCount(0);
    await expect(tile(page, /^Thursday, January 15, 600 of 2,500 kcal/)).toBeVisible();
  });
});

test.describe('diet home: empty states', { tag: ['@diet'] }, () => {
  test('nothing planned, nothing logged, no drink sizes', async ({ page }) => {
    await page.goto('/diet');
    await expect(page.getByText('Nothing planned', { exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Add drink sizes' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Log water' })).toBeVisible();
    await page.getByRole('button', { name: 'Add drink sizes' }).click();
    await expect(page).toHaveURL(/\/diet\/water-presets/);
  });

  test('everything logged: ticked, nothing to go, Log meal instead of Log next', async ({ page, api }) => {
    const p = await planMeal(api, BOWL);
    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.goto('/diet');
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(page.getByText('Nothing planned', { exact: true })).toHaveCount(0);
    await expect(mealsHeading(page)).toHaveText('Meals');
    await expect(page.getByRole('button', { name: /^Log next/ })).toHaveCount(0);
  });
});
