import { expect, test, waitForApi, waitForApiCount } from '../../fixtures';
import { LAST_WEEK, LEGS, LEGS_PLAN, SETS, TODAY, expectReps, openExercise, setReps, setsList } from './logger';

// Unilateral logging: each side is its own set, a set number is a left + right pair. Opening the
// exercise with no sets today asks which side goes first (last session's weaker side is recommended),
// then sides alternate. The rest clock starts
// on the first side (red < 0:15, yellow < 0:25, green after) and keeps counting through the second
// side, so the 2:00 rest is measured from the first side.
const SQUAT = LEGS.squat;
const makeUnilateral = (db: { query: (sql: string) => Promise<unknown> }) =>
  db.query(`UPDATE exercises SET unilateral = true WHERE id = ${SQUAT.id}`);
const logSide = (page: import('@playwright/test').Page, n: number, side: 'Left' | 'Right') =>
  page.getByRole('button', { name: `Log Set ${n} · ${side}`, exact: true });
const pairCard = (page: import('@playwright/test').Page, n: number) =>
  setsList(page).getByRole('region', { name: `Set ${n}`, exact: true });
const half = (page: import('@playwright/test').Page, n: number, side: 'left' | 'right') =>
  pairCard(page, n).getByRole('button', { name: `Edit set ${n} ${side}` });
const firstSideDialog = (page: import('@playwright/test').Page) => page.getByRole('dialog', { name: 'Please select starting side' });
/** Open the exercise with no sets today: it asks for the first side; confirm it (optionally picking one). */
async function openPickingFirstSide(page: import('@playwright/test').Page, side?: 'Left' | 'Right') {
  await page.goto(`/gym/logging/${SQUAT.id}`);
  const dialog = firstSideDialog(page);
  await expect(dialog).toBeVisible();
  if (side) await dialog.getByText(side, { exact: true }).click();
  await dialog.getByRole('button', { name: 'Confirm' }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByRole('heading', { name: SQUAT.name })).toBeVisible();
}
const sides = async (db: { query: (sql: string) => Promise<{ rows: any[] }> }) =>
  (await db.query(`SELECT side, weight::float8 AS weight, reps::int AS reps FROM logged_sets ORDER BY id`)).rows;

test.describe('gym unilateral logging', { tag: ['@gym'] }, () => {
  test('toggle: the Edit dialog turns unilateral logging on', async ({ page, db }) => {
    await page.goto(`/gym/plans/${LEGS_PLAN}`);
    await page.getByRole('button', { name: `1 ${SQUAT.name}` }).click();
    await page.getByRole('button', { name: 'Edit exercise', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: `Edit ${SQUAT.name}` });
    await dialog.getByRole('switch', { name: 'Unilateral' }).click();
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(dialog).toBeHidden();
    const { rows } = await db.query(`SELECT unilateral FROM exercises WHERE id = ${SQUAT.id}`);
    expect(rows[0].unilateral).toBe(true);
    await openPickingFirstSide(page);
    await expect(logSide(page, 1, 'Left')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Side' })).toHaveCount(0);
  });

  test('flow: confirm the first side, then sides alternate on one clock', async ({ page, db }) => {
    await makeUnilateral(db);
    await openPickingFirstSide(page, 'Right');
    await setReps(page, 8);

    let saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Right').click();
    await saved;
    await expect(logSide(page, 1, 'Left')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Side' })).toHaveCount(0); // no picker: sides alternate
    const clock = page.getByRole('timer');
    await expect(clock).toHaveClass(/text-danger/);
    await page.clock.fastForward(15_000);
    await expect(clock).toHaveClass(/text-rest-near/);
    await page.clock.fastForward(10_000);
    await expect(clock).toHaveClass(/text-success/);

    await expectReps(page, 6); // the left side's own set 1 (no history), not the right's 8
    await setReps(page, 8);
    saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Left').click();
    await saved;
    // Rest counts on from the first side: no reset, normal stages (red under 1:00).
    await expect(clock).toHaveText(/^0:2\d$/);
    await expect(clock).toHaveClass(/text-danger/);
    await expect(logSide(page, 2, 'Right')).toBeVisible();
    await expect(setsList(page)).toContainText('Sets 1/');

    // No history: a barbell lift opens on the empty bar.
    expect(await sides(db)).toEqual([
      { side: 'right', weight: 45, reps: 8 },
      { side: 'left', weight: 45, reps: 8 },
    ]);
    await page.reload();
    await expect(half(page, 1, 'left')).toContainText('8 reps');
    await expect(half(page, 1, 'right')).toContainText('8 reps');
    await expect(logSide(page, 2, 'Right')).toBeVisible();
  });

  test('first side: closing the dialog goes back to the list and logs nothing', async ({ page, db }) => {
    await makeUnilateral(db);
    await page.goto(`/gym/logging/${SQUAT.id}`);
    await expect(firstSideDialog(page)).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog')).toBeHidden();
    await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
    expect(await sides(db)).toEqual([]);
  });

  test('edit: a side can be moved to the other side, or deleted', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: TODAY, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 7, weight: 100, date: TODAY, side: 'left' });
    await openExercise(page, SQUAT);
    // Logged left twice by mistake: the second is set 2's left; move it to set 1's right.
    await half(page, 2, 'left').click();
    await expectReps(page, 7); // the slider shows the tapped side, not a drifted value
    await page.getByRole('region', { name: 'Side' }).getByText('Right', { exact: true }).click();
    const patched = waitForApi(page, 'PATCH /workout/sets/:id');
    await page.getByRole('button', { name: 'Save Set 2 · Right', exact: true }).click();
    await patched;
    await expect(half(page, 1, 'right')).toContainText('7 reps');
    await expect(pairCard(page, 2)).toHaveCount(0);

    await half(page, 1, 'right').click();
    await expectReps(page, 7);
    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete right side' }).click();
    await page.getByRole('dialog', { name: /^Confirm Delete Set/ }).getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    await expect(half(page, 1, 'right')).toHaveCount(0);
    expect(await sides(db)).toEqual([{ side: 'left', weight: 100, reps: 8 }]);
  });

  test('edit: moving one side of a full pair swaps both sides, and they stay a pair', async ({ page, api, db }) => {
    await makeUnilateral(db);
    const first = crypto.randomUUID();
    const second = crypto.randomUUID();
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: TODAY, side: 'left', clientId: first, pairId: first, platesPerSide: { 25: 1, 2.5: 1 } });
    await api.logSet({ exerciseId: SQUAT.id, reps: 6, weight: 90, date: TODAY, side: 'right', clientId: second, pairId: first, platesPerSide: { 10: 2, 2.5: 1 } });
    await openExercise(page, SQUAT);
    await half(page, 1, 'left').click();
    await expectReps(page, 8);
    await page.getByRole('region', { name: 'Side' }).getByText('Right', { exact: true }).click();
    const patched = waitForApiCount(page, 'PATCH /workout/sets/:id', 2);
    await page.getByRole('button', { name: 'Save Set 1 · Right', exact: true }).click();
    await patched;

    const expectSwapped = async () => {
      await expect(half(page, 1, 'left')).toContainText('90 lb × 6');
      await expect(half(page, 1, 'right')).toContainText('100 lb × 8');
      await expect(pairCard(page, 2)).toHaveCount(0);
    };
    await expectSwapped();
    await page.reload();
    await expectSwapped();
    const { rows } = await db.query(
      `SELECT client_id::text AS cid, pair_id::text AS pair, side, weight::float8 AS weight, reps::int AS reps, plate_setup->'plates' AS plates
         FROM logged_sets ORDER BY logged_sets.id`,
    );
    expect(rows).toEqual([
      { cid: first, pair: first, side: 'right', weight: 100, reps: 8, plates: { 25: 1, 2.5: 1 } },
      { cid: second, pair: first, side: 'left', weight: 90, reps: 6, plates: { 10: 2, 2.5: 1 } },
    ]);
  });

  test('edit: a side moved into the set before it keeps later logs paired', async ({ page, api, db }) => {
    await makeUnilateral(db);
    const ids = [crypto.randomUUID(), crypto.randomUUID()] as const;
    for (const [i, id] of ids.entries()) {
      await api.logSet({ exerciseId: SQUAT.id, reps: 8 - i, weight: 100, date: TODAY, side: 'left', clientId: id, pairId: id });
    }
    await openExercise(page, SQUAT);
    await half(page, 2, 'left').click();
    await expectReps(page, 7);
    await page.getByRole('region', { name: 'Side' }).getByText('Right', { exact: true }).click();
    const patched = waitForApi(page, 'PATCH /workout/sets/:id');
    await page.getByRole('button', { name: 'Save Set 2 · Right', exact: true }).click();
    await patched;
    await expect(half(page, 1, 'right')).toContainText('7 reps');

    for (const side of ['Left', 'Right'] as const) {
      const saved = waitForApi(page, SETS);
      await logSide(page, 2, side).click();
      await saved;
    }
    await page.reload();
    await expect(half(page, 1, 'right')).toContainText('7 reps');
    await expect(half(page, 2, 'left')).toContainText('8 reps');
    await expect(half(page, 2, 'right')).toContainText('7 reps');
    const { rows } = await db.query(`SELECT client_id::text AS cid, pair_id::text AS pair, side FROM logged_sets ORDER BY logged_sets.id`);
    expect(rows.map((r) => r.side)).toEqual(['left', 'right', 'left', 'right']);
    expect(rows.map((r) => r.pair)).toEqual([ids[0], ids[0], rows[2].cid, rows[2].cid]);
  });

  test('delete: removing one side of set 1 leaves set 2 paired as it was', async ({ page, db }) => {
    await makeUnilateral(db);
    await openPickingFirstSide(page, 'Left');
    let saved: Promise<unknown>;
    for (const [n, side] of [[1, 'Left'], [1, 'Right'], [2, 'Left'], [2, 'Right']] as const) {
      await setReps(page, 8); // each side's set 1 starts on its own (6 here, no history)
      saved = waitForApi(page, SETS);
      await logSide(page, n, side).click();
      await saved;
    }
    // Both sides of a set number share the first side's id.
    const { rows } = await db.query(`SELECT client_id::text AS cid, pair_id::text AS pair FROM logged_sets ORDER BY logged_sets.id`);
    expect(rows.map((r: any) => r.pair)).toEqual([rows[0].cid, rows[0].cid, rows[2].cid, rows[2].cid]);

    await half(page, 1, 'left').click();
    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete left side' }).click();
    await page.getByRole('dialog', { name: /^Confirm Delete Set/ }).getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    await expect(half(page, 1, 'left')).toHaveCount(0);
    await expect(half(page, 1, 'right')).toContainText('8 reps');
    await expect(half(page, 2, 'left')).toContainText('8 reps');
    await expect(half(page, 2, 'right')).toContainText('8 reps');
    await expect(logSide(page, 3, 'Left')).toBeVisible();
    await page.reload();
    await expect(half(page, 2, 'left')).toContainText('8 reps');
    await expect(half(page, 2, 'right')).toContainText('8 reps');
  });

  test('delete: a bilateral set among paired cards can be deleted from edit mode', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: TODAY, side: 'left' });
    await openExercise(page, SQUAT);
    await half(page, 1, 'left').click();
    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete set 1', exact: true }).click();
    await page.getByRole('dialog', { name: /^Confirm Delete Set/ }).getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    expect(await sides(db)).toEqual([{ side: 'left', weight: 100, reps: 8 }]);
  });

  test('history: last session\'s weaker side is recommended first', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 10, weight: 100, date: LAST_WEEK, side: 'right' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 9, weight: 100, date: LAST_WEEK, side: 'left' });
    await page.goto(`/gym/logging/${SQUAT.id}`);
    const dialog = firstSideDialog(page);
    await expect(dialog.getByText('Recommended')).toBeVisible();
    await expect(dialog.getByRole('radio', { name: 'Left' }).or(dialog.getByRole('button', { name: 'Left' }))).toHaveAttribute('data-state', 'on');
    await dialog.getByRole('button', { name: 'Confirm' }).click();
    await expect(page.getByRole('region', { name: 'Reps' }).getByText('Last time')).toBeVisible();
  });

  test('bilateral history: an old set counts for both sides', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 10, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT.id, reps: 9, weight: 100, date: TODAY, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 10, weight: 100, date: TODAY, side: 'right' });
    await openExercise(page, SQUAT);
    await expect(half(page, 1, 'left')).toContainText('Last 10');
    await expect(half(page, 1, 'left')).toContainText('−1');
    await expect(half(page, 1, 'right')).toContainText('=');
    // One old set planned one pair, and that pair is done.
    await expect(page.getByRole('button', { name: `Finish ${SQUAT.name}` })).toBeVisible();
  });

  test('uneven weights: each side keeps its own weight for the next set', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: TODAY, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 90, date: TODAY, side: 'right' });
    await openExercise(page, SQUAT);
    await expect(half(page, 1, 'left')).toContainText('100 lb × 8');
    await expect(half(page, 1, 'right')).toContainText('90 lb × 8');
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Weight 100 pounds. Change weight and setup' })).toBeVisible();

    const saved = waitForApi(page, SETS);
    await logSide(page, 2, 'Left').click();
    await saved;
    await expect(logSide(page, 2, 'Right')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Weight 90 pounds. Change weight and setup' })).toBeVisible();
    expect((await sides(db)).at(-1)).toEqual({ side: 'left', weight: 100, reps: 8 });
  });

  // Last session at different weights per side: next session each side opens at its own weight
  // (and earns its own increase), not both at the weaker side's.
  test('next session: each side opens at its own weight from last session', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await db.query(`UPDATE exercises SET rep_rollover = 15 WHERE id = ${SQUAT.id}`); // no increase
    for (const [side, weight] of [['left', 100], ['right', 90], ['left', 100], ['right', 90]] as const) {
      await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight, date: LAST_WEEK, side });
    }
    await openPickingFirstSide(page, 'Left');
    await expect(page.getByRole('button', { name: 'Weight 100 pounds. Change weight and setup' })).toBeVisible();

    const saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Left').click();
    await saved;
    await expect(logSide(page, 1, 'Right')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Weight 90 pounds. Change weight and setup' })).toBeVisible();
  });

  test('next session: each side earns its own increase', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await db.query(`UPDATE exercises SET rep_rollover = 8 WHERE id = ${SQUAT.id}`);
    for (const [side, weight, reps] of [['left', 100, 8], ['right', 90, 7], ['left', 100, 8], ['right', 90, 7]] as const) {
      await api.logSet({ exerciseId: SQUAT.id, reps, weight, date: LAST_WEEK, side });
    }
    await openPickingFirstSide(page, 'Left');
    // Left hit every rep target: 100 -> 105. Right missed one: stays at 90.
    await expect(page.getByRole('button', { name: 'Weight 105 pounds. Change weight and setup' })).toBeVisible();
    const saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Left').click();
    await saved;
    await expect(logSide(page, 1, 'Right')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Weight 90 pounds. Change weight and setup' })).toBeVisible();
  });

  // Starting reps (initialReps): a side's set 1 reads last session's first set on that same side;
  // set N reads this session's set N-1 on that same side. Sides are never collapsed.
  test('reps: each side\'s set 1 starts on last session\'s same side', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await db.query(`UPDATE exercises SET rep_rollover = 15 WHERE id = ${SQUAT.id}`); // no increase
    await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 100, date: LAST_WEEK, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 10, weight: 100, date: LAST_WEEK, side: 'right' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 9, weight: 100, date: LAST_WEEK, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 8, weight: 100, date: LAST_WEEK, side: 'right' });
    await openPickingFirstSide(page, 'Left');
    await expect(logSide(page, 1, 'Left')).toBeVisible();
    await expectReps(page, 12); // last session's left set 1, not the weaker right side's 10

    let saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Left').click();
    await saved;
    await expect(logSide(page, 1, 'Right')).toBeVisible();
    await expectReps(page, 10); // last session's right set 1, not today's left

    saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Right').click();
    await saved;
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expectReps(page, 12); // today's left set 1, not last session's left set 2
    expect((await sides(db)).slice(4)).toEqual([
      { side: 'left', weight: 100, reps: 12 },
      { side: 'right', weight: 100, reps: 10 },
    ]);
  });

  test('reps: picking the first side by hand seeds that side', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await db.query(`UPDATE exercises SET rep_rollover = 15 WHERE id = ${SQUAT.id}`);
    await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 100, date: LAST_WEEK, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 10, weight: 100, date: LAST_WEEK, side: 'right' });
    await openPickingFirstSide(page); // the recommended (weaker) side: right
    await expect(logSide(page, 1, 'Right')).toBeVisible();
    await expectReps(page, 10);
  });

  test('reps: set N starts on set N-1 of the same side', async ({ page, api, db }) => {
    await makeUnilateral(db);
    // Side-less (bilateral) history counts for each side: weight 100, 4 pairs planned, each side's set 1 is 5.
    for (let i = 0; i < 4; i++) await api.logSet({ exerciseId: SQUAT.id, reps: 5, weight: 100, date: LAST_WEEK });
    await openPickingFirstSide(page, 'Left');
    await expectReps(page, 5);
    const log = async (n: number, side: 'Left' | 'Right', reps: number) => {
      await expect(logSide(page, n, side)).toBeVisible();
      await setReps(page, reps);
      const saved = waitForApi(page, SETS);
      await logSide(page, n, side).click();
      await saved;
    };
    await log(1, 'Left', 9);
    await expect(logSide(page, 1, 'Right')).toBeVisible();
    await expectReps(page, 5); // right's set 1 reads last session: not left's 9
    await log(1, 'Right', 7);
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expectReps(page, 9);
    await log(2, 'Left', 8);
    await expect(logSide(page, 2, 'Right')).toBeVisible();
    await expectReps(page, 7);
    await log(2, 'Right', 5);
    await expect(logSide(page, 3, 'Left')).toBeVisible();
    await expectReps(page, 8); // set 2's left, not set 1's 9
    await page.reload();
    await expect(logSide(page, 3, 'Left')).toBeVisible();
    await expectReps(page, 8);
    expect((await sides(db)).slice(4).map((s) => `${s.side[0]}${s.weight}x${s.reps}`)).toEqual(['l100x9', 'r100x7', 'l100x8', 'r100x5']);
  });

  test('reps: editing the set before the draft moves the draft; other sets leave it', async ({ page, api, db }) => {
    await makeUnilateral(db);
    await api.logSet({ exerciseId: SQUAT.id, reps: 9, weight: 100, date: TODAY, side: 'left' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 7, weight: 100, date: TODAY, side: 'right' });
    await openExercise(page, SQUAT);
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expectReps(page, 9);
    await setReps(page, 5); // changed by hand: the edit below still wins

    await half(page, 1, 'left').click();
    await expectReps(page, 9);
    await setReps(page, 11);
    let patched = waitForApi(page, 'PATCH /workout/sets/:id');
    await page.getByRole('button', { name: 'Save Set 1 · Left', exact: true }).click();
    await patched;
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expectReps(page, 11);

    // Right set 1 is not the set before the left draft: editing it keeps the hand-changed reps.
    await setReps(page, 13);
    await half(page, 1, 'right').click();
    await expectReps(page, 7);
    await setReps(page, 4);
    patched = waitForApi(page, 'PATCH /workout/sets/:id');
    await page.getByRole('button', { name: 'Save Set 1 · Right', exact: true }).click();
    await patched;
    await expect(logSide(page, 2, 'Left')).toBeVisible();
    await expectReps(page, 13);
    expect(await sides(db)).toEqual([
      { side: 'left', weight: 100, reps: 11 },
      { side: 'right', weight: 100, reps: 4 },
    ]);
  });
});
