import { expect, test, waitForApi } from '../../fixtures';

// Pairwise preferences: the Compare view asks about two completed items of one type, the answers
// rank them, and History can change or delete an answer.

test('answer pairs, see the ranking, and revisit an answer', { tag: ['@media'] }, async ({ page, api }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'book', title, status: 'completed' });
  }
  await api.post('/media', { type: 'book', title: 'Planned', status: 'planned' });
  await page.goto('/media/rank?type=book');

  // Always prefer Alpha when it's offered, else whatever is on the left.
  for (let i = 0; i < 4; i++) {
    await expect(page.getByRole('button', { name: 'About the same' })).toBeEnabled();
    const offered = await page.getByRole('button', { name: /^Prefer / }).evaluateAll((b) => b.map((x) => x.getAttribute('aria-label')!));
    expect(offered).not.toContain('Prefer Planned');
    const saved = waitForApi(page, 'POST /media/comparisons');
    await page.getByRole('button', { name: offered.find((n) => n === 'Prefer Alpha') ?? offered[0], exact: true }).click();
    await saved;
    await expect(page.getByRole('button', { name: 'Undo' })).toBeVisible();
  }

  await page.getByRole('button', { name: 'Ranking' }).click();
  await expect(page.getByText('From 4 answers.')).toBeVisible();
  const rows = page.locator('main li');
  await expect(rows).toHaveCount(3);
  await expect(rows.first()).toContainText('Alpha');

  await page.getByRole('button', { name: 'History' }).click();
  await expect(page.locator('main li')).toHaveCount(4);
  const first = page.locator('main li').first();
  const changed = waitForApi(page, 'PATCH /media/comparisons/:id');
  await first.getByRole('button', { name: /^Change answer/ }).click();
  await page.getByRole('menuitem', { name: 'About the same' }).click();
  await changed;
  await expect(first).toContainText('About the same');

  const deleted = waitForApi(page, 'DELETE /media/comparisons/:id');
  await first.getByRole('button', { name: /^Change answer/ }).click();
  await page.getByRole('menuitem', { name: 'Delete answer' }).click();
  await deleted;
  await expect(page.locator('main li')).toHaveCount(3);

  const { ranking } = await api.get<{ ranking: { comparisons: number } }>('/media/ranking?type=book');
  expect(ranking.comparisons).toBe(3);
});

test('a type with fewer than two completed items has nothing to compare', { tag: ['@media'] }, async ({ page, api }) => {
  await api.post('/media', { type: 'game', title: 'Solo', status: 'completed' });
  await page.goto('/media/rank?type=game');
  await expect(page.getByText('Finish two game items to compare them')).toBeVisible();
});

test('place a new item into the ranking by binary search', { tag: ['@media'] }, async ({ page, api }) => {
  const ids: Record<string, number> = {};
  for (const title of ['Ava', 'Bea', 'Cal', 'Dee', 'Eli', 'Newbie']) {
    const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title, status: 'completed' });
    ids[title] = item.ID;
  }
  const chain = ['Ava', 'Bea', 'Cal', 'Dee', 'Eli'];
  for (let k = 0; k < chain.length - 1; k++) {
    await api.post('/media/comparisons', { left_id: ids[chain[k]], right_id: ids[chain[k + 1]], outcome: 'left' });
  }
  const truth = ['Ava', 'Bea', 'Newbie', 'Cal', 'Dee', 'Eli'];

  await page.goto('/media/rank?type=book&view=ranking');
  const unplaced = page.getByRole('region', { name: /Not ranked yet/ });
  await expect(unplaced.locator('li')).toHaveCount(1);
  await unplaced.getByRole('button', { name: /Newbie/ }).click();
  await expect(page.getByRole('heading', { name: 'Place in ranking' })).toBeVisible();
  await expect(page.getByText('Anywhere in 6')).toBeVisible();

  let asked = 0;
  while (!(await page.getByText('#3 of 6 books').isVisible())) {
    await expect(page.getByRole('button', { name: 'About the same' })).toBeEnabled();
    const offered = await page.getByRole('button', { name: /^Prefer / }).evaluateAll((b) => b.map((x) => x.getAttribute('aria-label')!));
    expect(offered[0]).toBe('Prefer Newbie');
    const opponent = offered[1].replace('Prefer ', '');
    const winner = truth.indexOf('Newbie') < truth.indexOf(opponent) ? offered[0] : offered[1];
    const saved = waitForApi(page, 'POST /media/comparisons');
    const refetched = waitForApi(page, 'GET /media/compare/place');
    await page.getByRole('button', { name: winner, exact: true }).click();
    await saved;
    await refetched;
    asked++;
    expect(asked).toBeLessThanOrEqual(3);
  }
  await expect(page.getByText('Between Bea and Cal')).toBeVisible();

  const undone = waitForApi(page, 'DELETE /media/comparisons/:id');
  await page.getByRole('button', { name: 'Undo' }).click();
  await undone;
  await expect(page.getByRole('button', { name: 'About the same' })).toBeVisible();
  await expect(page.getByText(/^Between #\d and #\d of 6$/)).toBeVisible();
  await page.getByRole('button', { name: 'Done' }).click();

  const { ranking } = await api.get<{ ranking: { items: { title: string }[] } }>('/media/ranking?type=book');
  const order = ranking.items.map((i) => i.title);
  // Two answers left after the undo: below Ava, above Cal, not yet settled against Bea.
  expect(order.indexOf('Newbie')).toBeGreaterThan(order.indexOf('Ava'));
  expect(order.indexOf('Newbie')).toBeLessThan(order.indexOf('Cal'));
  await expect(page.getByRole('heading', { name: 'Rank' })).toBeVisible();
});
