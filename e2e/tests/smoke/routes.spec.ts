import type { Page } from '@playwright/test';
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

/** One test opens all of a module's pages: with a test per page, half the time was setup. */
const modules = [...new Set(routes.map((route) => route.split('/')[1]))].map(
  (name) => [name, routes.filter((route) => route.split('/')[1] === name)] as const,
);

/** Moves to `route` as a link in the app would, and waits for the page to be shown. */
const push = (page: Page, route: string) =>
  page.evaluate(async (to) => {
    type App = { config: { globalProperties: { $router: { push(to: string): Promise<unknown> } } } };
    await (document.querySelector('#app') as unknown as { __vue_app__: App }).__vue_app__.config.globalProperties.$router.push(to);
  }, route);

/** Opens each page in turn, and names the page when one logs an error or answers 5xx. */
async function openEach(page: Page, pages: string[], open: (route: string) => Promise<unknown>, check?: (route: string) => Promise<void>) {
  const problems: string[] = [];
  page.on('console', (m) => m.type() === 'error' && problems.push(m.text()));
  page.on('pageerror', (e) => problems.push(e.message));
  page.on('response', (r) => r.status() >= 500 && problems.push(`HTTP ${r.status()} ${r.url()}`));
  for (const route of pages) {
    await test.step(route, async () => {
      await open(route);
      await expect(page.getByRole('main')).toBeVisible();
      await pageSettled(page); // so a 5xx is seen
      await expect(page).toHaveURL(new RegExp(`${route}(\\?|$)`));
      await check?.(route);
      expect(problems, `errors on ${route}`).toEqual([]);
    });
  }
}

// A fresh load of every page. The 360px tests below open every page on a phone.
for (const [name, pages] of modules) {
  test(`${name}: every page renders`, { tag: ['@desktop-only', '@smoke'] }, async ({ page }) => {
    await openEach(page, pages, (route) => page.goto(route));
  });
}

// A phone-width check, moving between pages inside the app.
test.describe('at 360px, light theme', { tag: ['@phone-only'] }, () => {
  test.use({ viewport: { width: 360, height: 780 } });

  for (const [name, pages] of modules) {
    test(`${name}: every page renders with no horizontal overflow`, { tag: '@smoke' }, async ({ page }) => {
      await page.addInitScript(() => localStorage.setItem('st:theme', 'light'));
      let loaded = false;
      const open = async (route: string) => {
        await (loaded ? push(page, route) : page.goto(route));
        loaded = true;
      };
      await openEach(page, pages, open, async (route) => {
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
        expect(cutOff, `${route}: elements past the screen edge, cut off by <main>`).toEqual([]);
      });
    });
  }
});

test('the list above has every page route in the router', { tag: ['@desktop-only', '@smoke'] }, async ({ page }) => {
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

test('/ redirects to the gym, an unknown route shows not-found', { tag: ['@desktop-only', '@smoke'] }, async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/gym/);
  await page.goto('/definitely-not-a-page');
  await expect(page.getByRole('main').getByText('Page not found')).toBeVisible();
});
