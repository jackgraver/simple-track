import type { Page } from '@playwright/test';
import { expect, pageSettled, test, waitForApi, type User } from '../../fixtures';

// Looking at and changing someone else's data: dev (`api`, `db`) shares, bob switches to them. The
// person picked lives in memory, so tests move between pages in the app instead of reloading.

const switcher = (page: Page) => page.getByRole('button', { name: /Switch person$/ });

async function switchTo(page: Page, name: string) {
  await switcher(page).click();
  await page.getByRole('menuitem', { name }).click();
}

/** Go to `path` without a reload, as a link in the app would. */
async function visit(page: Page, path: string) {
  await page.evaluate((to) => {
    history.pushState({}, '', to);
    dispatchEvent(new PopStateEvent('popstate', { state: {} }));
  }, path);
  await expect(page).toHaveURL(path);
}

const gate = (page: Page) => page.getByText("You can't change this");

test.describe('person switcher', { tag: ['@sharing'] }, () => {
  let bob: User;
  let me: number;

  test.beforeEach(async ({ api, users }) => {
    bob = await users.create('bob');
    me = await api.myId();
  });

  test('is only there once someone shares the module', async ({ api }) => {
    await bob.page.goto('/diet');
    await expect(bob.page.getByRole('heading', { name: 'Meals' })).toBeVisible();
    await expect(switcher(bob.page)).toHaveCount(0);
    await api.setGrant(bob.id, 'diet', 'read');
    await bob.page.reload();
    await expect(switcher(bob.page)).toBeVisible();
    await visit(bob.page, '/media');
    await expect(switcher(bob.page)).toHaveCount(0);
  });

  test('a grant does nothing while the owner has the feature off', async ({ api, page }) => {
    // bob shares here: dev is an admin, and admins have every feature.
    await bob.api.setGrant(me, 'media', 'read');
    await page.goto('/media');
    await expect(switcher(page)).toBeVisible();

    await api.put(`/admin/users/${bob.id}/features/media`, { value: 'off' });
    const grants = waitForApi(page, 'GET /sharing/grants');
    await page.reload();
    await grants;
    await expect(page.getByRole('heading', { name: 'Media', exact: true })).toBeVisible();
    await expect(switcher(page)).toHaveCount(0);

    await api.put(`/admin/users/${bob.id}/features/media`, { value: 'on' });
    await page.reload();
    await expect(switcher(page)).toBeVisible();
  });

  test('read access shows their day without ways to change it', async ({ api }) => {
    const { food } = await api.createFood({ name: 'Shared oats' });
    await api.logCatalogueMeal("Dev's breakfast", [{ food_id: food.ID, amount: 100 }]);
    await api.setGrant(bob.id, 'diet', 'read');
    const { page } = bob;

    await page.goto('/diet');
    await expect(page.getByText("Dev's breakfast")).toHaveCount(0);
    await switchTo(page, 'dev');
    await expect(page.getByText("Dev's breakfast").first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Log meal' })).toHaveCount(0);
    await expect(page.getByRole('link', { name: 'Edit plan' })).toHaveCount(0);

    for (const path of ['/diet/log', '/diet/edit-planned', '/diet/water-presets', '/diet/targets']) {
      await visit(page, path);
      await expect(gate(page), path).toBeVisible();
    }
    await page.getByRole('button', { name: 'Switch to yours' }).click();
    await expect(gate(page)).toHaveCount(0);
    await visit(page, '/diet');
    await expect(page.getByText("Dev's breakfast")).toHaveCount(0);
  });

  test("their water goal shows in the viewer's own unit", async ({ api }) => {
    await api.saveWaterSettings({ goal_oz: 100, display_unit: 'oz' });
    await bob.api.saveWaterSettings({ goal_oz: 50, display_unit: 'ml' });
    await api.setGrant(bob.id, 'diet', 'read');
    const { page } = bob;
    await page.goto('/diet');
    await expect(page.getByText('0 / 1478.7 ml')).toBeVisible();
    await switchTo(page, 'dev');
    await expect(page.getByText('0 / 2957.4 ml')).toBeVisible();
  });

  test('every shared page works read only', async ({ api }) => {
    await api.put(`/admin/users/${bob.id}/features/finances`, { value: 'on' });
    const account = await api.createAccount({ name: 'Dev chequing', opening_balance: 1200 });
    await api.saveWeight('2026-01-15', 180);
    for (const node of ['diet', 'gym', 'tracking', 'finances', 'media']) await api.setGrant(bob.id, node, 'read');
    const { page } = bob;
    const refused: string[] = [];
    page.on('response', (r) => {
      if (r.url().includes('/api/') && r.status() >= 400) refused.push(`${r.status()} ${r.request().method()} ${r.url()}`);
    });
    const pages: [start: string, others: string[], change: RegExp][] = [
      ['/diet', ['/diet/saved-meals'], /^(New meal|Quick log|More actions)/],
      ['/gym', ['/gym/plans', '/gym/progression'], /^(New routine|Make active|Program actions|Start|Change workout|Train anyway)/],
      ['/gym/weight', [], /^(Import|Save|Delete)$/],
      ['/gym/steps', [], /^Save$/],
      ['/finances', ['/finances/rules', `/finances/accounts/${account.ID}`], /^(Add |Update|Record balance|Delete|Archive account|Edit|Set$|Rules|My room|Custom type)/],
      ['/media', ['/media?view=all', '/media/rank', '/media/rank?view=history'], /^(Add|Finish|Reorder|Compare)/],
    ];
    for (const [start, others, change] of pages) {
      await visitOrOpen(page, start);
      await expect(switcher(page)).toBeVisible();
      await pageSettled(page); // a menu opened while the page is still changing closes with the old header
      await switchTo(page, 'dev');
      await expect(page.getByRole('button', { name: /^Showing dev’s .* Switch person$/ })).toBeVisible();
      for (const path of [start, ...others]) {
        await visit(page, path);
        await pageSettled(page);
        // Every page says whose data it is: the switcher, or a line above pages without one.
        await expect(switcher(page).or(page.getByRole('main').getByText(/^dev’s /)), path).toBeVisible();
        await expect(page.getByRole('main').getByRole('button', { name: change }), path).toHaveCount(0);
        await expect(page.getByRole('main').getByRole('link', { name: change }), path).toHaveCount(0);
        await expect(page.getByRole('alert'), path).toHaveCount(0);
      }
    }
    await expect(page.getByText('Dev chequing')).toHaveCount(0);
    expect(refused).toEqual([]);
  });

  test('write access logs into their data, not yours', async ({ api, db }) => {
    await api.setGrant(bob.id, 'tracking', 'write');
    const { page } = bob;
    await page.goto('/gym/steps');
    await switchTo(page, 'dev');
    await expect(page.getByRole('button', { name: /^Showing dev’s/ })).toBeVisible();
    await page.getByLabel('Steps', { exact: true }).fill('4321');
    const saved = waitForApi(page, 'POST /tracking/steps');
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await saved;
    const { rows } = await db.query('SELECT user_id::int, logged_by::int, steps::int FROM step_logs WHERE steps = 4321');
    expect(rows).toEqual([{ user_id: me, logged_by: bob.id, steps: 4321 }]);
  });

  test('a meal being typed for yourself is not carried into theirs', async ({ api }) => {
    await api.createFood({ name: 'Shared oats' });
    await api.setGrant(bob.id, 'diet', 'write');
    const { page } = bob;
    const drafts = () => page.evaluate(() => Object.keys(sessionStorage).filter((k) => k.includes('logmeal-draft')));
    await page.goto('/diet');
    await expect(switcher(page)).toBeVisible();
    await visit(page, '/diet/log?type=log');
    await page.getByRole('textbox', { name: /meal name/i }).fill('My lunch');
    await expect.poll(drafts).toEqual([`st:u:${bob.id}:diet:logmeal-draft:v2:log`]);

    await visit(page, '/diet');
    await switchTo(page, 'dev');
    await expect(page.getByRole('button', { name: /^Showing dev’s/ })).toBeVisible();
    await visit(page, '/diet/log?type=log');
    await expect(page.getByRole('textbox', { name: /meal name/i })).not.toHaveValue('My lunch');
  });

  test.describe('revoked while looking', () => {
    test.use({ allowedErrors: [/403/] });

    test('goes back to your own data and says so', async ({ api }) => {
      await api.setGrant(bob.id, 'tracking', 'read');
      const { page } = bob;
      await page.goto('/gym/weight');
      // The page's one request: anything still running when the grant goes would be refused halfway.
      const theirs = waitForApi(page, 'GET /tracking/weight');
      await switchTo(page, 'dev');
      await theirs;
      await expect(page.getByRole('button', { name: /^Showing dev’s/ })).toBeVisible();
      await api.setGrant(bob.id, 'tracking', 'inherit');
      await visit(page, '/gym/steps');
      await expect(page.getByText('dev isn’t sharing Weight & steps with you any more').first()).toBeVisible();
      await expect(switcher(page)).toHaveCount(0);
      await expect(page.getByLabel('Steps', { exact: true })).toBeVisible();
    });
  });
});

/** The first page is a real load; later ones keep the app (and the people picked) alive. */
async function visitOrOpen(page: Page, path: string) {
  if (page.url() === 'about:blank') await page.goto(path);
  else await visit(page, path);
}
