import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';

// /gym/steps has no history list (a 14-day canvas bar chart). What the page shows for a saved day is the
// prefilled input and the overwrite prompt, so persistence is asserted through those, plus the DB.
const SAVE = 'POST /tracking/steps';
const TODAY_LABEL = 'Thursday January 15th, 2026';

const stepsInput = (page: Page) => page.getByLabel('Steps', { exact: true });
const saveButton = (page: Page) => page.getByRole('button', { name: 'Save', exact: true });

test.describe('gym steps', { tag: ['@gym'] }, () => {
  test('save, then overwrite: never without asking, exactly one row', async ({ page, e2e, db }) => {
    const savedSteps = async () => (await db.query(`SELECT date::text AS day, steps::int AS steps FROM step_logs`)).rows;
    await page.goto('/gym/steps');
    await expect(page.getByLabel('Date')).toHaveValue('2026-01-15');
    await stepsInput(page).fill('lots');
    await saveButton(page).click();
    await expect(page.getByText('Enter a valid step count', { exact: true })).toBeVisible();
    expect(await savedSteps()).toEqual([]);

    await stepsInput(page).fill('8420');
    const first = waitForApi(page, SAVE);
    await saveButton(page).click();
    await first;

    // Save waits for the logs: without them it couldn't know there is something to overwrite.
    await page.goto('about:blank'); // so the hold can't catch the refetch after the save
    const logs = await e2e.hold('GET /tracking/steps');
    await page.goto('/gym/steps');
    await logs.arrived();
    await stepsInput(page).fill('9 000'); // spaces are stripped
    await expect(saveButton(page)).toBeDisabled();
    await logs.release();

    const dialog = page.getByRole('dialog');
    await saveButton(page).click();
    await expect(dialog).toContainText(`You already logged 8,420 steps for ${TODAY_LABEL}`);
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(stepsInput(page)).toHaveValue('9 000');
    expect(await savedSteps()).toEqual([{ day: '2026-01-15', steps: 8420 }]);

    await saveButton(page).click();
    const second = waitForApi(page, SAVE);
    await dialog.getByRole('button', { name: 'Overwrite' }).click();
    await second;
    await page.reload();
    await expect(stepsInput(page)).toHaveValue('9000');
    expect(await savedSteps()).toEqual([{ day: '2026-01-15', steps: 9000 }]);
  });
});
