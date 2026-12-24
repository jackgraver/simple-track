import { expect, test, waitForApi } from '../../fixtures';
import type { Page } from '@playwright/test';

// Placing: finishing something (or adding it as already completed) asks where it ranks among the
// finished items of its type, by binary search, in an overlay on the current page.

async function answerUntilPlaced(page: Page, truth: string[], item: string, maxAnswers: number) {
  const dialog = page.getByRole('dialog', { name: 'Where does it rank?' });
  for (let asked = 0; ; asked++) {
    await expect(dialog.getByRole('button', { name: 'Done' }).or(dialog.getByRole('button', { name: 'About the same' }))).toBeVisible();
    if (await dialog.getByRole('button', { name: 'Done' }).isVisible()) return asked;
    expect(asked).toBeLessThan(maxAnswers);
    const offered = await dialog.getByRole('button', { name: /^Prefer / }).evaluateAll((b) => b.map((x) => x.getAttribute('aria-label')!));
    expect(offered[0]).toBe(`Prefer ${item}`);
    const winner = truth.indexOf(item) < truth.indexOf(offered[1].replace('Prefer ', '')) ? offered[0] : offered[1];
    const saved = waitForApi(page, 'POST /media/comparisons');
    const refetched = waitForApi(page, 'GET /media/compare/place');
    await dialog.getByRole('button', { name: winner, exact: true }).click();
    await saved;
    await refetched;
  }
}

test('finishing from Now asks where it ranks, starting with one question', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'tv', title: 'The Wire', status: 'completed' });
  await api.post('/media', { type: 'tv', title: 'Severance', status: 'in_progress' });
  await page.goto('/media');

  const saved = waitForApi(page, 'PATCH /media/:id');
  await page.getByRole('button', { name: 'Finish Severance' }).click();
  await saved;
  const dialog = page.getByRole('dialog', { name: 'Where does it rank?' });
  await expect(dialog).toBeVisible();
  await expect(page).toHaveURL(/[?&]place=\d+/);

  expect(await answerUntilPlaced(page, ['The Wire', 'Severance'], 'Severance', 1)).toBe(1);
  await expect(dialog.getByText(/^#2 of 2 /)).toBeVisible();
  await expect(dialog.getByText('At the bottom, below The Wire')).toBeVisible();
  await dialog.getByRole('button', { name: 'Done' }).click();
  await expect(dialog).toBeHidden();
  await expect(page).not.toHaveURL(/place=/);
});

test('adding something as already completed goes on to place it', { tag: ['@media'] }, async ({ page, api, upstream }) => {
  upstream.failAniList(500, 2);
  await api.post('/media', { type: 'anime', title: 'Mushishi', status: 'completed' });
  await page.goto('/media?add');
  const add = page.getByRole('dialog', { name: 'Add media' });
  await add.getByLabel('Search by title').fill('frieren');
  await add.getByRole('button', { name: /Add by hand/ }).click();
  await add.getByLabel('Type', { exact: true }).selectOption('anime');
  await add.getByRole('button', { name: 'Completed', exact: true }).click();
  await add.getByRole('button', { name: 'Add as Completed' }).click();

  const dialog = page.getByRole('dialog', { name: 'Where does it rank?' });
  await expect(dialog).toBeVisible();
  await expect(add).toBeHidden();
  await dialog.getByRole('button', { name: 'Later' }).click();
  await expect(dialog).toBeHidden();
  const { ranking } = await api.get<{ ranking: { unplaced: { title: string }[] } }>('/media/ranking?type=anime');
  expect(ranking.unplaced.map((i) => i.title).sort()).toEqual(['Mushishi', 'frieren']);
});

test('place an older item from the ranking by binary search, with undo', { tag: ['@media'] }, async ({ page, api }) => {
  const ids: Record<string, number> = {};
  for (const title of ['Ava', 'Bea', 'Cal', 'Dee', 'Eli', 'Newbie']) {
    const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title, status: 'completed' });
    ids[title] = item.ID;
  }
  const chain = ['Ava', 'Bea', 'Cal', 'Dee', 'Eli'];
  for (let k = 0; k < chain.length - 1; k++) {
    await api.post('/media/comparisons', { left_id: ids[chain[k]], right_id: ids[chain[k + 1]], outcome: 'left' });
  }

  await page.goto('/media/rank?type=book');
  const unplaced = page.getByRole('region', { name: /Not ranked yet/ });
  await expect(unplaced.locator('li')).toHaveCount(1);
  await unplaced.getByRole('button', { name: /Newbie/ }).click();
  const dialog = page.getByRole('dialog', { name: 'Where does it rank?' });
  await expect(dialog.getByText('Anywhere in 6')).toBeVisible();

  expect(await answerUntilPlaced(page, ['Ava', 'Bea', 'Newbie', 'Cal', 'Dee', 'Eli'], 'Newbie', 3)).toBeLessThanOrEqual(3);
  await expect(dialog.getByText('#3 of 6 books')).toBeVisible();
  await expect(dialog.getByText('Between Bea and Cal')).toBeVisible();

  const undone = waitForApi(page, 'DELETE /media/comparisons/:id');
  await dialog.getByRole('button', { name: 'Undo' }).click();
  await undone;
  await expect(dialog.getByRole('button', { name: 'About the same' })).toBeVisible();
  await expect(dialog.getByText(/^Between #\d and #\d of 6$/)).toBeVisible();
  await dialog.getByRole('button', { name: 'Later' }).click();
  await expect(dialog).toBeHidden();

  const ranked = page.locator('main section').filter({ has: page.getByRole('heading', { name: /^Tier/ }) }).locator('li');
  await expect(ranked).toHaveCount(6);
});
