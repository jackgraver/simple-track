import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';
import { touchSwipe } from '../../fixtures/drag';

const drawer = (page: Page) => page.getByRole('dialog', { name: 'Navigation' });
const days = (page: Page) => page.getByRole('list', { name: 'Days this week' });
const monday = (page: Page) => days(page).getByRole('link', { name: /^Monday,/ });

// Touch gesture, phones only.
test.describe('mobile nav drawer: swipe to open', { tag: ['@phone-only', '@nav'] }, () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/gym');
    await expect(monday(page)).toHaveAccessibleName(/January 12/);
  });

  test('a right swipe from mid-screen opens it, a left swipe on it closes it; other swipes leave it closed', async ({ page }) => {
    const { height } = page.viewportSize()!;
    const y = height - 150;
    await touchSwipe(page, { x: 6, y }, { x: 250, y }); // from the screen edge
    await touchSwipe(page, { x: 320, y }, { x: 100, y });
    await touchSwipe(page, { x: 120, y }, { x: 170, y: y - 60 }); // a diagonal scroll
    await expect(page.getByRole('button', { name: 'Open menu' })).toBeVisible();
    await expect(drawer(page)).toBeHidden();

    await touchSwipe(page, { x: 120, y }, { x: 320, y: y + 10 });
    await expect(drawer(page).getByRole('navigation', { name: 'Main' })).toBeVisible();

    // Far enough to close by distance: on a busy machine the swipe is too slow to count as a flick.
    await touchSwipe(page, { x: 280, y: height / 2 }, { x: 10, y: height / 2 });
    await expect(drawer(page)).toBeHidden();
  });

  test('a right swipe on the week strip changes week instead', async ({ page }) => {
    const box = (await days(page).boundingBox())!;
    const y = box.y + box.height / 2;
    await touchSwipe(page, { x: box.x + box.width * 0.3, y }, { x: box.x + box.width * 0.95, y });
    await expect(monday(page)).toHaveAccessibleName(/January 5/);
    await expect(drawer(page)).toBeHidden();
  });
});
