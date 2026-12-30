import type { Page } from '@playwright/test';
import { expect, expectAnnounced, feedbackGone, test, waitForApi } from '../../fixtures';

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

/** What an older build left in this browser, before the server stored the goal and unit. */
async function savedOnDevice(page: Page, prefs: { goalOz: number; displayUnit: 'oz' | 'ml' }) {
  await page.evaluate((v) => localStorage.setItem('simple-track-water-prefs', JSON.stringify(v)), prefs);
}

test.describe('diet water sizes & goal', { tag: ['@diet'] }, () => {
  test('sizes: add the first from /diet, edit and delete; the quick-add buttons follow', async ({ page, api }) => {
    await page.goto('/diet');
    await page.getByRole('button', { name: 'Add drink sizes' }).click();
    await expect(page).toHaveURL(/\/diet\/water-presets/);
    await expect(page.getByText('No sizes yet')).toBeVisible();
    await page.getByLabel('Label').fill('Large bottle');
    await page.getByLabel('Amount').fill('0');
    await page.getByRole('button', { name: 'Add size' }).click();
    await expect(page.getByText('Enter a valid amount', { exact: true })).toBeVisible();
    await expect(page.getByText('No sizes yet')).toBeVisible();
    expect(await api.drinkSizes()).toEqual([]);
    await feedbackGone(page);
    await expect(page.getByLabel('Label')).toHaveValue('Large bottle');
    await page.getByLabel('Amount').fill('24');
    const added = waitForApi(page, CREATE);
    await page.getByRole('button', { name: 'Add size' }).click();
    await added;
    await expectAnnounced(page, 'Large bottle added');
    await expect(row(page, 'Large bottle')).toContainText('24 oz');
    await expect(page.getByLabel('Label')).toHaveValue(''); // the form clears for the next size
    await api.createDrinkSize('Cup', 8);

    await page.reload();
    const form = editForm(page);
    await row(page, 'Large bottle').getByRole('button', { name: 'Edit size' }).click();
    await form.getByLabel('Label').fill('Throwaway');
    await form.getByRole('button', { name: 'Cancel' }).click();
    await expect(row(page, 'Large bottle')).toContainText('24 oz');
    await row(page, 'Large bottle').getByRole('button', { name: 'Edit size' }).click();
    await expect(form.getByLabel('Label')).toHaveValue('Large bottle');
    await expect(form.getByLabel('Amount')).toHaveValue('24');
    await form.getByLabel('Label').fill('Huge bottle');
    await form.getByLabel('Amount').fill('32');
    const updated = waitForApi(page, UPDATE);
    await form.getByRole('button', { name: 'Save', exact: true }).click();
    await updated;
    await expectAnnounced(page, 'Huge bottle saved');
    const sizes = (await api.drinkSizes()).map((s) => [s.name, s.amount_oz]).sort();
    expect(sizes).toEqual([['Cup', 8], ['Huge bottle', 32]]);
    await page.goto('/diet');
    await expect(presetButton(page, 'Huge bottle', '32 oz')).toBeVisible();
    await expect(presetButton(page, 'Cup', '8 oz')).toBeVisible();

    await openPage(page);
    const confirm = page.getByRole('dialog', { name: 'Delete drink size?' });
    await row(page, 'Huge bottle').getByRole('button', { name: 'Delete size' }).click();
    await confirm.getByRole('button', { name: 'Cancel' }).click();
    await expect(confirm).toBeHidden();
    await expect(row(page, 'Huge bottle')).toBeVisible();
    await row(page, 'Huge bottle').getByRole('button', { name: 'Delete size' }).click();
    const deleted = waitForApi(page, DELETE);
    await confirm.getByRole('button', { name: 'Delete' }).click();
    await deleted;
    await expect(row(page, 'Huge bottle')).toHaveCount(0);
    expect((await api.drinkSizes()).map((s) => s.name)).toEqual(['Cup']);
    await page.goto('/diet');
    await expect(presetButton(page, 'Cup', '8 oz')).toBeVisible();
    await expect(presetButton(page, 'Huge bottle', '32 oz')).toHaveCount(0);
  });

  test('goal and unit: saved, shown in ml here and on /diet, with amounts kept in oz underneath', async ({ page, api }) => {
    await api.createDrinkSize('Cup', 8);
    await openPage(page);
    await expect(row(page, 'Cup')).toContainText('8 oz');
    await expect(goal(page)).toHaveValue('64'); // default

    const unitSaved = waitForApi(page, SAVE_SETTINGS);
    await unit(page).selectOption('ml');
    await expect(row(page, 'Cup')).toContainText('236.6 ml');
    await expect(goal(page)).toHaveValue('1892.7');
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
    expect((await api.drinkSizes())[0].amount_oz).toBe(8);

    const settings = await api.waterSettings();
    await goal(page).fill('0');
    await page.getByRole('button', { name: 'Save goal' }).click();
    await expect(page.getByText('Enter a positive goal', { exact: true })).toBeVisible();
    await expect(goal(page)).toHaveValue('2000');
    expect(await api.waterSettings()).toEqual(settings);

    await page.goto('/diet');
    await expect(page.getByText('0 / 2000 ml')).toBeVisible();
    await expect(presetButton(page, 'Cup', '236.6 ml')).toBeVisible();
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
});
