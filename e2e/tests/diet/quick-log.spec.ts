import type { Page } from '@playwright/test';
import { expect, test, waitForApi, waitForApiCount } from '../../fixtures';
import { dayRow } from './logmeal-helpers';

// Diet golden paths through Quick log (a single typed-in meal row): log, edit, delete, each verified
// after a reload. Quick log is optimistic (row appears before the request), so every write awaits its
// response before the reload.

const LOG = 'POST /diet/meals/quick-log';
const DELETE = 'DELETE /diet/meals/meal/logged';

async function quickLog(page: Page, name: string, calories: number, protein = 0) {
  await page.getByRole('button', { name: 'Quick log', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Name').fill(name);
  await dialog.getByLabel('Calories').fill(String(calories));
  await dialog.getByLabel('Protein (g)').fill(String(protein));
  await dialog.getByRole('button', { name: 'Log meal' }).click();
}

const logged = (page: Page, name: string) => dayRow(page, name);

test.describe('diet: quick log', { tag: ['@diet'] }, () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/diet');
    await expect(page.getByText('Nothing planned', { exact: true })).toBeVisible();
  });

  test('log, edit and delete a meal: each survives a reload, and the other meal stays', { tag: '@smoke' }, async ({ page, api }) => {
    let saved = waitForApi(page, LOG);
    await quickLog(page, 'Burger', 800, 40);
    await expect(logged(page, 'Burger')).toBeVisible();
    await saved;
    await api.quickLog({ name: 'Yogurt', calories: 100 });
    await page.reload();
    await expect(logged(page, 'Yogurt')).toBeVisible();

    await logged(page, 'Burger').click();
    await page.getByRole('button', { name: 'Edit', exact: true }).click();
    const dialog = page.getByRole('dialog');
    await dialog.getByLabel('Name').fill('Salad');
    await dialog.getByLabel('Calories').fill('300');
    saved = waitForApi(page, LOG);
    await dialog.getByRole('button', { name: 'Save changes' }).click();
    await expect(logged(page, 'Salad')).toBeVisible();
    await saved;
    await page.reload();
    await expect(logged(page, 'Salad')).toBeVisible();
    const names = async () => (await api.dietDay()).day.loggedMeals.map((l) => l.meal.name).sort();
    expect(await names()).toEqual(['Salad', 'Yogurt']);

    const deleted = waitForApi(page, DELETE);
    await logged(page, 'Salad').click();
    await page.getByRole('button', { name: 'Unlog', exact: true }).click();
    await expect(logged(page, 'Salad')).toHaveCount(0);
    await deleted;
    await page.reload();
    await expect(logged(page, 'Yogurt')).toBeVisible();
    expect(await names()).toEqual(['Yogurt']);
  });

  test('edit a meal still saving, twice: only the last edit is kept', async ({ page, api, e2e }) => {
    const gate = await e2e.hold(LOG);
    await quickLog(page, 'Burger', 800);
    await gate.arrived();
    const edit = async (from: string, to: string) => {
      const editButton = page.getByRole('button', { name: 'Edit', exact: true });
      await logged(page, from).click();
      await editButton.click();
      const dialog = page.getByRole('dialog');
      await dialog.getByLabel('Name').fill(to);
      await dialog.getByRole('button', { name: 'Save changes' }).click();
      await expect(logged(page, to)).toBeVisible();
      await expect(logged(page, from)).toHaveCount(0);
    };
    await edit('Burger', 'Salad');
    await edit('Salad', 'Soup');

    const saved = waitForApiCount(page, LOG, 3);
    await gate.release();
    await saved;
    await page.reload();
    await expect(logged(page, 'Soup')).toBeVisible();
    const { day } = await api.dietDay();
    expect(day.loggedMeals.map((l) => l.meal?.name)).toEqual(['Soup']);
  });
});
