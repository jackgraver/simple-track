import { expect, test } from '../../fixtures';
import { FOODS, addFood, openLog, primary } from './logmeal-helpers';

// Kinds of fat (simple-track-163): optional per food, split the day's fat bar, with what logged
// foods don't specify as its own part. No seed food has a breakdown.

test('kinds of fat set on a food split the fat bar on the log page and the day', { tag: ['@diet'] }, async ({ page }) => {
  await page.goto('/diet/foods');
  await page.getByRole('listitem').filter({ hasText: FOODS.oil.name }).getByRole('button').first().click();
  const dialog = page.getByRole('dialog', { name: `Edit ${FOODS.oil.name}` });
  await dialog.getByText('Kinds of fat (optional)').click();

  await dialog.getByLabel('Saturated (g)').fill('14');
  await dialog.getByRole('button', { name: 'Save' }).click();
  await expect(dialog.getByRole('alert')).toHaveText('These add up to more than the total fat');

  await dialog.getByLabel('Saturated (g)').fill('1.9');
  await dialog.getByLabel('Trans (g)').fill('0');
  await dialog.getByRole('button', { name: 'Save' }).click();
  await expect(dialog).toBeHidden();

  await openLog(page);
  await addFood(page, FOODS.oil.name);
  await addFood(page, FOODS.egg.name);
  const split = page.getByRole('button', { name: /^Fat by kind: Saturated 1\.9 g · 10%, Trans 0 g · 0%, Not specified 16\.4 g · 90%$/ });
  await expect(split).toBeVisible();
  const logged = page.waitForResponse((r) => r.url().includes('/api/diet/meals/meal/new') && r.ok());
  await primary(page, 'Log meal').click();
  await logged;

  await page.goto('/diet');
  const segments = page.getByRole('progressbar', { name: 'Fat' }).locator('.bg-fat-saturated').locator('..');
  await expect(segments).toHaveCSS('opacity', '0');
  await split.click();
  await expect(segments).toHaveCSS('opacity', '1');
  await expect(page.getByRole('dialog', { name: /^Fat by kind/ })).toContainText('Not specified');
  await page.keyboard.press('Escape');
  await page.mouse.move(0, 0);
  await expect(segments).toHaveCSS('opacity', '0');
});
