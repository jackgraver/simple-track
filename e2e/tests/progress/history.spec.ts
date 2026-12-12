import { expect, test } from '../../fixtures';
import { arrangeProgram, logSteps, logWeights, openChangeLog } from './helpers';

test.describe('progress: history', { tag: ['@progress'] }, () => {
  test('past weeks are listed and tapping one opens it on the dashboard', async ({ page, api }) => {
    // Monday weeks: the current week is Jan 12-18; the phase began Dec 15, so earlier weeks are listed back to it.
    await arrangeProgram(api, { weekStartsOn: 1, stepsTarget: 8000 });
    await logWeights(api, '2025-12-29', '2026-01-15', 180);
    await logSteps(api, '2026-01-05', '2026-01-11', 8500);

    await page.goto('/progress/history');
    const weeks = page.getByRole('region', { name: 'Weeks' });
    await expect(weeks.getByRole('link', { name: /Jan 5 – Jan 11/ })).toBeVisible();
    await expect(weeks.getByRole('link', { name: /Jan 5 – Jan 11/ })).toContainText('Cut · week 4');
    await expect(weeks.getByRole('link', { name: /Dec 29 – Jan 4/ })).toBeVisible();
    await expect(weeks.getByRole('link', { name: /Jan 12 – Jan 18/ })).toHaveCount(0); // the current week is not "past"

    await weeks.getByRole('link', { name: /Jan 5 – Jan 11/ }).click();
    await expect(page).toHaveURL(/\/home\?week=2026-01-05$/);
    await expect(page.getByText('Jan 5 – Jan 11')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Cut · week 4' })).toBeVisible();
  });

  test('a new user sees empty states', async ({ page }) => {
    const log = await openChangeLog(page);
    await expect(log.getByText('No changes yet', { exact: true })).toBeVisible();
  });
});
