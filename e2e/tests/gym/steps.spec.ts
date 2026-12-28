import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';

// /gym/steps has no history list (a 14-day canvas bar chart). What the page shows for a saved day is the
// prefilled input and the overwrite prompt ("You already logged 8,420 steps for …"), so persistence is
// asserted through those, plus the DB for "exactly one row".
const SAVE = 'POST /tracking/steps';
const TODAY_LABEL = 'Thursday January 15th, 2026';

const stepsInput = (page: Page) => page.getByLabel('Steps', { exact: true });
const saveButton = (page: Page) => page.getByRole('button', { name: 'Save', exact: true });

test.describe('gym steps', { tag: ['@gym'] }, () => {
  test('save, then save again for the same day: overwrite prompt, exactly one row', async ({ page, db }) => {
    await page.goto('/gym/steps');
    await expect(page.getByLabel('Date')).toHaveValue('2026-01-15');
    await stepsInput(page).fill('8420');
    const first = waitForApi(page, SAVE);
    await saveButton(page).click();
    await first;
    await expect(stepsInput(page)).toHaveValue('8420');

    await page.reload();
    await expect(stepsInput(page)).toHaveValue('8420');
    await stepsInput(page).fill('9 000'); // spaces are stripped
    await saveButton(page).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText(`You already logged 8,420 steps for ${TODAY_LABEL}`);
    const second = waitForApi(page, SAVE);
    await dialog.getByRole('button', { name: 'Overwrite' }).click();
    await second;
    await expect(stepsInput(page)).toHaveValue('9000');

    await page.reload();
    await expect(stepsInput(page)).toHaveValue('9000');
    await stepsInput(page).fill('1');
    await saveButton(page).click();
    await expect(dialog).toContainText(`You already logged 9,000 steps for ${TODAY_LABEL}`);
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toHaveCount(0);

    const { rows } = await db.query(
      `SELECT date::text AS day, steps::int AS steps FROM step_logs`,
    );
    expect(rows).toEqual([{ day: '2026-01-15', steps: 9000 }]);
  });

  test('cancelling the overwrite keeps the saved value', async ({ page, db }) => {
    await page.goto('/gym/steps');
    await stepsInput(page).fill('5000');
    const saved = waitForApi(page, SAVE);
    await saveButton(page).click();
    await saved;
    await stepsInput(page).fill('7000');
    await saveButton(page).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText('You already logged 5,000 steps');
    await dialog.getByRole('button', { name: 'Cancel' }).click();

    await page.reload();
    await stepsInput(page).fill('1');
    await saveButton(page).click();
    await expect(dialog).toContainText('You already logged 5,000 steps');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    const { rows } = await db.query(`SELECT steps::int AS steps FROM step_logs`);
    expect(rows).toEqual([{ steps: 5000 }]);
  });

  test('Save is disabled until the logs load, so it cannot skip the overwrite prompt', async ({ page, api, e2e }) => {
    await api.post('/tracking/steps', { date: '2026-01-15', steps: 5000 });
    const logs = await e2e.hold('GET /tracking/steps');
    await page.goto('/gym/steps');
    await logs.arrived();
    await stepsInput(page).fill('7000');
    await expect(saveButton(page)).toBeDisabled();

    await logs.release();
    await saveButton(page).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText('You already logged 5,000 steps');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(stepsInput(page)).toHaveValue('7000');
  });

  test('picking a day shows its saved count, or nothing', async ({ page, api }) => {
    await api.post('/tracking/steps', { date: '2026-01-15', steps: 5000 });
    await api.post('/tracking/steps', { date: '2026-01-13', steps: 7200 });
    await page.goto('/gym/steps');
    await expect(stepsInput(page)).toHaveValue('5000');
    await page.getByLabel('Date').fill('2026-01-14');
    await expect(stepsInput(page)).toHaveValue(''); // no log: no other day's count
    await page.getByLabel('Date').fill('2026-01-13');
    await expect(stepsInput(page)).toHaveValue('7200');
  });

  test('a refetch updates an untouched count but keeps a typed one', async ({ page, api }) => {
    const refetch = async (steps: number) => {
      await api.post('/tracking/steps', { date: '2026-01-15', steps }); // logged on another device
      const refetched = waitForApi(page, 'GET /tracking/steps');
      await page.clock.runFor(2 * 60_000); // past the stale time, so focus refetches
      await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange', { bubbles: true })));
      await refetched;
    };
    await api.post('/tracking/steps', { date: '2026-01-15', steps: 5000 });
    await page.goto('/gym/steps');
    await expect(stepsInput(page)).toHaveValue('5000');
    await refetch(6000);
    await expect(stepsInput(page)).toHaveValue('6000');

    await stepsInput(page).fill('7000');
    await refetch(6500);
    await saveButton(page).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText('You already logged 6,500 steps'); // the refetch did land
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(stepsInput(page)).toHaveValue('7000');
  });

  test.describe('save fails', () => {
    test.use({ allowedErrors: [/status of 500/] });

    test('the field goes back to the saved count, and Retry saves the new one', async ({ page, api, e2e }) => {
      await api.post('/tracking/steps', { date: '2026-01-15', steps: 5000 });
      await page.goto('/gym/steps');
      await expect(stepsInput(page)).toHaveValue('5000');
      await e2e.fault({ table: 'step_logs', op: 'update', times: 1 });
      await stepsInput(page).fill('7000');
      await saveButton(page).click();
      await page.getByRole('dialog').getByRole('button', { name: 'Overwrite' }).click();
      const retry = page.getByRole('button', { name: 'Retry' });
      await expect(retry).toBeVisible();
      await expect(stepsInput(page)).toHaveValue('5000');
      const saved = waitForApi(page, SAVE);
      await retry.click();
      await saved;
      await expect(stepsInput(page)).toHaveValue('7000');
    });
  });

  test('an invalid count is refused without a request', async ({ page, db }) => {
    await page.goto('/gym/steps');
    await stepsInput(page).fill('lots');
    await saveButton(page).click();
    await expect(page.getByText('Enter a valid step count', { exact: true })).toBeVisible();
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM step_logs`);
    expect(rows[0].n).toBe(0);
  });
});
