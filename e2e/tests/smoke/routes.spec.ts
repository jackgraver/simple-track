import { expect, pageSettled, test } from '../../fixtures';

// Every top-level page renders for a signed-in user, with no console errors, page errors or 5xx
// (the fixtures' console guard fails the test on any of those).
// Every route without params (redirect-only ones are covered by their targets). The test after the
// loop fails when the router has a page this list misses.
const routes = [
  '/home',
  '/progress/setup',
  '/progress/history',
  '/time',
  '/time/week',
  '/gym',
  '/gym/plans',
  '/gym/logging',
  '/gym/progression',
  '/gym/weight',
  '/gym/steps',
  '/diet',
  '/diet/log',
  '/diet/edit-planned',
  '/diet/foods',
  '/diet/saved-meals',
  '/diet/targets',
  '/diet/water-presets',
  '/diet/restaurants',
  '/grocery',
  '/finances',
  '/finances/rules',
  '/media',
  '/media/rank',
  '/settings/profile',
  '/settings/account',
  '/settings/sharing',
  '/settings/users',
];

const atRoute = (route: string) => new RegExp(route.replace(/\//g, '\\/') + '(\\?|$)');

test.describe('desktop', () => {
  test.skip(({ isMobile }) => isMobile, 'the 360px tests below load every page on a phone');

  for (const route of routes) {
    test(`${route} renders`, { tag: '@smoke' }, async ({ page }) => {
      await page.goto(route);
      await expect(page.getByRole('main')).toBeVisible();
      await pageSettled(page); // so a 5xx is seen
      await expect(page).toHaveURL(atRoute(route));
    });
  }
});

test.describe('at 360px, light theme', () => {
  test.use({ viewport: { width: 360, height: 780 } });
  test.skip(({ isMobile }) => !isMobile, 'a phone-width check');

  for (const route of routes) {
    test(`${route} renders with no horizontal overflow`, { tag: '@smoke' }, async ({ page }) => {
      await page.addInitScript(() => localStorage.setItem('st:theme', 'light'));
      await page.goto(route);
      await expect(page.getByRole('main')).toBeVisible();
      await pageSettled(page);
      await expect(page).toHaveURL(atRoute(route));
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
      const cutOff = await page.evaluate(() => {
        const main = document.querySelector('main')!;
        const clipsOrScrolls = (el: Element) => /hidden|clip|auto|scroll/.test(getComputedStyle(el).overflowX);
        const fixed = (el: Element) => getComputedStyle(el).position === 'fixed';
        const out: string[] = [];
        for (const el of main.querySelectorAll('*')) {
          const r = el.getBoundingClientRect();
          if (r.width === 0 || (r.left >= -1 && r.right <= window.innerWidth + 1) || fixed(el)) continue;
          let p = el.parentElement;
          while (p && p !== main && !clipsOrScrolls(p) && !fixed(p)) p = p.parentElement;
          if (p === main) out.push(`<${el.tagName.toLowerCase()} class="${el.getAttribute('class') ?? ''}"> ${Math.round(r.left)}..${Math.round(r.right)}`);
        }
        return out;
      });
      expect(cutOff, 'elements past the screen edge, cut off by <main>').toEqual([]);
    });
  }
});

test('the list above has every page route in the router', { tag: '@smoke' }, async ({ page }) => {
  await page.goto('/home');
  await expect(page.getByRole('main')).toBeVisible();
  const pages = await page.evaluate(() => {
    type R = { path: string; redirect?: unknown; meta: { public?: boolean }; components?: object };
    const app = (document.querySelector('#app') as unknown as { __vue_app__: { config: { globalProperties: { $router: { getRoutes(): R[] } } } } }).__vue_app__;
    return app.config.globalProperties.$router
      .getRoutes()
      .filter((r) => !r.redirect && r.components && !r.path.includes(':') && !r.meta.public)
      .map((r) => r.path);
  });
  expect(pages.filter((p) => p !== '/auth/signin').sort()).toEqual([...routes].sort());
});

test('/ redirects to the gym', { tag: '@smoke' }, async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/gym/);
});

test('unknown routes show not-found', { tag: '@smoke' }, async ({ page }) => {
  await page.goto('/definitely-not-a-page');
  await expect(page.getByRole('main')).toBeVisible();
});
