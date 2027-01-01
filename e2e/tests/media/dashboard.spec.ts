import { expect, test, waitForApi } from '../../fixtures';

// The /media dashboard: what you're on (Now), what's next per type (Up next), and on desktop a side
// panel for the picked item. Quick actions save at once.

type Item = { ID: number; title: string; status: string; progress: number | null };
const planned = async (api: { get: <T>(p: string) => Promise<T> }) =>
  (await api.get<{ items: Item[] }>('/media?status=planned&sort=priority')).items.map((i) => i.title);

// The reorder menu is on the Library on touch, and a phone opens the item page instead of the panel.
test('Up next narrows to a type and ranks within it; an item opens in the side panel', { tag: ['@desktop-only', '@media'] }, async ({ page, api }) => {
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

  let saved = waitForApi(page, 'PUT /media/planned/order');
  await upNext.locator('[data-media-id]').filter({ hasText: 'Hyperion' }).hover();
  await page.getByRole('button', { name: 'Reorder Hyperion' }).click();
  await page.getByRole('menuitem', { name: 'Move to top' }).click();
  await saved;
  await expect(titles).toHaveText(['Hyperion', 'Piranesi']);
  expect(await planned(api)).toEqual(['Hyperion', 'Dungeon Meshi', 'Piranesi']); // the anime kept its place

  await titles.filter({ hasText: 'Piranesi' }).click();
  await expect(page).toHaveURL(/\?item=\d+/);
  const panel = page.getByRole('region', { name: 'Selected item' });
  await expect(panel.getByText('#3 of 3 in Want to')).toBeVisible();
  saved = waitForApi(page, 'PUT /media/planned/order');
  await panel.getByRole('button', { name: 'Move to top' }).click();
  await saved;
  await expect(panel.getByText('#1 of 3 in Want to')).toBeVisible();

  // The panel is in the URL, and the chip is remembered.
  await page.reload();
  await expect(panel.getByRole('heading', { name: 'Piranesi' })).toBeVisible();
  await expect(upNext.getByRole('button', { name: /Books/ })).toHaveAttribute('aria-pressed', 'true');
  await expect(titles).toHaveText(['Piranesi', 'Hyperion']);
  await page.keyboard.press('Escape');
  await expect(panel).toHaveCount(0);
  await expect(page).not.toHaveURL(/item=/);
});

test('Now: step progress and finish from the card, then answer where it ranks', { tag: ['@phone-only', '@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'tv', title: 'The Wire', status: 'completed' });
  await api.post('/media', { type: 'tv', title: 'Severance', status: 'in_progress', progress: 6, length: 9 });
  await api.post('/media', { type: 'tv', title: 'Slow Horses' });
  await api.post('/media', { type: 'book', title: 'Dune', status: 'in_progress' });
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
  const dialog = page.getByRole('dialog', { name: 'Where does it rank?' });
  await expect(page).toHaveURL(/[?&]place=\d+/);
  await dialog.getByRole('button', { name: 'Prefer The Wire' }).click();
  await expect(dialog.getByText(/^#2 of 2 /)).toBeVisible();
  await expect(dialog.getByText('At the bottom, below The Wire')).toBeVisible();
  await dialog.getByRole('button', { name: 'Done' }).click();
  await expect(dialog).toBeHidden();
  await expect(page).not.toHaveURL(/place=/);

  // The only finished book has nothing to rank against, so finishing it just says so.
  await page.getByRole('button', { name: 'Finish Dune' }).click();
  await expect(page.getByText('Finished Dune', { exact: true })).toBeVisible();

  await page.reload();
  await expect(page.getByText('Nothing in progress.')).toBeVisible();
  const { items } = await api.get<{ items: Item[] }>('/media?status=completed');
  expect(items.find((i) => i.title === 'Severance')).toMatchObject({ progress: 9 });
});

test('find things: search the list, then open and filter a Library view in place', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'book', title: 'Piranesi' });
  await api.post('/media', { type: 'movie', title: 'Heat', status: 'completed' });
  await api.post('/media', { type: 'book', title: 'Hyperion', status: 'completed' });
  await page.goto('/media');
  const upNext = page.getByRole('heading', { name: 'Up next' });
  const library = page.getByRole('region', { name: 'Library' });

  const search = page.getByRole('searchbox', { name: 'Search your list' });
  await search.fill('heat');
  await expect(page.getByText('1 match on your list')).toBeVisible();
  await expect(library.getByText('Heat', { exact: true })).toBeVisible();
  await expect(upNext).toHaveCount(0);
  await expect(page).toHaveURL(/q=heat/);
  await search.fill('nothing like this');
  await expect(library.getByRole('link', { name: 'Add “nothing like this”' })).toBeVisible();
  await search.press('Escape');
  await expect(upNext).toBeVisible();
  await expect(page).not.toHaveURL(/q=/);

  await page.getByRole('navigation', { name: 'Library' }).getByRole('link', { name: /Completed/ }).click();
  await expect(page).toHaveURL(/\/media\?view=completed$/);
  await expect(page.getByText('2 items')).toBeVisible();
  await expect(upNext).toHaveCount(0);
  await page.getByRole('button', { name: 'Filters' }).click();
  await page.getByLabel('Type', { exact: true }).selectOption('book');
  await page.keyboard.press('Escape');
  await expect(page).toHaveURL(/view=completed&type=book/);
  await expect(page.getByText('1 item', { exact: true })).toBeVisible();
  await expect(library.getByText('Hyperion', { exact: true })).toBeVisible();

  // The ranking is one tap away in the header, on the type being looked at.
  await page.getByRole('link', { name: 'Ranking', exact: true }).click();
  await expect(page).toHaveURL(/\/media\/rank\?type=book$/);
  await expect(page.getByRole('heading', { name: 'Ranking', exact: true })).toBeVisible();
  await page.goBack();

  await page.getByRole('group', { name: 'View' }).getByRole('button', { name: /^All/ }).click();
  await expect(page.getByText('2 items')).toBeVisible(); // the type filter carries across views

  await page.getByRole('button', { name: 'Overview' }).click();
  await expect(upNext).toBeVisible();
  await expect(page).toHaveURL(/\/media$/);
});
