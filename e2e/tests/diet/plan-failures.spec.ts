import { expect, test, waitForApi } from '../../fixtures';
import { ADD, createSavedMeals, dayCard, expectEmpty, OFFSET, plannedChip, railMeal } from './plan-helpers';

// /diet/edit-planned: a failed load shows Retry, a failed write rolls back (and Retry saves it).
// Queries retry twice on 5xx (3 attempts, ~1s then ~2s backoff), the plan writes once (2 attempts), so
// a fault must fail every attempt to surface; page.clock.runFor skips the backoff after a failed response.

const ATTEMPTS = 3;
const dayLoad = (r: import('@playwright/test').Response) =>
  r.request().method() === 'GET' && new URL(r.url()).pathname === '/api/diet/logs/days';

test.describe('diet plan: failures', { tag: ['@diet'] }, () => {
  test('week load error: "Couldn\'t load this week" with Retry, and Retry loads it', async ({ page, api, e2e }) => {
    const { banana } = await createSavedMeals(api);
    await api.addPlannedFromSaved(banana, OFFSET.fri);
    // The week is one request, which stops at its first query on `days`: one hit per attempt.
    await e2e.fault({ table: 'days', op: 'query', times: ATTEMPTS });
    let failures = 0;
    page.on('response', (r) => {
      if (dayLoad(r) && r.status() === 500) failures++;
    });
    await page.goto('/diet/edit-planned');
    // Keep skipping the backoff until all 3 attempts failed.
    await expect
      .poll(async () => {
        await page.clock.runFor(5_000);
        return failures;
      })
      .toBe(ATTEMPTS);

    const alert = page.getByRole('alert').filter({ hasText: "Couldn't load this week" });
    await expect(alert).toBeVisible();
    await expect(page.getByRole('heading', { level: 3 })).toHaveCount(0);
    await alert.getByRole('button', { name: 'Retry' }).click();
    await expect(alert).toHaveCount(0);
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toBeVisible();
    await expectEmpty(page, 'Sat 17');
  });

  test('write failure: the chip rolls back with a Retry toast, and Retry saves it', async ({ page, api, e2e, isMobile }) => {
    await createSavedMeals(api);
    await page.goto('/diet/edit-planned');
    await expectEmpty(page, 'Fri 16');

    // Add-from-saved retries once by itself (client_id makes a replay safe), so two failures surface it.
    await e2e.fault({ table: 'planned_meals', op: 'create', times: 2 });
    const failedAdd = () =>
      page.waitForResponse((r) => r.request().method() === 'POST' && r.url().includes('/planned/from-saved') && r.status() === 500);
    const first = failedAdd();
    if (isMobile) {
      await dayCard(page, 'Fri 16').getByRole('button', { name: 'Add meals to Fri 16' }).click();
      const sheet = page.getByRole('dialog', { name: 'Add to Fri 16' });
      await railMeal(sheet, 'Banana').click();
      await sheet.getByRole('button', { name: 'Done' }).click();
    } else {
      await railMeal(page, 'Banana').click();
      await dayCard(page, 'Fri 16').getByRole('button', { name: 'Add Banana to Fri 16' }).click();
    }
    await first;
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toBeVisible(); // optimistic: held by the retry backoff
    const second = failedAdd();
    await page.clock.runFor(5_000);
    await second;

    const retry = page.getByRole('button', { name: 'Retry' });
    await expect(retry).toBeVisible();
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toHaveCount(0); // rolled back
    await expectEmpty(page, 'Fri 16');
    expect(await api.plannedMeals(OFFSET.fri)).toEqual([]);

    const saved = waitForApi(page, 'POST /diet/meals/planned/from-saved');
    await retry.click();
    await saved;
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toBeVisible();
    await page.reload();
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Banana']); // once: no duplicate from the retries
  });

  test('meals still saving can be reordered and removed; both go out behind the adds', async ({ page, api, e2e, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    const { oats } = await createSavedMeals(api);
    await api.addPlannedFromSaved(oats, OFFSET.fri);
    await page.goto('/diet/edit-planned');
    await expect(plannedChip(page, 'Fri 16', 'Oats bowl')).toBeVisible();

    const gate = await e2e.hold(ADD);
    await railMeal(page, 'Banana').click();
    await railMeal(page, 'Chicken and rice').click({ modifiers: ['ControlOrMeta'] });
    await dayCard(page, 'Fri 16').getByRole('button', { name: 'Add 2 meals to Fri 16' }).click();
    await gate.arrived();
    await page.keyboard.press('Escape');

    const peekAction = async (meal: string, name: string) => {
      await plannedChip(page, 'Fri 16', meal).click();
      await page.getByRole('dialog').getByRole('button', { name, exact: true }).click();
    };
    await peekAction('Chicken and rice', 'Earlier');
    await expect(dayCard(page, 'Fri 16').getByRole('button', { name: /^2\. Chicken and rice/ })).toBeVisible();
    await peekAction('Oats bowl', 'Later');
    await expect(dayCard(page, 'Fri 16').getByRole('button', { name: /^1\. Chicken and rice/ })).toBeVisible();
    await peekAction('Banana', 'Remove');
    await expect(plannedChip(page, 'Fri 16', 'Banana')).toHaveCount(0);
    await expect(page.getByText('Removed Banana from Fri 16').first()).toBeVisible(); // the toast; it is also read out
    await expect(page.getByRole('button', { name: 'Undo' })).toHaveCount(0); // it restores by id, which Banana doesn't have yet

    const removed = waitForApi(page, 'DELETE /diet/meals/planned');
    await gate.release();
    await removed;
    await page.reload();
    await expect(plannedChip(page, 'Fri 16', 'Chicken and rice')).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Chicken and rice', 'Oats bowl']);
  });
});
