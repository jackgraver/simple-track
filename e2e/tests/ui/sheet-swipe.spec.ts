import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';
import { touchFlick, touchSwipe } from '../../fixtures/drag';

// Any sheet would do; "Add media" has a fixed height (90dvh), so shares of it stay put as content loads.
const sheet = (page: Page) => page.getByRole('dialog', { name: 'Add media' });
const top = async (page: Page) => (await sheet(page).boundingBox())?.y;

/** Opens the sheet and waits for it to slide into place. */
async function openSheet(page: Page) {
  await page.goto('/media');
  await page.getByRole('link', { name: 'Add', exact: true }).click();
  const { height } = (await sheet(page).boundingBox())!;
  const restTop = page.viewportSize()!.height - height;
  await expect.poll(() => top(page)).toBeCloseTo(restTop, 0);
  const title = (await sheet(page).getByRole('heading', { name: 'Add media' }).boundingBox())!;
  return { height, restTop, grip: { x: title.x + 20, y: title.y + title.height / 2 } };
}

/** 3px a frame is at most 180px/s, well under the fling speed, so only the distance decides. */
async function slowDrag(page: Page, from: { x: number; y: number }, distance: number) {
  await touchSwipe(page, from, { x: from.x, y: from.y + distance }, Math.ceil(distance / 3));
}

test.describe('bottom sheet: swipe down to close', { tag: ['@ui'] }, () => {
  // The suite's reduced motion swaps the slide for a fade, which would hide a sheet left out of place.
  test.use({ contextOptions: { reducedMotion: 'no-preference' } });

  test.beforeEach(({ isMobile }) => {
    test.skip(!isMobile, 'touch gesture, phones only');
  });

  test('a short fast flick down closes it', async ({ page }) => {
    const { grip } = await openSheet(page);
    await touchFlick(page, grip, { x: grip.x, y: grip.y + 80 });
    await expect(sheet(page)).toHaveCount(0);
  });

  test('a slow short drag springs back into place', async ({ page }) => {
    const { height, restTop, grip } = await openSheet(page);
    await slowDrag(page, grip, height * 0.15);
    await expect.poll(() => top(page)).toBeCloseTo(restTop, 0);
    await sheet(page).getByRole('button', { name: 'Close' }).click({ trial: true });
  });

  test('a long slow drag down closes it', async ({ page }) => {
    const { height, grip } = await openSheet(page);
    await slowDrag(page, grip, height * 0.36);
    await expect(sheet(page)).toHaveCount(0);
  });

  test('a tap on the X closes it', async ({ page }) => {
    await openSheet(page);
    await sheet(page).getByRole('button', { name: 'Close' }).tap();
    await expect(sheet(page)).toHaveCount(0);
  });
});
