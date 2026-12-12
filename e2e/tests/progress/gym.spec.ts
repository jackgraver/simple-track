import { expect, test } from '../../fixtures';

test('gym home has no Insights and links to the progress dashboard', { tag: ['@progress', '@gym'] }, async ({ page }) => {
  await page.goto('/gym');
  await expect(page.getByRole('list', { name: 'Days this week' })).toBeVisible();
  await expect(page.getByText('Insights')).toHaveCount(0);

  const card = page.getByRole('link', { name: /Progress\s*Goal lifts and weekly check-in/ });
  await expect(card).toHaveAttribute('href', '/home');
  await card.click();
  await expect(page).toHaveURL(/\/home$/);
  await expect(page.getByRole('heading', { name: 'Home', level: 1 })).toBeVisible();
});
