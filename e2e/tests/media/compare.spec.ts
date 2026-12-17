import { expect, test, waitForApi } from '../../fixtures';

// Pairwise preferences: the Compare view asks about two completed items of one type, the answers
// rank them, and History can change or delete an answer.

test('answer pairs, see the ranking, and revisit an answer', { tag: ['@media'] }, async ({ page, api }) => {
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    await api.post('/media', { type: 'book', title, status: 'completed' });
  }
  await api.post('/media', { type: 'book', title: 'Planned', status: 'planned' });
  await page.goto('/media/rank?type=book&view=compare');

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
  await page.goto('/media/rank?type=game&view=compare');
  await expect(page.getByText('Finish two game items to compare them')).toBeVisible();
});
