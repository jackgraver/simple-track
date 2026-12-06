import { expect, test, waitForApi } from '../../fixtures';

// "Want to" (planned) is a ranked list: new saves go to the bottom, the tab opens in priority
// order, and the card menu moves an item (the only control on touch; desktop also drags). The tab
// and sort are remembered across a reload and a visit to an item.

test('rank the Want to list from the card menu, and the order persists', { tag: ['@media'] }, async ({ page, api }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'movie', title });
  }
  await page.goto('/media');
  await page.getByRole('button', { name: /Want to/ }).click();
  await expect(page.getByLabel('Sort by')).toHaveValue('priority');

  const titles = page.locator('main section a p.font-medium');
  await expect(titles).toHaveText(['Alpha', 'Bravo', 'Charlie']);

  const saved = waitForApi(page, 'PUT /media/planned/order');
  await page.getByRole('button', { name: 'Reorder Charlie' }).click();
  await page.getByRole('menuitem', { name: 'Move to top' }).click();
  await saved;
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);
  await expect(page.getByText('Charlie moved to number 1')).toBeAttached(); // screen-reader announcement

  const { items } = await api.get<{ items: { title: string }[] }>('/media?status=planned&sort=priority');
  expect(items.map((i) => i.title)).toEqual(['Charlie', 'Alpha', 'Bravo']);

  // The tab and sort are remembered: reload, or open an item and come back.
  await page.reload();
  await expect(page.getByRole('button', { name: /Want to/ })).toHaveAttribute('aria-pressed', 'true');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);
  await titles.first().click();
  await page.getByRole('link', { name: 'Back' }).click();
  await expect(page.getByLabel('Sort by')).toHaveValue('priority');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);

  // Search results come back by relevance, so they carry no ranks to show or move.
  await page.getByLabel('Search title or creator').fill('Bravo');
  await expect(titles).toHaveText(['Bravo']);
  await expect(page.getByRole('button', { name: 'Reorder Bravo' })).toHaveCount(0);
});
