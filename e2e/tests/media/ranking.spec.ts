import { expect, test, waitForApi } from '../../fixtures';
import { dragReorder } from '../../fixtures/drag';
import type { Page } from '@playwright/test';

async function expectSort(page: Page, value: string) {
  await page.getByRole('button', { name: 'Filters' }).click();
  await expect(page.getByLabel('Sort by')).toHaveValue(value);
  await page.keyboard.press('Escape');
}

// The Library's "Want to" (planned) view is a ranked list: new saves go to the bottom, the view opens
// in priority order, and the card menu moves an item (the only control on touch; desktop also
// drags). The view and sort are remembered across a reload and a visit to an item.

test('rank the Want to list from the card menu, and the order persists', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'movie', title });
  }
  await page.goto('/media/library');
  await page.getByRole('button', { name: /Want to/ }).click();
  await expectSort(page, 'priority');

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

  // The view and sort are remembered: reload, or open an item's page and come back.
  await page.reload();
  await expect(page.getByRole('button', { name: /Want to/ })).toHaveAttribute('aria-pressed', 'true');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);
  await titles.first().click();
  if (!isMobile) await page.getByRole('link', { name: /Open full page/ }).click(); // desktop opens the side panel first
  await page.getByRole('button', { name: 'Back', exact: true }).last().click(); // the form's Back (phones also have one in the header)
  await expect(page).toHaveURL(/\/media\/library/);
  await expectSort(page, 'priority');
  await expect(titles).toHaveText(['Charlie', 'Alpha', 'Bravo']);

  // Search results come back by relevance, so they carry no ranks to show or move.
  await page.getByLabel('Search title or creator').fill('Bravo');
  await expect(titles).toHaveText(['Bravo']);
  await expect(page.getByRole('button', { name: 'Reorder Bravo' })).toHaveCount(0);
});

// Drag picks a card up (mouse, or a long-press on touch), the others slide aside, and the drop saves.
test('drag a card to rank it, and the order persists', { tag: ['@media'] }, async ({ page, api, isMobile }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'movie', title });
  }
  await page.goto('/media/library');
  await page.getByRole('button', { name: /Want to/ }).click();
  const titles = page.locator('main section a p.font-medium');
  await expect(titles).toHaveText(['Alpha', 'Bravo', 'Charlie']);

  // Mobile shows two cards a row: drop on the neighbour so the drag stays clear of the auto-scroll edge.
  const card = (title: string) => page.locator('main section > div').filter({ hasText: title });
  const saved = waitForApi(page, 'PUT /media/planned/order');
  await dragReorder(page, card('Alpha'), card(isMobile ? 'Bravo' : 'Charlie'), isMobile);
  await saved;

  const expected = isMobile ? ['Bravo', 'Alpha', 'Charlie'] : ['Bravo', 'Charlie', 'Alpha'];
  await expect(titles).toHaveText(expected);
  await expect(page).toHaveURL(/\/media\/library$/); // the drop isn't a click on the card's link
  await expect(page.getByText(`Alpha moved to number ${expected.indexOf('Alpha') + 1}`)).toBeAttached();
  const { items } = await api.get<{ items: { title: string }[] }>('/media?status=planned&sort=priority');
  expect(items.map((i) => i.title)).toEqual(expected);
});
