import type { Locator, Page } from '@playwright/test';
import { expect, feedbackGone, test, waitForApi } from '../../fixtures';

// Lookup runs the real backend against the fake upstream (fixtures `upstream`): AniList's GraphQL
// request, parsing and error mapping are real, only the third party is replaced. The add flow works
// the same on desktop, so these run on a phone only.

const FRIEREN = { id: 154587, title: 'Frieren: Beyond Journey', year: 2023, studio: 'Madhouse', episodes: 28, genres: ['Adventure', 'Fantasy'] };

/** The dialog stays open for a moment on "Added"; skip that. */
async function addedAndClosed(page: Page, dialog: Locator) {
  await expect(dialog.getByRole('button', { name: 'Added' })).toBeVisible();
  await feedbackGone(page);
  await expect(dialog).toBeHidden();
}

test.describe('media: add', { tag: ['@phone-only', '@media'] }, () => {
  test('search online and pick; closing by accident keeps the pick; add', async ({ page, api, upstream }) => {
    upstream.setAniList([FRIEREN]);
    await page.goto('/media');
    await page.getByRole('link', { name: 'Add', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Add media' });
    await dialog.getByLabel('Search by title').fill('frieren');
    const anime = dialog.locator('section').filter({ has: page.getByRole('heading', { name: 'Anime' }) });
    await anime.getByRole('button', { name: /Frieren: Beyond Journey/ }).click();
    await expect(dialog.getByText('Found on AniList')).toBeVisible();
    await dialog.getByRole('button', { name: 'In progress', exact: true }).click();
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();

    await page.getByRole('link', { name: 'Add', exact: true }).click();
    await expect(dialog.getByText('Found on AniList')).toBeVisible();
    await expect(dialog.getByText(/28 episodes/)).toBeVisible();
    await expect(dialog.getByRole('button', { name: 'In progress', exact: true })).toHaveAttribute('aria-pressed', 'true');
    const saved = waitForApi(page, 'POST /media');
    await dialog.getByRole('button', { name: 'Add as In progress' }).click();
    await saved;
    await addedAndClosed(page, dialog);
    await expect(page).toHaveURL(/\/media$/);

    await page.reload();
    await expect(page.getByText(FRIEREN.title).first()).toBeVisible();
    const { items } = await api.get<{ items: object[] }>('/media');
    expect(items).toMatchObject([{ title: FRIEREN.title, source: 'anilist', external_id: '154587', length: 28, status: 'in_progress' }]);
  });

  test('upstream down: add by hand as completed, from the /media/new link, then offered a place in the ranking', { tag: ['@smoke'] }, async ({ page, api, upstream }) => {
    await api.post('/media', { type: 'anime', title: 'Mushishi', status: 'completed' });
    upstream.failAniList(500, 2); // the anime and the manga search, whatever the filter
    await page.goto('/media/new?status=completed&type=anime');
    await expect(page).toHaveURL(/\/media\?add=completed&add_type=anime$/);
    const dialog = page.getByRole('dialog', { name: 'Add media' });
    await expect(dialog.getByLabel('Search in')).toHaveValue('anime');
    await dialog.getByLabel('Search by title').fill('frieren');
    await expect(dialog.getByText("Couldn't search online for anime.")).toBeVisible();

    await dialog.getByRole('button', { name: /Add by hand/ }).click();
    await expect(dialog.getByRole('textbox', { name: 'Title', exact: true })).toHaveValue('frieren');
    const saved = waitForApi(page, 'POST /media');
    await dialog.getByRole('button', { name: 'Add as Completed' }).click();
    await saved;
    await addedAndClosed(page, dialog);

    const place = page.getByRole('dialog', { name: 'Where does it rank?' });
    await expect(place).toBeVisible();
    await place.getByRole('button', { name: 'Later' }).click();
    await expect(place).toBeHidden();
    const { ranking } = await api.get<{ ranking: { unplaced: { title: string }[] } }>('/media/ranking?type=anime');
    expect(ranking.unplaced.map((i) => i.title).sort()).toEqual(['Mushishi', 'frieren']);
  });

  // The catalog is shared: adding something already in it saves that entry instead of re-entering it.
  test('a shared catalog entry is saved to your list, not re-created; once on it, it links to it', async ({ page, api }) => {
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
    await addedAndClosed(page, dialog);
    type Item = { ID: number; title: string; media_item_id: number; status: string; rating: number | null };
    const { items } = await api.get<{ items: Item[] }>('/media');
    // Same catalog row, but a fresh save: the old rating is gone, status starts at planned.
    expect(items).toMatchObject([{ title: 'Heat', media_item_id: created.item.media_item_id, status: 'planned', rating: null }]);

    await page.goto('/media?add');
    await dialog.getByLabel('Search by title').fill('heat');
    await expect(dialog.getByRole('heading', { name: 'On your list' })).toBeVisible();
    await dialog.getByRole('button', { name: /Heat/ }).click();
    await expect(dialog.getByText('Already on your list.')).toBeVisible();
    await dialog.getByRole('link', { name: 'Open it' }).click();
    await expect(page).toHaveURL(new RegExp(`/media/${items[0].ID}$`));
  });
});
