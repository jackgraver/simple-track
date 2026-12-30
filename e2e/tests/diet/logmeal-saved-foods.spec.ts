import { expect, expectAnnounced, feedbackGone, test, waitForApi } from '../../fixtures';
import {
  FOODS,
  FOOD_NEW,
  SAVED_MEAL_NEW,
  addFood,
  foodPicker,
  mealName,
  openLog,
  primary,
  qty,
  savedPicker,
  setQty,
  toast,
} from './logmeal-helpers';

// New saved meals (`/diet/log?type=create`) and new foods created from the picker's search.

test.describe('diet: new saved meal', { tag: ['@diet'] }, () => {
  test('needs a name and a food, then "Save meal": offered in the Saved meals picker after a reload', async ({ page, api }) => {
    await openLog(page, 'type=create');
    await expect(page.getByRole('article').getByRole('heading', { name: 'Create New Meal' })).toBeVisible();
    // A saved meal isn't tied to a day: no "Today after logging", no "Log and save" menu.
    await expect(page.getByRole('region', { name: 'Today after logging' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'More log options' })).toHaveCount(0);

    const needs = toast(page, 'Add a name and at least one food.');
    await mealName(page).fill('Overnight oats');
    await primary(page, 'Save meal').click();
    await expect(needs).toBeVisible();
    await page.getByRole('button', { name: 'Dismiss' }).click();
    await expect(needs).toHaveCount(0);

    await mealName(page).fill('');
    await addFood(page, FOODS.oats.name);
    await addFood(page, FOODS.banana.name);
    await primary(page, 'Save meal').click();
    await expect(needs).toBeVisible();
    await page.getByRole('button', { name: 'Dismiss' }).click();
    await expect(needs).toHaveCount(0);

    await mealName(page).fill('Overnight oats');
    await setQty(page, FOODS.oats.name, 80);

    const saved = waitForApi(page, SAVED_MEAL_NEW);
    await primary(page, 'Save meal').click();
    await saved;
    await expect(primary(page, 'Saved')).toBeVisible();
    await expectAnnounced(page, 'Meal saved');
    // The form empties, ready for the next one.
    await expect(page.getByText('No foods yet')).toBeVisible();
    await expect(mealName(page)).toHaveValue('');

    // 2 servings of oats (300) + a banana (105)
    await openLog(page);
    await expect(savedPicker(page).getByRole('button', { name: /^Overnight oats\s+2 items\s+405(\.\d+)?C/ })).toBeVisible();
    const savedMeals = (await api.savedMeals()).saved_meals;
    expect(savedMeals.map((m) => m.name)).toEqual(['Overnight oats']);
    expect(savedMeals[0].items.map((i) => [i.food_id, i.amount])).toEqual([
      [FOODS.oats.id, 2],
      [FOODS.banana.id, 1],
    ]);
  });
});

test.describe('diet: create a food from the picker', { tag: ['@diet'] }, () => {
  test.use({ allowedErrors: [/409/] }); // the refused name

  test('search, "Create", fill the dialog; a taken name is refused, a free one is added to the meal and in the catalogue after a reload', async ({ page, api }) => {
    await openLog(page);
    await foodPicker(page).getByRole('combobox', { name: 'Search' }).fill('Protein Bar');
    await foodPicker(page).getByRole('button', { name: 'Create "Protein Bar"' }).click();

    const dialog = page.getByRole('dialog', { name: 'Create Protein Bar' });
    await expect(dialog.getByLabel('Food name')).toHaveValue('Protein Bar');
    await dialog.getByLabel('Calories').fill('200');
    await dialog.getByLabel('Protein').fill('20');
    await dialog.getByLabel('Carbs').fill('15');
    await dialog.getByLabel('Fat').fill('7.5');
    await dialog.getByLabel('Fiber').fill('3');
    await dialog.getByLabel('Serving type').selectOption('Grams');
    await dialog.getByLabel('Serving amount').fill('50');

    await dialog.getByLabel('Food name').fill(FOODS.egg.name);
    await dialog.getByRole('button', { name: 'Create', exact: true }).click();
    await expect(toast(page, 'a food with this name already exists')).toBeVisible();
    await expect(dialog).toBeVisible();
    await expect(page.getByText('No foods yet')).toBeVisible();
    expect((await api.allFoods()).foods.filter((f) => f.name === FOODS.egg.name)).toHaveLength(1);
    await feedbackGone(page);

    await dialog.getByLabel('Food name').fill('Protein Bar');
    const created = waitForApi(page, FOOD_NEW);
    await dialog.getByRole('button', { name: 'Create', exact: true }).click();
    await created;
    await expectAnnounced(page, 'Protein Bar created and added');
    await expect(dialog).toBeHidden();

    // One serving (50 g, 200 kcal) is in the meal.
    await expect(qty(page, 'Protein Bar')).toHaveValue('50');
    await expect(page.getByRole('region', { name: 'This meal' })).toContainText(/200\s*kcal/);

    await page.reload();
    await foodPicker(page).getByRole('combobox', { name: 'Search' }).fill('Protein');
    await expect(foodPicker(page).getByRole('button', { name: /^Protein Bar 200C 20P 15C 7.5F 3Fi/ })).toBeVisible();
    const bars = (await api.allFoods()).foods.filter((f) => f.name === 'Protein Bar');
    expect(bars).toHaveLength(1);
    expect(bars[0]).toMatchObject({ calories: 200, fat: 7.5 });
  });
});
