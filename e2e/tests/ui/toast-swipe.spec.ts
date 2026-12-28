import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';
import { touchFlick, touchSwipe } from '../../fixtures/drag';
import { openLog, primary, toast } from '../diet/logmeal-helpers';

const MESSAGE = 'Add a name and at least one food.';

async function showToast(page: Page) {
  await openLog(page, 'type=create');
  await primary(page, 'Save meal').click();
  await expect(toast(page, MESSAGE)).toBeVisible();
  const box = (await toast(page, MESSAGE).boundingBox())!;
  return { x: box.x + 10, y: box.y + box.height / 2 };
}

test.describe('toast: swipe down to dismiss', { tag: ['@ui'] }, () => {
  test.beforeEach(({ isMobile }) => {
    test.skip(!isMobile, 'touch gesture, phones only');
  });

  test('a short fast flick down dismisses it', async ({ page }) => {
    const at = await showToast(page);
    await touchFlick(page, at, { x: at.x, y: at.y + 24 });
    await expect(toast(page, MESSAGE)).toHaveCount(0);
  });

  test('a slow short drag springs back and keeps it', async ({ page }) => {
    const at = await showToast(page);
    await touchSwipe(page, at, { x: at.x, y: at.y + 18 }, 30);
    await expect(toast(page, MESSAGE)).toBeVisible();
    await expect(page.getByRole('button', { name: 'Dismiss' })).toBeInViewport();
  });

  test('a long slow drag down dismisses it', async ({ page }) => {
    const at = await showToast(page);
    await touchSwipe(page, at, { x: at.x, y: at.y + 120 }, 30);
    await expect(toast(page, MESSAGE)).toHaveCount(0);
  });
});
