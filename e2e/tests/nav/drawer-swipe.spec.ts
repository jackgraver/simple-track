import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';
import { touchSwipe } from '../../fixtures/drag';

const drawer = (page: Page) => page.getByRole('dialog', { name: 'Navigation' });
const days = (page: Page) => page.getByRole('list', { name: 'Days this week' });
const monday = (page: Page) => days(page).getByRole('link', { name: /^Monday,/ });

test.describe('mobile nav drawer: swipe to open', { tag: ['@nav'] }, () => {
  test.beforeEach(async ({ page, isMobile }) => {
    test.skip(!isMobile, 'touch gesture, phones only');
    await page.goto('/gym');
    await expect(monday(page)).toHaveAccessibleName(/January 12/);
  });

  test('a right swipe from mid-screen opens it, a left swipe on it closes it', async ({ page }) => {
    const { height } = page.viewportSize()!;
    await touchSwipe(page, { x: 120, y: height - 150 }, { x: 320, y: height - 140 });
    await expect(drawer(page)).toBeVisible();
    await expect(drawer(page).getByRole('navigation', { name: 'Main' })).toBeVisible();

    // Far enough to close by distance: on a busy machine the swipe is too slow to count as a flick.
    await touchSwipe(page, { x: 280, y: height / 2 }, { x: 10, y: height / 2 });
    await expect(drawer(page)).toBeHidden();
  });

  test('the screen edge, a left swipe and a diagonal scroll leave it closed', async ({ page }) => {
    const { height } = page.viewportSize()!;
    const y = height - 150;
    await touchSwipe(page, { x: 6, y }, { x: 250, y });
    await touchSwipe(page, { x: 320, y }, { x: 100, y });
    await touchSwipe(page, { x: 120, y }, { x: 170, y: y - 60 });
    await expect(page.getByRole('button', { name: 'Open menu' })).toBeVisible();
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
