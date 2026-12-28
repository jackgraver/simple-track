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

// Calibration: scoring one ranked item 1-10 gives every ranked item of the type a score from where
// it ranks around that one.
test('score one ranked item and the rest get scores', { tag: ['@media'] }, async ({ page, api }) => {
  const ids: Record<string, number> = {};
  for (const title of ['Alpha', 'Bravo', 'Charlie']) {
    const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title, status: 'completed' });
    ids[title] = item.ID;
  }
  for (let i = 0; i < 3; i++) {
    await api.post('/media/comparisons', { left_id: ids.Alpha, right_id: ids.Bravo, outcome: 'left' });
    await api.post('/media/comparisons', { left_id: ids.Bravo, right_id: ids.Charlie, outcome: 'left' });
  }
  await page.goto('/media/rank?type=book&view=ranking');
  await expect(page.getByText('Score the marked items 1–10')).toBeVisible();
  const rows = page.locator('main li');
  await expect(rows).toHaveCount(3);

  const saved = waitForApi(page, 'PATCH /media/:id');
  await page.getByRole('button', { name: 'Give Bravo a score' }).click();
  await page.getByRole('dialog', { name: 'Give Bravo a score' }).getByRole('button', { name: '7', exact: true }).click();
  await saved;

  await expect(page.getByText(/Scores out of 10 come from the item you scored/)).toBeVisible();
  await expect(rows.nth(1)).toContainText('7, your score');
  const score = async (row: number) => Number((await rows.nth(row).innerText()).match(/(\d+\.\d) ±/)![1]);
  await expect.poll(() => score(0)).toBeGreaterThan(7);
  expect(await score(2)).toBeLessThan(7);

  const cleared = waitForApi(page, 'PATCH /media/:id');
  await page.getByRole('button', { name: 'Your score for Bravo: 7. Change it' }).click();
  await page.getByRole('button', { name: 'Clear score' }).click();
  await cleared;
  await expect(page.getByText('Score the marked items 1–10')).toBeVisible();
});

// Manual adjustments: the row menu moves an item against its answers, the other moves stay put, and
// "Use my answers again" hands its place back to the answers.
test('move ranked items by hand, then give one back to its answers', { tag: ['@media'] }, async ({ page, api }) => {
  const ids: Record<string, number> = {};
  for (const title of ['Alpha', 'Bravo', 'Charlie', 'Delta']) {
    const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title, status: 'completed' });
    ids[title] = item.ID;
  }
  for (const [left, right] of [['Alpha', 'Bravo'], ['Bravo', 'Charlie'], ['Charlie', 'Delta']]) {
    await api.post('/media/comparisons', { left_id: ids[left], right_id: ids[right], outcome: 'left' });
  }
  await page.goto('/media/rank?type=book&view=ranking');
  const order = () => page.getByRole('button', { name: /^Move .* in the ranking$/ }).evaluateAll((b) => b.map((x) => x.getAttribute('aria-label')!.slice(5, -15)));
  await expect.poll(order).toEqual(['Alpha', 'Bravo', 'Charlie', 'Delta']);

  const move = async (title: string, action: string) => {
    const saved = waitForApi(page, action === 'Use my answers again' ? 'DELETE /media/ranking/moves/:id' : 'POST /media/ranking/moves');
    await page.getByRole('button', { name: `Move ${title} in the ranking` }).click();
    await page.getByRole('menuitem', { name: action }).click();
    await saved;
  };
  await move('Delta', 'Move to the top');
  await expect.poll(order).toEqual(['Delta', 'Alpha', 'Bravo', 'Charlie']);
  await expect(page.locator('main li').first()).toContainText('moved by you');

  await move('Alpha', 'Move down');
  await expect.poll(order).toEqual(['Delta', 'Bravo', 'Alpha', 'Charlie']);

  await page.reload();
  await expect.poll(order).toEqual(['Delta', 'Bravo', 'Alpha', 'Charlie']);

  await move('Delta', 'Use my answers again');
  await expect.poll(order).toEqual(['Bravo', 'Alpha', 'Charlie', 'Delta']);
  const { ranking } = await api.get<{ ranking: { items: { title: string; moved: boolean }[] } }>('/media/ranking?type=book');
  expect(ranking.items.filter((i) => i.moved).map((i) => i.title)).toEqual(['Alpha']);
});
