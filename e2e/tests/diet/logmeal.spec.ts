import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import {
  FOODS,
  MEAL_NEW,
  addFood,
  dayRow,
  itemsList,
  loggedRegion,
  mealKcal,
  mealName,
  primary,
  openLog,
  qty,
  toast,
  savedPicker,
  setQty,
} from './logmeal-helpers';

// The meal builder on /diet/log: building, logging and saving a meal from catalogue foods, grouping,
// amounts, and the sessionStorage draft. Logging navigates back to /diet, so every write is verified
// there after a reload. Amounts are in servings: 100 g of Chicken Breast is 1 serving (165 kcal).

// Per-user since S2: `st:u:<user id>:diet:logmeal-draft:v2:log` (frontend/src/utils/userStorage.ts).
const DRAFT_KEY_SUFFIX = ':diet:logmeal-draft:v2:log';

const draftInStorage = (page: Page) =>
  page.evaluate((suffix) => {
    const key = Object.keys(sessionStorage).find((k) => k.startsWith('st:u:') && k.endsWith(suffix));
    return key ? sessionStorage.getItem(key) : null;
  }, DRAFT_KEY_SUFFIX);

test.describe('diet: log meal', { tag: ['@diet'] }, () => {
  // On both projects: the builder lays out its panels differently on a desktop.
  test('log a catalogue meal: right kcal on /diet after a reload', async ({ page, api }) => {
    await openLog(page);
    await mealName(page).fill('Chicken and eggs');
    await addFood(page, FOODS.chicken.name);
    await addFood(page, FOODS.egg.name);
    await addFood(page, FOODS.oats.name);
    await setQty(page, FOODS.oats.name, 0); // removes it
    await expect(page.getByRole('heading', { name: 'Items 2' })).toBeVisible();
    for (const [item, grams] of [['Halve amount', '50'], ['Double amount', '100'], ['Double amount', '200']] as const) {
      await page.getByRole('button', { name: `Options for ${FOODS.chicken.name}` }).click();
      await page.getByRole('menuitem', { name: item }).click();
      await expect(qty(page, FOODS.chicken.name)).toHaveValue(grams);
    }
    await setQty(page, FOODS.egg.name, 3);
    // 200 g chicken (2 servings, 330 kcal) + 3 eggs (216 kcal)
    await expect(mealKcal(page)).toContainText(/546\s*kcal/);
    await expect(itemsList(page).getByRole('listitem').filter({ hasText: FOODS.chicken.name })).toContainText(/330\s*kcal/);

    const saved = waitForApi(page, MEAL_NEW);
    await primary(page, 'Log meal').click();
    await saved;
    await expect(page).toHaveURL(/\/diet$/);

    await page.reload();
    await expect(dayRow(page, 'Chicken and eggs')).toBeVisible();
    await expect(loggedRegion(page).getByRole('button', { name: /^Chicken and eggs 546 kcal/ })).toBeVisible();
    await expect(page.getByText('546 / 2,500', { exact: true })).toBeVisible();
    const logged = (await api.dietDay()).day.loggedMeals;
    expect(logged).toHaveLength(1);
    expect(logged[0].meal.items.map((i: any) => [i.food_id, i.amount])).toEqual([
      [FOODS.chicken.id, 2],
      [FOODS.egg.id, 3],
    ]);
  });

  test('start from a saved meal, change an amount, log it two days ago: the saved meal stays as it was', { tag: ['@phone-only'] }, async ({ page, api }) => {
    await api.createSavedMeal('Chicken and rice', [
      { food_id: FOODS.chicken.id, amount: 1 },
      { food_id: FOODS.rice.id, amount: 2 },
    ]);
    await openLog(page, 'type=log&offset=2');
    await savedPicker(page).getByRole('button', { name: /^Chicken and rice/ }).click();
    await expect(mealName(page)).toHaveValue('Chicken and rice');
    await expect(qty(page, FOODS.chicken.name)).toHaveValue('100');
    await expect(qty(page, FOODS.rice.name)).toHaveValue('200');
    await expect(mealKcal(page)).toContainText(/425\s*kcal/);

    await setQty(page, FOODS.rice.name, 300);
    await expect(mealKcal(page)).toContainText(/555\s*kcal/);

    const saved = waitForApi(page, MEAL_NEW);
    await primary(page, 'Log meal').click();
    await saved;
    await expect(page).toHaveURL(/\/diet\?offset=2$/);

    await page.reload();
    await expect(loggedRegion(page).getByRole('button', { name: /^Chicken and rice 555 kcal/ })).toBeVisible();
    expect((await api.dietDay(0)).day.loggedMeals).toHaveLength(0);
    const savedMeals = (await api.savedMeals()).saved_meals;
    expect(savedMeals).toHaveLength(1);
    expect(savedMeals[0].name).toBe('Chicken and rice');
    expect(savedMeals[0].items.map((i) => [i.food_id, i.amount])).toEqual([
      [FOODS.chicken.id, 1],
      [FOODS.rice.id, 2],
    ]);
  });

  test('group two items, then "Log and save meal": the group is in the logged meal and the saved one', { tag: ['@phone-only'] }, async ({ page, api }) => {
    await openLog(page);
    await mealName(page).fill('Bowl');
    await addFood(page, FOODS.chicken.name);
    await addFood(page, FOODS.rice.name);
    await addFood(page, FOODS.broccoli.name);

    await page.getByRole('button', { name: 'Select', exact: true }).click();
    await page.getByRole('checkbox', { name: `Select ${FOODS.chicken.name}` }).check();
    await page.getByRole('checkbox', { name: `Select ${FOODS.rice.name}` }).check();
    await page.getByRole('button', { name: 'Group', exact: true }).click();
    await page.getByRole('textbox', { name: 'Group name' }).fill('Protein and rice');
    await expect(page.getByRole('button', { name: 'Group options' })).toBeVisible();

    const saved = waitForApi(page, MEAL_NEW);
    await page.getByRole('button', { name: 'More log options' }).click();
    await page.getByRole('menuitem', { name: 'Log and save meal' }).click();
    await saved;
    await expect(page).toHaveURL(/\/diet$/);
    await expect(toast(page, 'Meal logged and saved for later!')).toBeVisible();

    await page.reload();
    const row = loggedRegion(page).getByRole('button', { name: /^Bowl 329 kcal/ });
    await row.click();
    // The expanded meal lists the group by name, then every item with its amount.
    await expect(page.getByText('Protein and rice', { exact: true })).toBeVisible();
    for (const food of ['Chicken Breast', 'White Rice (cooked)', 'Broccoli']) {
      await expect(page.getByRole('spinbutton', { name: food })).toHaveValue('100');
    }

    const groups = (items: { food_id: number; group_id?: string; group_label?: string }[]) => {
      const byFood = Object.fromEntries(items.map((i) => [i.food_id, i]));
      const [chicken, rice, broccoli] = [FOODS.chicken, FOODS.rice, FOODS.broccoli].map((f) => byFood[f.id]);
      expect(chicken.group_label).toBe('Protein and rice');
      expect(chicken.group_id).toBeTruthy();
      expect(rice.group_id).toBe(chicken.group_id);
      expect(broccoli.group_id).toBe('');
    };
    groups((await api.dietDay()).day.loggedMeals[0].meal.items);
    const library = (await api.savedMeals()).saved_meals;
    expect(library.map((m) => m.name)).toEqual(['Bowl']);
    groups(library[0].items);
    await openLog(page);
    await expect(savedPicker(page).getByRole('button', { name: /^Bowl\s+3 items\s+329(\.\d+)?C/ })).toBeVisible();
  });

  test('a failed log keeps the draft, a reload brings it back, and the retry logs once and clears it', { tag: ['@phone-only'] }, async ({ page, api, e2e }) => {
    await openLog(page);
    await mealName(page).fill('Flaky lunch');
    await addFood(page, FOODS.egg.name);
    await setQty(page, FOODS.egg.name, 1.5); // off the field's step: kept as typed

    await e2e.fault({ table: 'meals', op: 'create', times: 1 });
    await primary(page, 'Log meal').click();
    await expect(toast(page, /^Log meal failed!/)).toBeVisible();
    await expect(page).toHaveURL(/\/diet\/log/);
    await expect(qty(page, FOODS.egg.name)).toHaveValue('1.5');
    expect(await draftInStorage(page)).not.toBeNull();
    expect((await api.dietDay()).day.loggedMeals).toHaveLength(0);

    // The draft is what a reload brings back, so nothing the user typed is lost.
    await page.reload();
    await expect(mealName(page)).toHaveValue('Flaky lunch');
    await expect(qty(page, FOODS.egg.name)).toHaveValue('1.5');

    const saved = waitForApi(page, MEAL_NEW);
    await primary(page, 'Log meal').click();
    await saved;
    await expect(page).toHaveURL(/\/diet$/);
    await page.reload();
    await expect(loggedRegion(page).getByRole('button', { name: /^Flaky lunch 108 kcal/ })).toBeVisible();
    expect((await api.dietDay()).day.loggedMeals).toHaveLength(1);
    await openLog(page);
    await expect(page.getByText('No foods yet')).toBeVisible();
  });
});
