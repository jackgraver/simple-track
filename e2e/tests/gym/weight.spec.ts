import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { pickSliderValue } from './logger';

// /gym/weight has no list: the history is a canvas chart. What the page shows is the slider's
// value (prefilled with the selected day's log, else the latest one), the metrics card for the selected
// day (only from an import), and the overwrite prompt, which quotes the saved value. Specs assert those.
// The overwrite prompt's optimistic path is in tests/optimistic/instant-state.spec.ts.
const SAVE = 'POST /tracking/weight';
const DELETE = 'DELETE /tracking/weight/:date';
const IMPORT = 'POST /tracking/weight/import';

const weightSlider = (page: Page) => page.getByRole('slider', { name: 'Weight (lbs)' });
const saveButton = (page: Page) => page.getByRole('button', { name: 'Save', exact: true });
const deleteButton = (page: Page) => page.getByRole('main').getByRole('button', { name: 'Delete', exact: true });

const pickWeight = (page: Page, value: string) => pickSliderValue(page, page.getByRole('main'), value);

/** Open the overwrite prompt and return its text, then cancel it (nothing is written). */
async function overwritePrompt(page: Page) {
  await saveButton(page).click();
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  const text = await dialog.innerText();
  await dialog.getByRole('button', { name: 'Cancel' }).click();
  await expect(dialog).toHaveCount(0);
  return text;
}

test.describe('gym weight', { tag: ['@gym'] }, () => {
  test("save today's weight: the slider shows it after a reload, one row in the DB", async ({ page, api, db }) => {
    await api.saveWeight('2026-01-10', 180); // the slider starts at the latest log
    await page.goto('/gym/weight');
    await expect(page.getByLabel('Date')).toHaveValue('2026-01-15');
    await expect(weightSlider(page)).toHaveValue('180');

    await pickWeight(page, '180.5');
    const saved = waitForApi(page, SAVE);
    await saveButton(page).click(); // no log for today yet: no overwrite prompt
    await expect(page.getByText('Saved', { exact: true })).toBeVisible();
    await saved;

    await page.reload();
    await expect(weightSlider(page)).toHaveValue('180.5'); // today's log, not the Jan 10 one
    expect(await overwritePrompt(page)).toContain('You already logged 180.5 lbs for Thursday January 15th, 2026');
    const { rows } = await db.query(
      `SELECT date::text AS day, weight_lbs::float AS w
       FROM body_weight_logs WHERE deleted_at IS NULL ORDER BY date`,
    );
    expect(rows).toEqual([
      { day: '2026-01-10', w: 180 },
      { day: '2026-01-15', w: 180.5 },
    ]);
  });

  test('Save is disabled until the logs load, so it cannot skip the overwrite prompt', async ({ page, api, e2e }) => {
    await api.saveWeight('2026-01-15', 180);
    const logs = await e2e.hold('GET /tracking/weight');
    await page.goto('/gym/weight');
    await logs.arrived();
    await expect(saveButton(page)).toBeDisabled();

    await logs.release();
    await expect(saveButton(page)).toBeEnabled();
    await expect(weightSlider(page)).toHaveValue('180');
    expect(await overwritePrompt(page)).toContain('You already logged 180 lbs');
  });

  test('import: pasted Renpho rows are created and updated, and show on their day', async ({ page, api, db }) => {
    await api.saveWeight('2026-01-13', 170); // the import overwrites this day
    const csv = [
      'Date,Time,Weight(lb),Body Fat Percentage(%),BMI',
      '2026.01.12,07:01:00,182.4,18.1,24.7',
      '2026.01.13,07:02:00,182.0,18.0,24.6',
      '2026.01.14,07:03:00,181.6,17.9,24.5',
    ].join('\n');

    await page.goto('/gym/weight');
    await page.getByRole('button', { name: 'Import' }).click();
    const dialog = page.getByRole('dialog', { name: 'Import from Renpho' });
    await dialog.getByRole('textbox').fill(csv);
    const imported = waitForApi(page, IMPORT);
    await dialog.getByRole('button', { name: 'Import', exact: true }).click();
    await imported;
    await expect(page.getByText('Imported 2 new, 1 updated', { exact: true })).toBeVisible();
    await expect(dialog).toHaveCount(0);

    const { rows } = await db.query(
      `SELECT date::text AS day, weight_lbs::float AS w, body_fat_pct::float AS bf
       FROM body_weight_logs WHERE deleted_at IS NULL ORDER BY date`,
    );
    expect(rows).toEqual([
      { day: '2026-01-12', w: 182.4, bf: 18.1 },
      { day: '2026-01-13', w: 182, bf: 18 },
      { day: '2026-01-14', w: 181.6, bf: 17.9 },
    ]);

    // Yesterday (offset=1) shows its imported weight and metrics; today falls back to the latest.
    await page.goto('/gym/weight?offset=1');
    await expect(page.getByLabel('Date')).toHaveValue('2026-01-14');
    await expect(weightSlider(page)).toHaveValue('181.6');
    await expect(page.getByText('Body fat', { exact: true })).toBeVisible();
    await expect(page.getByText('17.9%', { exact: true })).toBeVisible();
    await page.goto('/gym/weight?offset=2');
    await expect(weightSlider(page)).toHaveValue('182'); // the overwritten day carries the import's value
    await expect(page.getByText('18%', { exact: true })).toBeVisible();
  });

  test('delete a day: confirmed, gone after a reload, and the day can be logged again', async ({ page, api, db }) => {
    await api.saveWeight('2026-01-10', 180);
    await api.saveWeight('2026-01-15', 181);
    const days = async () => (await db.query(`SELECT date::text AS day FROM body_weight_logs ORDER BY date`)).rows.map((r) => r.day);
    await page.goto('/gym/weight');
    await expect(weightSlider(page)).toHaveValue('181');

    const dialog = page.getByRole('dialog');
    await deleteButton(page).click();
    await expect(dialog).toContainText('This deletes 181 lbs for Thursday January 15th, 2026.');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toHaveCount(0);
    expect(await days()).toEqual(['2026-01-10', '2026-01-15']);

    await deleteButton(page).click();
    const deleted = waitForApi(page, DELETE);
    await dialog.getByRole('button', { name: 'Delete' }).click();
    await expect(deleteButton(page)).toHaveCount(0);
    await expect(weightSlider(page)).toHaveValue('180'); // the latest log left
    await deleted;
    expect(await days()).toEqual(['2026-01-10']);

    await page.reload();
    await expect(weightSlider(page)).toHaveValue('180');
    await expect(deleteButton(page)).toHaveCount(0);
    const saved = waitForApi(page, SAVE);
    await saveButton(page).click(); // no overwrite prompt: the day is free
    await saved;
    await expect(deleteButton(page)).toBeVisible();
    expect(await days()).toEqual(['2026-01-10', '2026-01-15']);
  });

  test('deleting an imported day says its metrics go too; with no log left Save asks for a weight', async ({ page, api }) => {
    await api.post('/tracking/weight/import', { csv: 'Date,Weight(lb),Body Fat Percentage(%)\n2026.01.15,181.6,17.9' });
    await page.goto('/gym/weight');
    await expect(page.getByText('17.9%', { exact: true })).toBeVisible();
    await deleteButton(page).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText('and the body metrics imported with it');
    const deleted = waitForApi(page, DELETE);
    await dialog.getByRole('button', { name: 'Delete' }).click();
    await deleted;
    await expect(page.getByText('17.9%', { exact: true })).toHaveCount(0);
    await expect(page.getByText('No history through this day yet.')).toBeVisible();
    await saveButton(page).click();
    await expect(page.getByText('Enter a valid weight (lbs)', { exact: true })).toBeVisible();
  });

  test.describe('delete fails', () => {
    test.use({ allowedErrors: [/status of 500/] });

    test('the day comes back with a Retry that deletes it', async ({ page, api, e2e }) => {
      await api.saveWeight('2026-01-15', 181);
      await page.goto('/gym/weight');
      await e2e.fault({ table: 'body_weight_logs', op: 'delete', times: 1 });
      await deleteButton(page).click();
      await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click();
      const retry = page.getByRole('button', { name: 'Retry' });
      await expect(retry).toBeVisible();
      await expect(deleteButton(page)).toBeVisible();
      await expect(weightSlider(page)).toHaveValue('181');

      const deleted = waitForApi(page, DELETE);
      await retry.click();
      await deleted;
      await expect(deleteButton(page)).toHaveCount(0);
    });
  });

  test.describe('import errors', () => {
    test.use({ allowedErrors: [/status of 400/] });

    test('a CSV without a weight column is rejected and the dialog keeps the text', async ({ page, db }) => {
      await page.goto('/gym/weight');
      await page.getByRole('button', { name: 'Import' }).click();
      const dialog = page.getByRole('dialog', { name: 'Import from Renpho' });
      await dialog.getByRole('textbox').fill('Date,Steps\n2026.01.14,8000');
      await dialog.getByRole('button', { name: 'Import', exact: true }).click();
      await expect(page.getByText('missing Weight(lb) column', { exact: true }).first()).toBeVisible();
      await expect(dialog.getByRole('textbox')).toHaveValue('Date,Steps\n2026.01.14,8000');
      const { rows } = await db.query(`SELECT count(*)::int AS n FROM body_weight_logs`);
      expect(rows[0].n).toBe(0);
    });

    // The dialog toasts the error itself, so the global MutationCache toast must stay quiet
    // (`useImportWeightCsv` has `meta.handled`).
    test('the import error is shown once', async ({ page }) => {
      await page.goto('/gym/weight');
      await page.getByRole('button', { name: 'Import' }).click();
      const dialog = page.getByRole('dialog', { name: 'Import from Renpho' });
      await dialog.getByRole('textbox').fill('Date,Steps\n2026.01.14,8000');
      const importButton = dialog.getByRole('button', { name: 'Import', exact: true });
      await importButton.click();
      const toastText = page.getByText('missing Weight(lb) column', { exact: true });
      await expect(toastText.first()).toBeVisible();
      // Both toasts (when buggy) are pushed before the button re-enables; count once it has.
      await expect(importButton).toBeEnabled();
      await expect(importButton).toHaveText('Import');
      await expect(toastText).toHaveCount(1);
    });
  });

  test.describe('late evening in Toronto (already the next day in UTC)', () => {
    // 22:30 EST is 03:30 UTC on Jan 16: a UTC slip would save "yesterday" as Jan 15.
    test.use({ now: new Date('2026-01-15T22:30:00-05:00') });

    test('past day (offset=1): the weight lands on Jan 14, Toronto time', async ({ page, api, db }) => {
      await api.saveWeight('2026-01-10', 180);
      await page.goto('/gym/weight?offset=1');
      await expect(page.getByLabel('Date')).toHaveValue('2026-01-14');
      await expect(weightSlider(page)).toHaveValue('180');
      const saved = waitForApi(page, SAVE);
      await saveButton(page).click();
      await saved;

      const { rows } = await db.query(
        `SELECT date::text AS at
         FROM body_weight_logs WHERE deleted_at IS NULL ORDER BY date`,
      );
      expect(rows.map((r) => r.at)).toEqual(['2026-01-10', '2026-01-14']);

      await page.reload();
      expect(await overwritePrompt(page)).toContain('You already logged 180 lbs for Wednesday January 14th, 2026');
      await page.goto('/gym/weight'); // today (Jan 15) has no log: Save goes straight through, no prompt
      await expect(page.getByLabel('Date')).toHaveValue('2026-01-15');
      const today = waitForApi(page, SAVE);
      await saveButton(page).click();
      await expect(page.getByRole('dialog')).toHaveCount(0);
      await today;
    });
  });
});
