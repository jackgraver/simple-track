import { expect, test, waitForApi } from '../../fixtures';
import { BOWL, eatenButton, logButton, loggedRow, planMeal } from './home-helpers';

// /diet day view: changing a meal on the day from its expanded row (simple-track-150.4).
// BOWL is Chicken Breast 100 g + White Rice 100 g; a gram food steps by 10 g.

const UPDATE_PLANNED = 'PUT /diet/meals/planned/:id';
const LOG_EDITED = 'POST /diet/meals/meal/logedited';
const EDIT_LOGGED = 'POST /diet/meals/meal/editlogged';

const chickenGrams = (day: { day: { plannedMeals: { meal: { items: { food_id: number; amount: number }[] } }[] } }) =>
  day.day.plannedMeals.map((p) => Math.round(p.meal.items.find((i) => i.food_id === 1)!.amount * 100));

test.describe('diet home: edit a meal on the day', { tag: ['@diet'] }, () => {
  test('Change plan only changes that day only, not the saved meal or another day', async ({ page, api, db }) => {
    const today = await planMeal(api, BOWL);
    await api.addPlannedFromSaved(today.savedMealId, -1); // tomorrow
    await page.goto('/diet');
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Increase Chicken Breast' }).click();
    await expect(page.getByRole('spinbutton', { name: 'Chicken Breast' })).toHaveValue('110');

    const saved = waitForApi(page, UPDATE_PLANNED);
    await page.getByRole('button', { name: 'Change plan only' }).click();
    await saved;
    // Saved: the amounts match the plan again, so Change plan only is gone.
    await expect(page.getByRole('button', { name: 'Change plan only' })).toHaveCount(0);
    await expect(logButton(page, BOWL.name)).toBeVisible(); // still planned, not logged

    await page.reload();
    await expect(loggedRow(page, BOWL.name)).toHaveAccessibleName(/^Chicken bowl 312 kcal/); // 181.5 + 130
    expect(chickenGrams(await api.dietDay(0))).toEqual([110]);
    expect(chickenGrams(await api.dietDay(-1))).toEqual([100]);
    const { rows } = await db.query(`SELECT amount FROM saved_meal_items WHERE saved_meal_id = $1 AND food_id = 1`, [today.savedMealId]);
    expect(Number(rows[0].amount)).toBe(1);
  });

  test('Log with changes ticks it with the new amounts; tapping again puts the plan back as it was', async ({ page, api }) => {
    await planMeal(api, BOWL);
    await page.goto('/diet');
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Decrease Chicken Breast' }).click();

    const logged = waitForApi(page, LOG_EDITED);
    await page.getByRole('button', { name: 'Log with changes' }).click();
    await logged;
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(page.getByRole('button', { name: 'Unlog', exact: true })).toBeVisible(); // the row stays open, now logged
    await expect(loggedRow(page, BOWL.name)).toHaveAccessibleName(/^Chicken bowl 279 kcal/); // 148.5 + 130
    const day = await api.dietDay(0);
    expect(day.day.loggedMeals.map((l) => l.meal.items.find((i) => i.food_id === 1)!.amount)).toEqual([0.9]);
    expect(day.day.plannedMeals).toHaveLength(0);

    const unlogged = waitForApi(page, 'DELETE /diet/meals/meal/logged');
    await eatenButton(page, BOWL.name).click();
    await unlogged;
    await page.reload();
    await expect(logButton(page, BOWL.name)).toBeVisible();
    expect(chickenGrams(await api.dietDay(0))).toEqual([100]);
    expect((await api.dietDay(0)).day.loggedMeals).toHaveLength(0);
  });

  test('Save on a logged meal keeps it logged with the new amounts', async ({ page, api }) => {
    const p = await planMeal(api, BOWL);
    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.goto('/diet');
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Increase White Rice (cooked)' }).click();
    const saved = waitForApi(page, EDIT_LOGGED);
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await saved;

    await page.reload();
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await expect(loggedRow(page, BOWL.name)).toHaveAccessibleName(/^Chicken bowl 308 kcal/); // 165 + 143
  });

  test('Edit opens the full meal page: editlogged for a planned meal, edit for a logged one', async ({ page, api }) => {
    const p = await planMeal(api, BOWL);
    await page.goto('/diet');
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Edit', exact: true }).click();
    await expect(page).toHaveURL(/\/diet\/log\?.*type=editlogged/);

    await api.logPlannedMeal(p.mealId, p.dayId);
    await page.goto('/diet');
    await loggedRow(page, BOWL.name).click();
    await page.getByRole('button', { name: 'Edit', exact: true }).click();
    await expect(page).toHaveURL(/\/diet\/log\?.*type=edit(&|$)/);
  });
});
