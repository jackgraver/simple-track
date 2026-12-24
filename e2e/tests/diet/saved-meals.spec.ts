import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { BOWL, planMeal } from './home-helpers';
import { dayRow } from './logmeal-helpers';
import { createSavedMeals, FOOD, OFFSET } from './plan-helpers';

// /diet/saved-meals (the saved meal library) and "Save as meal" on a logged meal's menu on /diet.

const LIBRARY = '/diet/saved-meals';
const CREATE = 'POST /diet/meals/saved-meal/new';

const row = (page: Page, name: string) => page.getByRole('button', { name: new RegExp(`^${name} \\d`) });
const menu = (page: Page, name: string) => page.getByRole('button', { name: `More actions for ${name}`, exact: true });

async function openLibrary(page: Page) {
  await page.goto(LIBRARY);
  await expect(page.getByRole('heading', { name: 'Saved meals' })).toBeVisible();
}

test.describe('diet saved meals: library', { tag: ['@diet'] }, () => {
  test('lists, searches and opens a meal to show its foods', async ({ page, api }) => {
    await createSavedMeals(api);
    await openLibrary(page);
    await expect(row(page, 'Banana')).toBeVisible();
    await expect(row(page, 'Oats bowl')).toBeVisible();

    await page.getByRole('searchbox', { name: 'Search saved meals' }).fill('chick');
    await expect(row(page, 'Banana')).toBeHidden();
    await row(page, 'Chicken and rice').click();
    await expect(row(page, 'Chicken and rice')).toHaveAttribute('aria-expanded', 'true');
    await expect(page.getByText(/White Rice/)).toBeVisible();

    await page.getByRole('searchbox', { name: 'Search saved meals' }).fill('zzz');
    await expect(page.getByText('No saved meals match “zzz”.')).toBeVisible();
  });

  test('Duplicate adds a "(copy)" with the same foods; Edit opens the saved meal editor', async ({ page, api }) => {
    const { chicken } = await createSavedMeals(api);
    await openLibrary(page);

    await menu(page, 'Chicken and rice').click();
    const created = waitForApi(page, CREATE);
    await page.getByRole('menuitem', { name: 'Duplicate' }).click();
    await created;
    await expect(row(page, 'Chicken and rice \\(copy\\)')).toBeVisible();
    const copy = (await api.savedMeals()).saved_meals.find((m) => m.name === 'Chicken and rice (copy)');
    expect(copy?.items.map((i) => [i.food_id, i.amount]).sort()).toEqual([
      [FOOD.chicken, 2],
      [FOOD.rice, 1],
    ]);

    await menu(page, 'Chicken and rice').click();
    await page.getByRole('menuitem', { name: 'Edit' }).click();
    await expect(page).toHaveURL(new RegExp(`/diet/log\\?.*type=editsaved.*id=${chicken}|/diet/log\\?.*id=${chicken}.*type=editsaved`));
  });

  test('Delete says what is planned, Cancel keeps it, and Delete removes the unlogged plans', async ({ page, api }) => {
    const { banana, oats } = await createSavedMeals(api);
    await api.addPlannedFromSaved(banana, OFFSET.fri);
    await api.addPlannedFromSaved(banana, OFFSET.sat);
    await api.addPlannedFromSaved(oats, OFFSET.sat);
    await openLibrary(page);

    await menu(page, 'Banana').click();
    await page.getByRole('menuitem', { name: 'Delete' }).click();
    const confirm = page.getByRole('dialog', { name: 'Delete Banana?' });
    await expect(confirm).toContainText('planned 2 times');
    await confirm.getByRole('button', { name: 'Cancel' }).click();
    await expect(row(page, 'Banana')).toBeVisible();

    await menu(page, 'Banana').click();
    await page.getByRole('menuitem', { name: 'Delete' }).click();
    // The confirm opens after the preview DELETE (no ?force); listen only for the real one.
    await expect(confirm).toBeVisible();
    const deleted = waitForApi(page, 'DELETE /diet/meals/saved-meal/:id');
    await confirm.getByRole('button', { name: 'Delete' }).click();
    await deleted;
    await expect(row(page, 'Banana')).toBeHidden();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual([]);
    expect(await api.plannedMeals(OFFSET.sat)).toEqual(['Oats bowl']);
  });

  test('no saved meals: an empty state that offers to create one', async ({ page }) => {
    await openLibrary(page);
    await expect(page.getByText('No saved meals yet')).toBeVisible();
    await page.getByRole('button', { name: 'New meal' }).last().click();
    await expect(page.getByRole('dialog', { name: 'Create meal' })).toBeVisible();
  });
});

test.describe('diet saved meals: Save as meal', { tag: ['@diet'] }, () => {
  test('a logged meal saves under a new name; same foods as a saved meal shows a note', async ({ page, api }) => {
    await api.createSavedMeal('Rice bowl', [
      { food_id: FOOD.chicken, amount: 1 },
      { food_id: FOOD.rice, amount: 1 },
    ]);
    await api.logCatalogueMeal('Lunch', [
      { food_id: FOOD.rice, amount: 1 },
      { food_id: FOOD.chicken, amount: 1 },
    ]);
    await api.logCatalogueMeal('Breakfast', [{ food_id: FOOD.egg, amount: 2 }]);
    await page.goto('/diet');

    await dayRow(page, 'Lunch').click();
    await page.getByRole('button', { name: 'Save as meal' }).click();
    let dialog = page.getByRole('dialog', { name: 'Save as meal' });
    await expect(dialog.getByRole('status')).toContainText('Already saved as Rice bowl');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toBeHidden();

    await dayRow(page, 'Breakfast').click();
    await page.getByRole('button', { name: 'Save as meal' }).click();
    dialog = page.getByRole('dialog', { name: 'Save as meal' });
    await expect(dialog.getByRole('status')).toBeHidden();
    await dialog.getByRole('textbox', { name: 'Name' }).fill('Two eggs');
    const created = waitForApi(page, CREATE);
    await dialog.getByRole('button', { name: 'Save meal' }).click();
    await created;
    await expect(dialog).toBeHidden();

    const saved = (await api.savedMeals()).saved_meals.find((m) => m.name === 'Two eggs');
    expect(saved?.items.map((i) => [i.food_id, i.amount])).toEqual([[FOOD.egg, 2]]);
  });

  test('a quick log and a logged planned meal have no Save as meal', async ({ page, api }) => {
    await api.quickLog({ name: 'Takeout', calories: 800 });
    await page.goto('/diet');
    await dayRow(page, 'Takeout').click();
    await expect(page.getByRole('button', { name: 'Edit', exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Save as meal' })).toBeHidden();

    const p = await planMeal(api, BOWL);
    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.reload();
    await dayRow(page, BOWL.name).click();
    await expect(page.getByRole('button', { name: 'Unlog', exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Save as meal' })).toBeHidden();
  });
});
