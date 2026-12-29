import type { Locator, Page } from '@playwright/test';

/**
 * Drag one sortable item onto another's place: a mouse drag, or on touch a long-press then a drag
 * (raw CDP touch events, since Playwright has no touch drag). Keep the target clear of the viewport
 * edges or auto-scroll moves the list under the finger.
 */
export async function dragReorder(page: Page, item: Locator, target: Locator, touch: boolean, { foldsOnPickup = false } = {}) {
  const from = (await item.boundingBox())!;
  let to = (await target.boundingBox())!;
  const start = { x: from.x + from.width / 3, y: from.y + from.height / 3 };
  let end = { x: to.x + to.width / 3, y: to.y + to.height / 3 };
  const steps = 12;
  // Like a hand: one step a frame, and hold still until the others have slid aside before letting go.
  const frame = () => page.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null))));
  const settled = () => page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
  const at = (i: number) => ({ x: start.x + ((end.x - start.x) * i) / steps, y: start.y + ((end.y - start.y) * i) / steps });

  const findFoldedTarget = async () => {
    await page.locator('[data-dnd-dragging]').waitFor();
    await settled();
    to = (await target.boundingBox())!;
    end = { x: to.x + to.width / 3, y: to.y + to.height / 2 };
  };

  if (touch) {
    const cdp = await page.context().newCDPSession(page);
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [start] });
    await page.locator('[data-dnd-dragging]').waitFor(); // the long-press has picked the item up
    if (foldsOnPickup) await findFoldedTarget();
    for (let i = 1; i <= steps; i++) {
      await cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [at(i)] });
      await frame();
    }
    await settled();
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await cdp.detach();
  } else {
    await page.mouse.move(start.x, start.y);
    await page.mouse.down();
    if (foldsOnPickup) {
      await page.mouse.move(start.x, start.y + 8, { steps: 2 });
      await findFoldedTarget();
    }
    for (let i = 1; i <= steps; i++) {
      await page.mouse.move(at(i).x, at(i).y);
      await frame();
    }
    await settled();
    await page.mouse.up();
  }
}

type Point = { x: number; y: number };

/** A one-finger swipe in frame-sized steps (raw CDP touch events, as above). */
export async function touchSwipe(page: Page, start: Point, end: Point, steps = 10) {
  const frame = () => page.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null))));
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [start] });
  for (let i = 1; i <= steps; i++) {
    const at = { x: start.x + ((end.x - start.x) * i) / steps, y: start.y + ((end.y - start.y) * i) / steps };
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [at] });
    await frame();
  }
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await cdp.detach();
}

/**
 * A quick flick, sent in one go: touchSwipe waits a frame between events, and on a busy machine those
 * waits make the flick too slow, or read as a finger resting (80ms) before it lifts.
 */
export async function touchFlick(page: Page, start: Point, end: Point) {
  const cdp = await page.context().newCDPSession(page);
  await Promise.all([
    cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [start] }),
    cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [end] }),
    cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] }),
  ]);
  await cdp.detach();
}
