import type { Page } from '@playwright/test';
import { expect, expectAnnounced, test, waitForApi } from '../../fixtures';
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
  test.describe('late evening in Toronto (already the next day in UTC)', () => {
    // 22:30 EST is 03:30 UTC on Jan 16: a UTC slip would save to the wrong day.
    test.use({ now: new Date('2026-01-15T22:30:00-05:00') });

    test('save yesterday, then today: each lands on its own day, and overwriting asks first', async ({ page, api, e2e, db }) => {
      await api.saveWeight('2026-01-10', 180); // the slider starts at the latest log
      await page.goto('/gym/weight?offset=1');
      await expect(page.getByLabel('Date')).toHaveValue('2026-01-14');
      await expect(weightSlider(page)).toHaveValue('180');
      const yesterday = waitForApi(page, SAVE);
      await saveButton(page).click(); // no log for that day yet: no overwrite prompt
      await expect(page.getByRole('button', { name: 'Saved', exact: true })).toBeVisible();
      await expectAnnounced(page, 'Weight saved');
      await yesterday;

      await page.goto('/gym/weight');
      await expect(page.getByLabel('Date')).toHaveValue('2026-01-15');
      await expect(weightSlider(page)).toHaveValue('180');
      await pickWeight(page, '180.5');
      const today = waitForApi(page, SAVE);
      await saveButton(page).click();
      await today;

      // Save waits for the logs: without them it couldn't know there is something to overwrite.
      await page.goto('about:blank'); // so the hold can't catch the refetch after the save
      const logs = await e2e.hold('GET /tracking/weight');
      await page.goto('/gym/weight');
      await logs.arrived();
      await expect(saveButton(page)).toBeDisabled();
      await logs.release();
      await expect(weightSlider(page)).toHaveValue('180.5');
      expect(await overwritePrompt(page)).toContain('You already logged 180.5 lbs for Thursday January 15th, 2026');

      const { rows } = await db.query(`SELECT date::text AS day, weight_lbs::float AS w FROM body_weight_logs ORDER BY date`);
      expect(rows).toEqual([
        { day: '2026-01-10', w: 180 },
        { day: '2026-01-14', w: 180 },
        { day: '2026-01-15', w: 180.5 },
      ]);
    });
  });

  test('time range: a wider one asks only for the days it misses, a loaded one asks for nothing', async ({ page, api }) => {
    await api.saveWeight('2025-06-01', 190);
    await api.saveWeight('2026-01-15', 180);
    const asked: string[] = [];
    page.on('request', (r) => {
      const url = new URL(r.url());
      if (r.method() === 'GET' && url.pathname === '/api/tracking/weight') asked.push(`${url.searchParams.get('from')}..${url.searchParams.get('to')}`);
    });
    const pick = (name: string) => page.getByRole('button', { name, exact: true }).click();
    const chart = (text: string) => page.getByRole('img', { name: text });

    await page.goto('/gym/weight');
    await expect(chart('Body weight in lbs: Jan 15 180')).toBeVisible();
    expect(asked).toEqual(['2025-10-17..2026-01-15']);

    await pick('1 yr');
    await expect(chart('Body weight in lbs: Jun 1 190, Jan 15 180')).toBeVisible();
    await pick('1 mo');
    await expect(chart('Body weight in lbs: Jan 15 180')).toBeVisible();
    await pick('1 yr');
    await expect(chart('Body weight in lbs: Jun 1 190, Jan 15 180')).toBeVisible();
    expect(asked).toEqual(['2025-10-17..2026-01-15', '2025-01-16..2025-10-16']);
  });

  test('custom time range: two dates, no data outside the logs, and Save still knows today', async ({ page, api }) => {
    await api.saveWeight('2026-01-03', 190);
    await api.saveWeight('2026-01-08', 185);
    await api.saveWeight('2026-01-12', 180);
    await page.goto('/gym/weight');
    const canvas = page.locator('canvas');
    /** Whether the chart changes over the next 20 frames, after pressing `press` if given. */
    const moves = (press?: string) =>
      canvas.evaluate(async (el: HTMLCanvasElement, name) => {
        const before = el.toDataURL();
        if (name) [...document.querySelectorAll('button')].find((b) => b.textContent === name)!.click();
        for (let i = 0; i < 20; i++) {
          await new Promise(requestAnimationFrame);
          if (el.toDataURL() !== before) return true;
        }
        return false;
      }, press);
    await expect.poll(() => moves()).toBe(false); // it has drawn itself in
    expect(await moves('Custom'), 'Custom starts from the same days, so the chart stays still').toBe(false);
    await page.getByLabel('From').fill('2026-01-01');
    await page.getByLabel('To', { exact: true }).fill('2026-01-09');
    await expect(page.getByRole('img', { name: 'Body weight in lbs: Jan 3 190, Jan 8 185' })).toBeVisible();
    await expect(weightSlider(page)).toHaveValue('180');
    await expect(saveButton(page)).toBeEnabled();

    await page.getByLabel('From').fill('2025-01-01');
    await page.getByLabel('To', { exact: true }).fill('2025-02-01');
    await expect(page.getByText('No weight logged in this time range.')).toBeVisible();

    await page.getByRole('button', { name: '3 mo', exact: true }).click();
    await expect(page.getByRole('img', { name: 'Body weight in lbs: Jan 3 190, Jan 8 185, Jan 12 180' })).toBeVisible();
  });

  test('import: pasted Renpho rows are created and updated, show on their day, and are deleted with their metrics', async ({ page, api, db }) => {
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

    await page.goto('/gym/weight?offset=1');
    await expect(page.getByLabel('Date')).toHaveValue('2026-01-14');
    await expect(weightSlider(page)).toHaveValue('181.6');
    const bodyFat = page.getByText('17.9%', { exact: true });
    await expect(bodyFat).toBeVisible();

    const confirm = page.getByRole('dialog');
    await deleteButton(page).click();
    await expect(confirm).toContainText(
      'This deletes 181.6 lbs for Wednesday January 14th, 2026 and the body metrics imported with it.',
    );
    const deleted = waitForApi(page, DELETE);
    await confirm.getByRole('button', { name: 'Delete' }).click();
    await deleted;
    await page.reload();
    await expect(weightSlider(page)).toHaveValue('182'); // falls back to the latest log
    await expect(bodyFat).toHaveCount(0);
    await expect(deleteButton(page)).toHaveCount(0);
    expect((await db.query(`SELECT count(*)::int AS n FROM body_weight_logs`)).rows[0].n).toBe(2);
  });

  test('delete a manual entry, then Undo: the same day and weight come back, without a prompt', async ({ page, api, db }) => {
    await api.saveWeight('2026-01-10', 175);
    await api.saveWeight('2026-01-15', 180.5);
    const logs = async () =>
      (await db.query(`SELECT date::text AS day, weight_lbs::float AS w FROM body_weight_logs ORDER BY date`)).rows;
    const before = await logs();
    await page.goto('/gym/weight');
    await expect(weightSlider(page)).toHaveValue('180.5');

    const deleted = waitForApi(page, DELETE);
    await deleteButton(page).click();
    await deleted;
    await expect(weightSlider(page)).toHaveValue('175'); // falls back to the latest log
    await expect(deleteButton(page)).toHaveCount(0);

    const restored = waitForApi(page, SAVE);
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(weightSlider(page)).toHaveValue('180.5');
    await expect(deleteButton(page)).toBeVisible();
    expect(await logs()).toEqual(before);
  });

  test.describe('import errors', () => {
    test.use({ allowedErrors: [/status of 400/] });

    // The dialog toasts the error itself, so the global MutationCache toast must stay quiet
    // (`useImportWeightCsv` has `meta.handled`).
    test('a CSV without a weight column is rejected with one message, and the dialog keeps the text', async ({ page, db }) => {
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
      await expect(dialog.getByRole('textbox')).toHaveValue('Date,Steps\n2026.01.14,8000');
      const { rows } = await db.query(`SELECT count(*)::int AS n FROM body_weight_logs`);
      expect(rows[0].n).toBe(0);
    });
  });
});
