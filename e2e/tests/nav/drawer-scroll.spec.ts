import { expect, test } from '../../fixtures';

test('the mobile nav drawer opens with the current page as close to mid-screen as it scrolls', { tag: ['@phone-only', '@nav'] }, async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 500 }); // short, so middle rows can reach the centre
  for (const path of ['/', '/time', '/finances', '/media']) {
    await page.goto(path);
    await page.getByRole('button', { name: 'Open menu' }).click();
    const nav = page.getByRole('dialog', { name: 'Navigation' }).getByRole('navigation', { name: 'Main' });
    const row = nav.locator('[aria-current="page"]');
    await expect(row).toBeInViewport({ ratio: 1 });

    const { offCentre, scrollTop, maxScroll } = await row.evaluate((el) => {
      const box = el.getBoundingClientRect();
      const list = el.closest('nav')!;
      return {
        offCentre: box.top + box.height / 2 - window.innerHeight / 2,
        scrollTop: list.scrollTop,
        maxScroll: list.scrollHeight - list.clientHeight,
      };
    });
    expect(maxScroll, 'the list overflows').toBeGreaterThan(0);
    // Off-centre only when the list can't scroll any further that way.
    if (path === '/time') expect(Math.abs(offCentre)).toBeLessThanOrEqual(1);
    if (offCentre > 1) expect(scrollTop, path).toBeGreaterThanOrEqual(maxScroll - 1);
    if (offCentre < -1) expect(scrollTop, path).toBeLessThanOrEqual(1);
  }
});
