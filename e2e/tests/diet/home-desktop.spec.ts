import { expect, test, waitForApi } from '../../fixtures';
import { BOWL, BREAKFAST, eatenButton, LOG_PLANNED, logButton, loggedRow, planMeal } from './home-helpers';

// /diet on a desktop: the detail panel beside the meal list and its keyboard (simple-track-150.5).
// The week strip is in home-day.spec.ts.

test.describe('diet home: desktop', { tag: ['@desktop-only', '@diet'] }, () => {
  test('the panel shows the next meal and edits it; ↑ ↓ move, Space logs, Enter opens the full meal page', async ({ page, api }) => {
    await planMeal(api, BREAKFAST);
    await planMeal(api, BOWL);
    await page.goto('/diet');
    const panel = page.getByRole('region', { name: /details$/ });
    await expect(panel).toHaveAccessibleName(`${BREAKFAST.name} details`);

    await loggedRow(page, BREAKFAST.name).click();
    await page.keyboard.press('ArrowDown');
    await expect(panel).toHaveAccessibleName(`${BOWL.name} details`);
    await expect(loggedRow(page, BOWL.name)).toBeFocused();

    const saved = waitForApi(page, LOG_PLANNED);
    await page.keyboard.press('Space');
    await expect(eatenButton(page, BOWL.name)).toBeVisible();
    await saved;
    await expect(logButton(page, BREAKFAST.name)).toBeVisible();

    await panel.getByRole('button', { name: 'Increase Chicken Breast' }).click();
    const edited = waitForApi(page, 'POST /diet/meals/meal/editlogged');
    await panel.getByRole('button', { name: 'Save', exact: true }).click();
    await edited;
    await page.reload();
    await expect(loggedRow(page, BOWL.name)).toHaveAccessibleName(/^Chicken bowl 312 kcal/); // 181.5 + 130

    await loggedRow(page, BOWL.name).click();
    await page.keyboard.press('ArrowUp');
    await page.keyboard.press('Enter');
    await expect(page).toHaveURL(/\/diet\/log\?.*type=editlogged/);
  });
});
