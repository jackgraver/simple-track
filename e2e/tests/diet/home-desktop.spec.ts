import { expect, test, waitForApi } from '../../fixtures';
import { BOWL, BREAKFAST, eatenButton, LOG_PLANNED, logButton, loggedRow, planMeal } from './home-helpers';

// /diet on a desktop: the detail panel beside the meal list, its keyboard, and the week band's
// plan-coverage line (simple-track-150.5). Epoch: Thursday 2026-01-15; the week ends Sat Jan 17.

test.describe('diet home: desktop', { tag: ['@diet'] }, () => {
  test.skip(({ isMobile }) => isMobile, 'the detail panel and week band are desktop only');

  test('the panel shows the next meal; ↑ ↓ move, Space logs, Enter opens the full meal page', async ({ page, api }) => {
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

    await page.keyboard.press('ArrowUp');
    await page.keyboard.press('Enter');
    await expect(page).toHaveURL(/\/diet\/log\?.*type=editlogged/);
  });

  test('the week band says when the plan runs out, and links to planning', async ({ page, api }) => {
    await page.goto('/diet');
    await expect(page.getByText('Nothing planned ahead')).toBeVisible();

    await planMeal(api, BOWL, -1); // Fri Jan 16
    await page.reload();
    await expect(page.getByText('Last planned day: Fri, Jan 16')).toBeVisible();

    await planMeal(api, BOWL, -2); // Sat Jan 17, the end of this week
    await page.reload();
    await expect(page.getByText('Nothing planned next week')).toBeVisible();
    await page.getByRole('link', { name: 'Plan meals' }).last().click();
    await expect(page).toHaveURL(/\/diet\/edit-planned/);
  });
});
