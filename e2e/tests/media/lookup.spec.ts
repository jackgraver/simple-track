import type { Locator } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';

// Type and status chips are labels around a visually hidden radio: click the label.
const chip = (dialog: Locator, name: string) => dialog.locator('label').filter({ has: dialog.page().getByRole('radio', { name, exact: true }) });

// Lookup runs the real backend against the fake upstream (fixtures `upstream`): AniList's GraphQL
// request, parsing and error mapping are real, only the third party is replaced.

const FRIEREN = { id: 154587, title: 'Frieren: Beyond Journey', year: 2023, studio: 'Madhouse', episodes: 28, genres: ['Adventure', 'Fantasy'] };

test('search online, pick, add, and it persists', { tag: ['@media'] }, async ({ page, api, upstream }) => {
  upstream.setAniList([FRIEREN]);
  await page.goto('/media');
  await page.getByRole('link', { name: 'Add', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Add media' });
  await dialog.getByLabel('Search by title').fill('frieren');
  const anime = dialog.locator('section').filter({ has: page.getByRole('heading', { name: 'Anime' }) });
  await anime.getByRole('button', { name: /Frieren: Beyond Journey/ }).click();

  await expect(dialog.getByText('Found on AniList')).toBeVisible();
  await expect(dialog.getByText(/28 episodes/)).toBeVisible();

  const saved = waitForApi(page, 'POST /media');
  await dialog.getByRole('button', { name: 'Add to Want to' }).click();
  await saved;
  await expect(dialog).toBeHidden();
  await expect(page).toHaveURL(/\/media$/);

  const { items } = await api.get<{ items: { title: string; source: string; external_id: string; length: number; status: string }[] }>('/media');
  expect(items).toMatchObject([{ title: FRIEREN.title, source: 'anilist', external_id: '154587', length: 28, status: 'planned' }]);
});

test('upstream down: online search says so and adding by hand still works', { tag: ['@media'] }, async ({ page, api, upstream }) => {
  upstream.failAniList(500, 2); // the anime and the manga search
  await page.goto('/media?add');
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Search by title').fill('frieren');
  await expect(dialog.getByText("Couldn't search online for anime and comics.")).toBeVisible();

  await dialog.getByRole('button', { name: /Add by hand/ }).click();
  await expect(dialog.getByRole('textbox', { name: 'Title', exact: true })).toHaveValue('frieren');
  await chip(dialog, 'Anime').click();
  await chip(dialog, 'Completed').click();
  const saved = waitForApi(page, 'POST /media');
  await dialog.getByRole('button', { name: 'Add as Completed' }).click();
  await saved;
  await expect(dialog).toBeHidden();

  const { items } = await api.get<{ items: { title: string; type: string; status: string }[] }>('/media');
  expect(items).toMatchObject([{ title: 'frieren', type: 'anime', status: 'completed' }]);
});

// The catalog is shared: adding something already in it saves that entry instead of re-entering it.
test('a shared catalog entry is saved to your list, not re-created', { tag: ['@media'] }, async ({ page, api }) => {
  const created = await api.post<{ item: { ID: number; media_item_id: number } }>('/media', {
    type: 'movie', title: 'Heat', source: 'tmdb', external_id: 'movie/949', status: 'completed', rating: 4.5,
  });
  await api.delete(`/media/${created.item.ID}`); // off your list, still in the catalog

  await page.goto('/media?add');
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Search by title').fill('heat');
  await expect(dialog.getByRole('heading', { name: 'Movies' })).toBeVisible();
  await dialog.getByRole('button', { name: /Heat/ }).click();
  await expect(dialog.getByText('From the shared catalog')).toBeVisible();
  await dialog.getByRole('button', { name: 'Add to Want to' }).click();
  await expect(dialog).toBeHidden();

  const { items } = await api.get<{ items: { title: string; media_item_id: number; status: string; rating: number | null }[] }>('/media');
  // Same catalog row, but a fresh save: the old rating is gone, status starts at planned.
  expect(items).toMatchObject([{ title: 'Heat', media_item_id: created.item.media_item_id, status: 'planned', rating: null }]);
});

test('something already on your list links to it instead of adding again', { tag: ['@media'] }, async ({ page, api }) => {
  const created = await api.post<{ item: { ID: number } }>('/media', { type: 'movie', title: 'Heat', status: 'planned' });

  await page.goto('/media?add');
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Search by title').fill('heat');
  await expect(dialog.getByRole('heading', { name: 'On your list' })).toBeVisible();
  await dialog.getByRole('button', { name: /Heat/ }).click();
  await expect(dialog.getByText('Already on your list.')).toBeVisible();
  await dialog.getByRole('link', { name: 'Open it' }).click();
  await expect(page).toHaveURL(new RegExp(`/media/${created.item.ID}$`));
});

test('closing by accident keeps the pick for next time', { tag: ['@media'] }, async ({ page, upstream }) => {
  upstream.setAniList([FRIEREN]);
  await page.goto('/media');
  await page.getByRole('link', { name: 'Add', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Add media' });
  await dialog.getByLabel('Search by title').fill('frieren');
  await dialog.getByRole('button', { name: /Frieren: Beyond Journey/ }).click();
  await chip(dialog, 'In progress').click();
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();

  await page.getByRole('link', { name: 'Add', exact: true }).click();
  await expect(dialog.getByText('Found on AniList')).toBeVisible();
  await expect(dialog.getByRole('radio', { name: 'In progress' })).toBeChecked();

  await dialog.getByRole('button', { name: 'Change' }).click();
  await expect(dialog.getByLabel('Search by title')).toHaveValue('frieren');
});

test('/media/new opens the add overlay with its presets', { tag: ['@media'] }, async ({ page }) => {
  await page.goto('/media/new?status=completed&type=book');
  await expect(page).toHaveURL(/\/media\?add=completed&add_type=book$/);
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByRole('radio', { name: 'Book' })).toBeChecked();
});

test('the shared catalog only takes covers from lookup image hosts', { tag: ['@media'] }, async ({ api }) => {
  const res = await api.request.post(`${api.baseUrl}/media`, { data: { type: 'movie', title: 'x', cover_url: 'https://evil.example/p.gif' } });
  expect(res.status()).toBe(400);
});
