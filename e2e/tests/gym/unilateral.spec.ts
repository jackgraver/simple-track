import { expect, test, waitForApi, waitForApiCount } from '../../fixtures';
import { LAST_WEEK, LEGS, LEGS_PLAN, SETS, TODAY, expectReps, openExercise, setsList } from './logger';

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
const weightButton = (page: import('@playwright/test').Page, lb: number) =>
  page.getByRole('button', { name: `Weight ${lb} pounds. Change weight and setup` });
const sides = async (db: { query: (sql: string) => Promise<{ rows: any[] }> }) =>
  (await db.query(`SELECT side, weight::float8 AS weight, reps::int AS reps FROM logged_sets ORDER BY id`)).rows;

test.describe('gym unilateral logging', { tag: ['@gym'] }, () => {
  test('flow: turn it on, pick the first side, then sides alternate from their own history on one clock', async ({ page, api, db }) => {
    await api.logSet({ exerciseId: SQUAT.id, reps: 7, weight: 100, date: LAST_WEEK, side: 'right' });
    await api.logSet({ exerciseId: SQUAT.id, reps: 5, weight: 90, date: LAST_WEEK, side: 'left' });
    await page.goto(`/gym/plans/${LEGS_PLAN}`);
    await page.getByRole('button', { name: `1 ${SQUAT.name}` }).click();
    await page.getByRole('button', { name: 'Edit exercise', exact: true }).click();
    const edit = page.getByRole('dialog', { name: `Edit ${SQUAT.name}` });
    await edit.getByText('Name, weight type and sides').click();
    await edit.getByRole('switch', { name: 'Unilateral' }).click();
    const updated = waitForApi(page, 'PUT /workout/exercises/:id');
    await edit.getByRole('button', { name: 'Save' }).click();
    await updated;
    await expect(edit).toBeHidden();

    // Closing the first-side dialog goes back to the list.
    await page.goto(`/gym/logging/${SQUAT.id}`);
    const dialog = page.getByRole('dialog', { name: 'Please select starting side' });
    await expect(dialog).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);

    // Last session's weaker side is recommended; the other one can be picked.
    await page.goto(`/gym/logging/${SQUAT.id}`);
    await expect(dialog.getByText('Recommended')).toBeVisible();
    await expect(dialog.getByRole('radio', { name: 'Left' }).or(dialog.getByRole('button', { name: 'Left' }))).toHaveAttribute('data-state', 'on');
    await dialog.getByText('Right', { exact: true }).click();
    await dialog.getByRole('button', { name: 'Confirm' }).click();
    await expect(dialog).toBeHidden();

    await expect(weightButton(page, 100)).toBeVisible();
    await expectReps(page, 7);
    let saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Right').click();
    await saved;
    await expect(logSide(page, 1, 'Left')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Side' })).toHaveCount(0); // no picker: sides alternate
    const clock = page.getByRole('timer');
    await expect(clock).toHaveClass(/text-danger/);
    await page.clock.fastForward(25_000);
    await expect(clock).toHaveClass(/text-success/);

    await expect(weightButton(page, 90)).toBeVisible();
    await expectReps(page, 5);
    saved = waitForApi(page, SETS);
    await logSide(page, 1, 'Left').click();
    await saved;
    // Rest counts on from the first side: no reset, normal stages (red under 1:00).
    await expect(clock).toHaveText(/^0:2\d$/);
    await expect(clock).toHaveClass(/text-danger/);

    await page.reload();
    await expect(half(page, 1, 'right')).toContainText('100 lb × 7');
    await expect(half(page, 1, 'left')).toContainText('90 lb × 5');
    expect((await sides(db)).slice(2)).toEqual([
      { side: 'right', weight: 100, reps: 7 },
      { side: 'left', weight: 90, reps: 5 },
    ]);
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

  test('delete: one side of a pair, then a whole bilateral set; every other set stays as it was', async ({ page, api, db }) => {
    await makeUnilateral(db);
    const log = (reps: number, side?: 'left' | 'right', clientId = crypto.randomUUID(), pairId?: string) =>
      api.logSet({ exerciseId: SQUAT.id, reps, weight: 100, date: TODAY, side, clientId, pairId });
    const [second, third] = [crypto.randomUUID(), crypto.randomUUID()];
    await log(10);
    await log(9, 'left', second, second);
    await log(8, 'right', undefined, second);
    await log(7, 'left', third, third);
    await log(6, 'right', undefined, third);
    await openExercise(page, SQUAT);

    const remove = async (button: string) => {
      const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
      await page.getByRole('button', { name: button, exact: true }).click();
      await page.getByRole('dialog', { name: /^Confirm Delete Set/ }).getByRole('button', { name: 'Delete', exact: true }).click();
      await deleted;
    };
    await half(page, 2, 'left').click();
    await remove('Delete left side');
    await expect(half(page, 2, 'left')).toHaveCount(0);
    await half(page, 1, 'left').click();
    await remove('Delete set 1');

    await page.reload();
    await expect(half(page, 1, 'right')).toContainText('8 reps');
    await expect(half(page, 1, 'left')).toHaveCount(0);
    await expect(half(page, 2, 'left')).toContainText('7 reps');
    await expect(half(page, 2, 'right')).toContainText('6 reps');
    await expect(pairCard(page, 3)).toHaveCount(0);
    expect(await sides(db)).toEqual([
      { side: 'right', weight: 100, reps: 8 },
      { side: 'left', weight: 100, reps: 7 },
      { side: 'right', weight: 100, reps: 6 },
    ]);
  });
});
