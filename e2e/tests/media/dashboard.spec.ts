import { expect, test, waitForApi } from '../../fixtures';

// The /media dashboard: what you're on (Now), what's next per type (Up next), and on desktop a side
// panel for the picked item. Quick actions save at once.

type Item = { ID: number; title: string; status: string; progress: number | null };
const planned = async (api: { get: <T>(p: string) => Promise<T> }) =>
  (await api.get<{ items: Item[] }>('/media?status=planned&sort=priority')).items.map((i) => i.title);

test('Up next narrows to a type, ranks within it, and a move keeps the other types in place', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  await api.post('/media', { type: 'book', title: 'Piranesi' });
  await api.post('/media', { type: 'anime', title: 'Dungeon Meshi' });
  await api.post('/media', { type: 'book', title: 'Hyperion' });
  await page.goto('/media');

  const upNext = page.locator('#media-up-next');
  const titles = upNext.locator('a p.font-medium');
  await expect(titles).toHaveText(['Piranesi', 'Dungeon Meshi', 'Hyperion']);
  await upNext.getByRole('button', { name: /Books/ }).click();
  await expect(titles).toHaveText(['Piranesi', 'Hyperion']);
  await expect(upNext.getByText('#2')).toBeVisible();

  test.skip(isMobile, 'the reorder menu is on the Library on touch');
  const saved = waitForApi(page, 'PUT /media/planned/order');
  await upNext.locator('[data-media-id]').filter({ hasText: 'Hyperion' }).hover();
  await page.getByRole('button', { name: 'Reorder Hyperion' }).click();
  await page.getByRole('menuitem', { name: 'Move to top' }).click();
  await saved;
  await expect(titles).toHaveText(['Hyperion', 'Piranesi']);
  expect(await planned(api)).toEqual(['Hyperion', 'Dungeon Meshi', 'Piranesi']);

  // The chip is remembered.
  await page.reload();
  await expect(upNext.getByRole('button', { name: /Books/ })).toHaveAttribute('aria-pressed', 'true');
});

test('Now: step progress and finish from the card', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'tv', title: 'Severance', status: 'in_progress', progress: 6, length: 9 });
  await api.post('/media', { type: 'tv', title: 'Slow Horses' });
  await page.goto('/media');

  await expect(page.getByText('6/9 episodes')).toBeVisible();
  await expect(page.getByText('Next in TV:')).toContainText('Slow Horses');
  let saved = waitForApi(page, 'PATCH /media/:id');
  await page.getByRole('button', { name: '+1 ep on Severance' }).click();
  await saved;
  await expect(page.getByText('7/9 episodes')).toBeVisible();

  saved = waitForApi(page, 'PATCH /media/:id');
  await page.getByRole('button', { name: 'Finish Severance' }).click();
  await saved;
  await expect(page.getByText('Finished Severance', { exact: true })).toBeVisible();
  await expect(page.getByText('Nothing in progress.')).toBeVisible();
  const { items } = await api.get<{ items: Item[] }>('/media?status=completed');
  expect(items).toMatchObject([{ title: 'Severance', progress: 9 }]);
});

test('desktop: an item opens in the side panel, in the URL, and Escape closes it', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  test.skip(isMobile, 'a phone opens the item page instead');
  await api.post('/media', { type: 'book', title: 'Piranesi' });
  await api.post('/media', { type: 'book', title: 'Hyperion' });
  await page.goto('/media');

  await page.locator('#media-up-next').getByText('Hyperion').click();
  await expect(page).toHaveURL(/\?item=\d+/);
  const panel = page.getByRole('region', { name: 'Selected item' });
  await expect(panel.getByRole('heading', { name: 'Hyperion' })).toBeVisible();
  await expect(panel.getByText('#2 of 2 in Want to')).toBeVisible();

  const saved = waitForApi(page, 'PUT /media/planned/order');
  await panel.getByRole('button', { name: 'Move to top' }).click();
  await saved;
  await expect(panel.getByText('#1 of 2 in Want to')).toBeVisible();

  await page.reload();
  await expect(panel.getByRole('heading', { name: 'Hyperion' })).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(panel).toHaveCount(0);
  await expect(page).not.toHaveURL(/item=/);
  await expect(page.getByRole('heading', { name: 'Favourites' })).toBeVisible();
});

test('search filters the dashboard to your matches and offers to add the rest', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'book', title: 'Piranesi' });
  await api.post('/media', { type: 'movie', title: 'Heat', status: 'completed' });
  await page.goto('/media');

  const search = page.getByRole('searchbox', { name: 'Search your list' });
  await search.fill('heat');
  const results = page.getByRole('region', { name: 'Library' });
  await expect(page.getByText('1 match on your list')).toBeVisible();
  await expect(results.getByText('Heat', { exact: true })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Up next' })).toHaveCount(0);
  await expect(page).toHaveURL(/q=heat/);

  await search.fill('nothing like this');
  await expect(results.getByRole('link', { name: 'Add “nothing like this”' })).toBeVisible();

  await search.press('Escape');
  await expect(page.getByRole('heading', { name: 'Up next' })).toBeVisible();
  await expect(page).not.toHaveURL(/q=/);
});

test('the Library bar opens a view in place, and closing it returns to the dashboard', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'book', title: 'Piranesi' });
  await api.post('/media', { type: 'movie', title: 'Heat', status: 'completed' });
  await api.post('/media', { type: 'book', title: 'Hyperion', status: 'completed' });
  await page.goto('/media');

  await page.getByRole('navigation', { name: 'Library' }).getByRole('link', { name: /Completed/ }).click();
  await expect(page).toHaveURL(/\/media\?view=completed$/);
  const library = page.getByRole('region', { name: 'Library' });
  await expect(page.getByText('2 items')).toBeVisible();
  await expect(page.getByRole('group', { name: 'View' }).getByRole('button', { name: /Completed/ })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByRole('heading', { name: 'Up next' })).toHaveCount(0);

  await page.getByRole('button', { name: 'Filters' }).click();
  await page.getByLabel('Type', { exact: true }).selectOption('book');
  await page.keyboard.press('Escape');
  await expect(page).toHaveURL(/view=completed&type=book/);
  await expect(page.getByText('1 item', { exact: true })).toBeVisible();
  await expect(library.getByText('Hyperion', { exact: true })).toBeVisible();

  await page.getByRole('group', { name: 'View' }).getByRole('button', { name: /^All/ }).click();
  await expect(page.getByText('2 items')).toBeVisible(); // the type filter carries across views

  await page.getByRole('button', { name: 'Overview' }).click();
  await expect(page.getByRole('heading', { name: 'Up next' })).toBeVisible();
  await expect(page).toHaveURL(/\/media$/);
});
