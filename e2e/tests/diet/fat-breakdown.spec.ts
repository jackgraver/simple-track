import { expect, test } from '../../fixtures';
import { FOODS, addFood, openLog, primary } from './logmeal-helpers';

// Kinds of fat (simple-track-163): optional per food, summed per day, partial while a logged food
// with fat has no value. No seed food has one.

test('kinds of fat set on a food show up in the day totals, marked partial', { tag: ['@diet'] }, async ({ page }) => {
  await page.goto('/diet/foods');
  await page.getByRole('listitem').filter({ hasText: FOODS.oil.name }).getByRole('button').first().click();
  const dialog = page.getByRole('dialog', { name: `Edit ${FOODS.oil.name}` });
  await dialog.getByText('Kinds of fat (optional)').click();

  await dialog.getByLabel('Saturated (g)').fill('50');
  await dialog.getByRole('button', { name: 'Save' }).click();
  await expect(dialog.getByRole('alert')).toHaveText('These add up to more than the total fat');

  await dialog.getByLabel('Saturated (g)').fill('1.9');
  await dialog.getByLabel('Trans (g)').fill('0');
  await dialog.getByRole('button', { name: 'Save' }).click();
  await expect(dialog).toBeHidden();

  await openLog(page);
  await addFood(page, FOODS.oil.name);
  await addFood(page, FOODS.egg.name);
  const logged = page.waitForResponse((r) => r.url().includes('/api/diet/meals/meal/new') && r.ok());
  await primary(page, 'Log meal').click();
  await logged;

  await page.goto('/diet');
  const kinds = page.getByLabel('Fat eaten by kind');
  await expect(kinds).toContainText(/Saturated.*1\.9 g/);
  await expect(kinds).toContainText(/Trans.*0 g/);
  await expect(kinds).not.toContainText('Mono');
  await expect(kinds).toContainText('at least');
  await expect(page.getByText('1 food missing data')).toBeVisible();
});
