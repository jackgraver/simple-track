import type { Locator, Page } from '@playwright/test';
import { expect, waitForApiCount } from '../../fixtures';
import type { Api } from '../../fixtures/api';

// Shared helpers for the plan lane (/diet/edit-planned). Not a spec. Epoch: Thu 2026-01-15, so the
// default week is Sun 11 .. Sat 17 (Sunday-first). Offsets are days in the past (negative = future).

export const FOOD = { chicken: 1, rice: 2, egg: 3, oats: 4, banana: 5 } as const;

/** Saved meals with easy-to-read calories: Oats bowl 150, Banana 105, Chicken and rice 460. */
export async function createSavedMeals(api: Api) {
  const oats = await api.createSavedMeal('Oats bowl', [{ food_id: FOOD.oats, amount: 1 }]);
  const banana = await api.createSavedMeal('Banana', [{ food_id: FOOD.banana, amount: 1 }]);
  const chicken = await api.createSavedMeal('Chicken and rice', [
    { food_id: FOOD.chicken, amount: 2 },
    { food_id: FOOD.rice, amount: 1 },
  ]);
  return { oats, banana, chicken };
}

export const OFFSET = { sun: 4, mon: 3, tue: 2, wed: 1, thu: 0, fri: -1, sat: -2, nextMon: -4 } as const;

/** One day's column on the plan page's Week view, by its short label ("Fri 16"). */
export const dayCard = (page: Page, label: string) => page.getByRole('region', { name: label, exact: true });
/** A planned meal on a day's column: "2. Banana, 105 kcal. Options". */
export const plannedChip = (page: Page, label: string, meal: string) =>
  dayCard(page, label).getByRole('button', { name: new RegExp(`^\\d+\\. ${meal}, [\\d,]+ kcal\\. Options$`) });

/** An empty day column has no meal list (its header reads 0 / target). */
export const expectEmpty = (page: Page, label: string) =>
  expect(dayCard(page, label).getByRole('list', { name: `${label} meals` })).toHaveCount(0);

/** The meal list: the side rail (desktop) or the add sheet (mobile). */
export const rail = (scope: Page | Locator) => scope.getByRole('region', { name: 'Meals' });
/** A meal row in the rail ("Banana 105 kcal · …", or "Picked 1 Banana …" once picked). */
export const railMeal = (scope: Page | Locator, name: string) =>
  rail(scope).getByRole('button', { name: new RegExp(`^(Picked \\d+ )?${name} \\d`) });

export const ADD = 'POST /diet/meals/planned/from-saved';

/**
 * Add meals to a day the way each layout does it. Desktop: pick them in the rail (Ctrl-click for
 * more), then the day's add button. Mobile: the day's Add opens a sheet; a tap adds.
 */
export async function addMeals(page: Page, isMobile: boolean, day: string, meals: string[]) {
  const saved = waitForApiCount(page, ADD, meals.length);
  if (isMobile) {
    await dayCard(page, day).getByRole('button', { name: `Add meals to ${day}` }).click();
    const sheet = page.getByRole('dialog', { name: `Add to ${day}` });
    for (const m of meals) await railMeal(sheet, m).click();
    await saved;
    await sheet.getByRole('button', { name: 'Done' }).click();
    await expect(sheet).toBeHidden();
    return;
  }
  for (const [i, m] of meals.entries()) await railMeal(page, m).click({ modifiers: i ? ['ControlOrMeta'] : [] });
  const label = meals.length === 1 ? meals[0] : `${meals.length} meals`;
  await dayCard(page, day).getByRole('button', { name: `Add ${label} to ${day}` }).click();
  await saved;
  await page.keyboard.press('Escape');
}
