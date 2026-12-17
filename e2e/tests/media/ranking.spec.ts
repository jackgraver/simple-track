import { expect, test, waitForApi } from '../../fixtures';
import { dragReorder } from '../../fixtures/drag';
import type { Page } from '@playwright/test';

async function expectSort(page: Page, value: string) {
  await page.getByRole('button', { name: 'Filters' }).click();
  await expect(page.getByLabel('Sort by')).toHaveValue(value);
  await page.keyboard.press('Escape');
}

// The Library's "Want to" (planned) view, /media's browse mode, is a ranked list: new saves go to the
// bottom, the view opens in priority order, and the card menu moves an item (the only control on
// touch; desktop also drags). The view and sort live in the URL, so a reload and a visit to an item keep them.

test('rank the Want to list from the card menu, and the order persists', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'movie', title });
  }
  await page.goto('/media/library'); // the old address lands on /media's browse mode
  const library = page.getByRole('region', { name: 'Library' });
  await page.getByRole('group', { name: 'View' }).getByRole('button', { name: /Want to/ }).click();
  await expect(page).toHaveURL(/\/media\?view=planned$/);
  await expectSort(page, 'priority');

  const titles = library.locator('a p.font-medium');
  await expect(titles).toHaveText(['Alpha', 'Bravo', 'Charlie']);

  const saved = waitForApi(page, 'PUT /media/planned/order');
  await page.getByRole('button', { name: 'Reorder Charlie' }).click();
  await page.getByRole('menuitem', { name: 'Move to top' }).click();
  await saved;
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);
  await expect(page.getByText('Charlie moved to number 1')).toBeAttached(); // screen-reader announcement

  const { items } = await api.get<{ items: { title: string }[] }>('/media?status=planned&sort=priority');
  expect(items.map((i) => i.title)).toEqual(['Charlie', 'Alpha', 'Bravo']);

  // The view and sort are remembered: reload, or open an item's page and come back.
  await page.reload();
  await expect(page.getByRole('group', { name: 'View' }).getByRole('button', { name: /Want to/ })).toHaveAttribute('aria-pressed', 'true');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);
  await titles.first().click();
  if (!isMobile) await page.getByRole('link', { name: /Open full page/ }).click(); // desktop opens the side panel first
  await page.getByRole('button', { name: 'Back', exact: true }).last().click(); // the form's Back (phones also have one in the header)
  await expect(page).toHaveURL(/\/media\?view=planned/);
  await expectSort(page, 'priority');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);

  // Search results come back by relevance, so they carry no ranks to show or move.
  await page.getByRole('searchbox', { name: 'Search your list' }).fill('Bravo');
  await expect(titles).toHaveText(['Bravo']);
  await expect(page.getByRole('button', { name: 'Reorder Bravo' })).toHaveCount(0);
});

// Drag picks a card up (mouse, or a long-press on touch), the others slide aside, and the drop saves.
test('drag a card to rank it, and the order persists', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'movie', title });
  }
  await page.goto('/media?view=planned');
  const library = page.getByRole('region', { name: 'Library' });
  const titles = library.locator('a p.font-medium');
  await expect(titles).toHaveText(['Alpha', 'Bravo', 'Charlie']);

  // Drop on the neighbour on a phone so the drag stays clear of the auto-scroll edge.
  const card = (title: string) => library.locator('[data-media-id]').filter({ hasText: title });
  const saved = waitForApi(page, 'PUT /media/planned/order');
  await dragReorder(page, card('Alpha'), card(isMobile ? 'Bravo' : 'Charlie'), isMobile);
  await saved;

  const expected = isMobile ? ['Bravo', 'Alpha', 'Charlie'] : ['Bravo', 'Charlie', 'Alpha'];
  await expect(titles).toHaveText(expected);
  await expect(page).toHaveURL(/\/media\?view=planned$/); // the drop isn't a click on the card's link
  await expect(page.getByText(`Alpha moved to number ${expected.indexOf('Alpha') + 1}`)).toBeAttached();
  const { items } = await api.get<{ items: { title: string }[] }>('/media?status=planned&sort=priority');
  expect(items.map((i) => i.title)).toEqual(expected);
});
