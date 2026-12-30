import type { Page } from '@playwright/test';
import { expect, expectAnnounced, test, waitForApi } from '../../fixtures';

// /diet/water-presets ("Water sizes & goal"). Drink sizes and the daily goal are stored in oz; the
// display unit only changes how they are shown.

const CREATE = 'POST /tracking/water/presets';
const UPDATE = 'PUT /tracking/water/presets/:id';
const DELETE = 'DELETE /tracking/water/presets/:id';
const SAVE_SETTINGS = 'PUT /tracking/water/settings';
const IMPORT_SETTINGS = 'POST /tracking/water/settings/import';

async function openPage(page: Page) {
  await page.goto('/diet/water-presets');
  await expect(page.getByRole('heading', { name: 'Water sizes & goal' })).toBeVisible();
}

const goal = (page: Page) => page.getByRole('textbox', { name: 'Daily goal' });
const unit = (page: Page) => page.getByRole('combobox', { name: 'Unit' });
const row = (page: Page, name: string) => page.getByRole('listitem').filter({ hasText: name });
/** The open edit form (the list item that holds the Save button). */
const editForm = (page: Page) =>
  page.getByRole('listitem').filter({ has: page.getByRole('button', { name: 'Save', exact: true }) });
/** The preset's quick-add button on /diet. */
const presetButton = (page: Page, name: string, amount: string) =>
  page.getByRole('button', { name: `Log ${name}, ${amount} of water` });

/**
 * Read a toast, then dismiss it so the next assertion can't match a stale message. No `.first()`: a
 * second save toasts again within the same click, and the strict-mode match fails on the duplicate.
 */
async function expectToast(page: Page, message: string) {
  const toast = page.getByText(message, { exact: true });
  await expect(toast).toBeVisible();
  const dismiss = page.getByRole('button', { name: 'Dismiss' });
  // A toast can leave on its own while we click: retry the dismissal instead of waiting on a gone button.
  await expect(async () => {
    if (await dismiss.count()) await dismiss.first().click({ timeout: 1_000 });
    await expect(toast).toHaveCount(0, { timeout: 500 });
  }).toPass({ timeout: 10_000 });
}

test.describe('diet water sizes: add, edit, delete', { tag: ['@diet'] }, () => {
  test('add a size: persists, shows as a quick-add button on /diet', async ({ page, api }) => {
    await openPage(page);
    await expect(page.getByText('No sizes yet')).toBeVisible();
    await page.getByLabel('Label').fill('Large bottle');
    await page.getByLabel('Amount').fill('24');
    const saved = waitForApi(page, CREATE);
    await page.getByRole('button', { name: 'Add size' }).click();
    await saved;
    await expectAnnounced(page, 'Large bottle added');
    await expect(row(page, 'Large bottle')).toContainText('24 oz');
    await expect(page.getByLabel('Label')).toHaveValue(''); // the form clears for the next size

    await page.reload();
    await expect(row(page, 'Large bottle')).toContainText('24 oz');
    expect(await api.drinkSizes()).toMatchObject([{ name: 'Large bottle', amount_oz: 24 }]);

    await page.goto('/diet');
    await expect(presetButton(page, 'Large bottle', '24 oz')).toBeVisible();
  });

  test('edit a size: new name and amount persist and reach /diet; cancel changes nothing', async ({ page, api }) => {
    await api.createDrinkSize('Large bottle', 24);
    await api.createDrinkSize('Cup', 8);
    await openPage(page);

    // Cancel first: the edit form closes and the row is untouched.
    await row(page, 'Large bottle').getByRole('button', { name: 'Edit size' }).click();
    await editForm(page).getByLabel('Label').fill('Throwaway');
    await editForm(page).getByRole('button', { name: 'Cancel' }).click();
    await expect(row(page, 'Large bottle')).toContainText('24 oz');
    await expect(page.getByText('Throwaway')).toHaveCount(0);

    await row(page, 'Large bottle').getByRole('button', { name: 'Edit size' }).click();
    const form = editForm(page);
    await expect(form.getByLabel('Label')).toHaveValue('Large bottle');
    await expect(form.getByLabel('Amount')).toHaveValue('24');
    await form.getByLabel('Label').fill('Huge bottle');
    await form.getByLabel('Amount').fill('32');
    const saved = waitForApi(page, UPDATE);
    await form.getByRole('button', { name: 'Save', exact: true }).click();
    await saved;
    await expectAnnounced(page, 'Huge bottle saved');
    await expect(row(page, 'Huge bottle')).toContainText('32 oz');

    await page.reload();
    await expect(row(page, 'Huge bottle')).toContainText('32 oz');
    await expect(page.getByText('Large bottle')).toHaveCount(0);
    await expect(row(page, 'Cup')).toContainText('8 oz'); // the other size is untouched
    const sizes = (await api.drinkSizes()).map((s) => [s.name, s.amount_oz]);
    expect(sizes).toHaveLength(2);
    expect(sizes).toContainEqual(['Huge bottle', 32]);
    expect(sizes).toContainEqual(['Cup', 8]);

    await page.goto('/diet');
    await expect(presetButton(page, 'Huge bottle', '32 oz')).toBeVisible();
    await expect(presetButton(page, 'Large bottle', '24 oz')).toHaveCount(0);
  });

  test('delete a size: confirm removes it for good, the other size survives', async ({ page, api }) => {
    await api.createDrinkSize('Large bottle', 24);
    await api.createDrinkSize('Cup', 8);
    await openPage(page);

    // Cancel keeps it.
    await row(page, 'Large bottle').getByRole('button', { name: 'Delete size' }).click();
    const dialog = page.getByRole('dialog', { name: 'Delete drink size?' });
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toBeHidden();
    await expect(row(page, 'Large bottle')).toBeVisible();

    await row(page, 'Large bottle').getByRole('button', { name: 'Delete size' }).click();
    const deleted = waitForApi(page, DELETE);
    await dialog.getByRole('button', { name: 'Delete' }).click();
    await deleted;
    await expectToast(page, 'Deleted');
    await expect(row(page, 'Large bottle')).toHaveCount(0);

    await page.reload();
    await expect(row(page, 'Large bottle')).toHaveCount(0);
    await expect(row(page, 'Cup')).toContainText('8 oz');
    expect((await api.drinkSizes()).map((s) => s.name)).toEqual(['Cup']);

    await page.goto('/diet');
    await expect(presetButton(page, 'Cup', '8 oz')).toBeVisible();
    await expect(presetButton(page, 'Large bottle', '24 oz')).toHaveCount(0);
  });
});

test.describe('diet water sizes: validation', { tag: ['@diet'] }, () => {
  test('add: an empty name or a bad amount toasts and creates nothing', async ({ page, api }) => {
    await openPage(page);
    const add = page.getByRole('button', { name: 'Add size' });

    await page.getByLabel('Amount').fill('24');
    await add.click();
    await expectToast(page, 'Name is required');

    await page.getByLabel('Label').fill('Large bottle');
    for (const bad of ['', '0', '-5', 'abc']) {
      await page.getByLabel('Amount').fill(bad);
      await add.click();
      await expectToast(page, 'Enter a valid amount');
    }
    // The typed name is kept for the retry.
    await expect(page.getByLabel('Label')).toHaveValue('Large bottle');
    await expect(page.getByText('No sizes yet')).toBeVisible();
    expect(await api.drinkSizes()).toHaveLength(0);
  });

  test('edit: an empty name or a bad amount toasts, keeps the form open and changes nothing', async ({ page, api }) => {
    await api.createDrinkSize('Large bottle', 24);
    await openPage(page);
    await row(page, 'Large bottle').getByRole('button', { name: 'Edit size' }).click();
    const form = editForm(page);
    const save = form.getByRole('button', { name: 'Save', exact: true });

    await form.getByLabel('Label').fill('   ');
    await save.click();
    await expectToast(page, 'Name is required');

    await form.getByLabel('Label').fill('Huge bottle');
    await form.getByLabel('Amount').fill('0');
    await save.click();
    await expectToast(page, 'Enter a valid amount');
    await expect(form).toBeVisible();

    expect(await api.drinkSizes()).toMatchObject([{ name: 'Large bottle', amount_oz: 24 }]);
  });
});

/** What an older build left in this browser, before the server stored the goal and unit. */
async function savedOnDevice(page: Page, prefs: { goalOz: number; displayUnit: 'oz' | 'ml' }) {
  await page.evaluate((v) => localStorage.setItem('simple-track-water-prefs', JSON.stringify(v)), prefs);
}

test.describe('diet water goal and unit', { tag: ['@diet'] }, () => {
  test('daily goal in oz: saved to the account, kept after reload, shown on /diet', async ({ page, api }) => {
    await openPage(page);
    await expect(goal(page)).toHaveValue('64'); // default
    expect(await api.waterSettings()).toEqual({ goal_oz: null, display_unit: null }); // looking writes nothing
    await goal(page).fill('100');
    const saved = waitForApi(page, SAVE_SETTINGS);
    await page.getByRole('button', { name: 'Save goal' }).click();
    await expect(page.getByRole('button', { name: 'Goal saved' })).toBeVisible();
    await expectAnnounced(page, 'Goal saved');
    await saved;
    expect(await api.waterSettings()).toEqual({ goal_oz: 100, display_unit: null });

    await page.reload();
    await expect(goal(page)).toHaveValue('100');
    await page.goto('/diet');
    await expect(page.getByText('0 / 100 oz')).toBeVisible();
  });

  test('unit ml: goal and sizes are shown in ml after reload and on /diet (amounts stay oz underneath)', async ({ page, api }) => {
    await api.createDrinkSize('Cup', 8);
    await openPage(page);
    await expect(row(page, 'Cup')).toContainText('8 oz');

    const unitSaved = waitForApi(page, SAVE_SETTINGS);
    await unit(page).selectOption('ml');
    await expect(row(page, 'Cup')).toContainText('236.6 ml');
    await expect(goal(page)).toHaveValue('1892.7'); // the 64 oz default
    await unitSaved;
    await goal(page).fill('2000');
    const goalSaved = waitForApi(page, SAVE_SETTINGS);
    await page.getByRole('button', { name: 'Save goal' }).click();
    await expect(page.getByRole('button', { name: 'Goal saved' })).toBeVisible();
    await expectAnnounced(page, 'Goal saved');
    await goalSaved;

    await page.reload();
    await expect(unit(page)).toHaveValue('ml');
    await expect(goal(page)).toHaveValue('2000');
    await expect(row(page, 'Cup')).toContainText('236.6 ml');
    expect((await api.drinkSizes())[0].amount_oz).toBe(8); // the stored amount did not change

    await page.goto('/diet');
    await expect(page.getByText('0 / 2000 ml')).toBeVisible();
    await expect(presetButton(page, 'Cup', '236.6 ml')).toBeVisible();
  });

  test('a bad goal toasts, keeps the saved goal and restores the field', async ({ page }) => {
    await openPage(page);
    for (const bad of ['0', '-3', 'abc', '']) {
      await goal(page).fill(bad);
      await page.getByRole('button', { name: 'Save goal' }).click();
      await expectToast(page, 'Enter a positive goal');
      await expect(goal(page)).toHaveValue('64');
    }
    await page.goto('/diet');
    await expect(page.getByText('0 / 64 oz')).toBeVisible();
  });

  test('a goal that fails to save goes back to the old one', async ({ page, api, e2e }) => {
    await api.saveWaterSettings({ goal_oz: 80 });
    await openPage(page);
    await expect(goal(page)).toHaveValue('80');
    const gate = await e2e.hold(SAVE_SETTINGS);
    await goal(page).fill('100');
    await page.getByRole('button', { name: 'Save goal' }).click();
    await gate.arrived();
    await expect(goal(page)).toHaveValue('100');
    await gate.fail({ table: 'water_settings', op: 'raw', times: 2 }); // the first try and its one automatic retry
    await expect(goal(page)).toHaveValue('80');
    expect((await api.waterSettings()).goal_oz).toBe(80);
  });

  test('the default goal never shows while the saved one loads', async ({ page, api, e2e }) => {
    await api.saveWaterSettings({ goal_oz: 100 });
    const gate = await e2e.hold('GET /tracking/water/settings');
    await page.goto('/diet');
    await gate.arrived();
    await expect(page.getByRole('heading', { name: 'Meals' })).toBeVisible();
    await expect(page.getByText(/ 64 oz/)).toHaveCount(0);
    await gate.release();
    await expect(page.getByText('0 / 100 oz')).toBeVisible();
  });

  test('values saved on the device are uploaded once, from any page', async ({ page, api }) => {
    await page.goto('/gym');
    // Signed in and rendered, so the reload is the load that uploads, not this one.
    await expect(page.getByRole('list', { name: 'Days this week' })).toBeVisible();
    await savedOnDevice(page, { goalOz: 100, displayUnit: 'ml' });
    const uploaded = waitForApi(page, IMPORT_SETTINGS);
    await page.reload();
    await uploaded;
    expect(await api.waterSettings()).toEqual({ goal_oz: 100, display_unit: 'ml' });
    await expect.poll(() => page.evaluate(() => localStorage.getItem('simple-track-water-prefs'))).toBeNull();
  });

  test("a device never overwrites the account's goal, and one on the defaults writes nothing", async ({ page, api }) => {
    let writes = 0;
    page.on('request', (r) => {
      if (r.method() !== 'GET' && r.url().includes('/tracking/water/settings')) writes++;
    });
    await page.goto('/gym');
    await savedOnDevice(page, { goalOz: 64, displayUnit: 'oz' });
    await page.goto('/diet');
    await expect(page.getByText('0 / 64 oz')).toBeVisible();
    expect(await api.waterSettings()).toEqual({ goal_oz: null, display_unit: null });

    await api.saveWaterSettings({ goal_oz: 80, display_unit: 'oz' });
    await savedOnDevice(page, { goalOz: 100, displayUnit: 'ml' });
    await page.reload();
    await expect(page.getByText('0 / 80 oz')).toBeVisible();
    expect(await api.waterSettings()).toEqual({ goal_oz: 80, display_unit: 'oz' });
    expect(writes).toBe(0);
  });
});
