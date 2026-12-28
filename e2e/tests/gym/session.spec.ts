import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LAST_WEEK, LEGS, LEGS_PLAN, SETS, TODAY, logButton, openExercise, setReps, setRow, setsList } from './logger';

// The workout session: the session page (/gym/logging, block by block) and the per-exercise logger's
// session flow (Finish back to the list, weight/plates setup, save failures, offline). Today is "Legs":
// one lifts block with exercises 9-12.

/** A block's title row ("Lifts , up next 4 exercises") or a lift row ("Back Squat , done 100 lb × 8"). */
const stepRow = (page: Page, name: string) => page.getByRole('main').getByRole('button', { name: new RegExp(`^${name}\\b`) });
const setupCard = (page: Page) => page.getByRole('button', { name: /Change weight and setup$/ });

/** A reload that starts from the server's state only: the logger keeps its draft in sessionStorage. */
async function freshReload(page: Page) {
  await page.evaluate(() => sessionStorage.clear());
  await page.reload();
}

test.describe('gym session', { tag: ['@gym'] }, () => {
  test('session page: the current block is open with its lifts and their state; a tap opens the logger', async ({ page, api }) => {
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await page.goto('/gym/logging');
    await expect(page.getByRole('heading', { name: 'Legs', level: 1 })).toBeVisible();
    await expect(page.getByText(/block done/)).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Done with this block' })).toHaveCount(0);
    await expect(stepRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next\s*1 of 4 done$/);
    await expect(stepRow(page, 'Lifts')).toHaveAttribute('aria-expanded', 'true');

    await expect(stepRow(page, 'Back Squat')).toHaveAccessibleName(/^Back Squat , done\s*100 lb × 8$/);
    for (const ex of [LEGS.rdl, LEGS.legPress, LEGS.legCurl]) {
      await expect(stepRow(page, ex.name)).toBeVisible();
      await expect(stepRow(page, ex.name)).not.toHaveAccessibleName(/, done/);
    }
    await expect(page.getByRole('region', { name: 'Up next' })).toContainText('Romanian Deadlift');
    await expect(page.getByRole('region', { name: 'Also left' })).toContainText('Leg Press');
    await expect(page.getByRole('region', { name: 'Done' })).toContainText('Back Squat');

    await stepRow(page, LEGS.legPress.name).click();
    await expect(page).toHaveURL(/\/gym\/logging\/11\?block=\d+$/);
    await expect(page.getByRole('heading', { name: 'Leg Press' })).toBeVisible();
    await expect(logButton(page, 1)).toBeVisible();
  });

  test('up next: finishing an exercise marks the next one in the block, and opening it works', async ({ page, api }) => {
    // One set last week: today's plan is one set at 100 x 8, so the logger opens ready to log it.
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: LAST_WEEK });
    await openExercise(page, LEGS.squat);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 8');
    await saved;

    await page.getByRole('button', { name: 'Finish Back Squat' }).click();
    await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
    await expect(stepRow(page, 'Back Squat')).toHaveAccessibleName(/, done\s*100 lb × 8$/);
    const upNext = page.getByRole('region', { name: 'Up next' });
    await expect(upNext).toContainText('Romanian Deadlift');
    await expect(page.getByRole('region', { name: 'Also left' })).toContainText('Leg Press');

    await upNext.getByRole('button', { name: /^Romanian Deadlift/ }).click();
    await expect(page).toHaveURL(/\/gym\/logging\/10\?block=\d+$/);
    await expect(page.getByRole('heading', { name: 'Romanian Deadlift' })).toBeVisible();
  });

  test('up next: "Remove from this workout" skips it and the next one moves up', async ({ page }) => {
    await page.goto('/gym/logging');
    const upNext = page.getByRole('region', { name: 'Up next' });
    await expect(upNext).toContainText(LEGS.squat.name);

    await upNext.getByRole('button', { name: `More actions for ${LEGS.squat.name}` }).click();
    await page.getByRole('menuitem', { name: 'Remove from this workout' }).click();

    await expect(upNext).toContainText(LEGS.rdl.name);
    await expect(stepRow(page, 'Lifts')).toHaveAccessibleName(/3 exercises$/);
    await expect(stepRow(page, LEGS.squat.name)).toHaveCount(0);
  });

  test('finish workout: a lone block completes once its work is logged, and finishing marks it done', async ({ page, api }) => {
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: LEGS.rdl.id, reps: 10, weight: 80, date: TODAY });
    await api.logSet({ exerciseId: LEGS.legPress.id, reps: 12, weight: 200, date: TODAY });
    await api.logSet({ exerciseId: LEGS.legCurl.id, reps: 10, weight: 50, date: LAST_WEEK });

    await openExercise(page, LEGS.legCurl);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click(); // opens at last week's 50 x 10
    await expect(setRow(page, 1)).toContainText('50 × 10');
    await saved;
    await page.getByRole('button', { name: 'Finish Leg Curl' }).click();

    const expectComplete = async () => {
      await expect(page.getByRole('heading', { name: 'Workout complete' })).toBeVisible();
      await expect(page.getByText(/block done/)).toHaveCount(0);
    };
    await expectComplete();
    await page.reload();
    await expectComplete();

    const done = waitForApi(page, 'PATCH /workout/logs/blocks/:id');
    await page.getByRole('button', { name: 'Finish workout' }).click();
    await expect(page).toHaveURL(/\/gym(\?.*)?$/);
    await done;
    expect((await api.logBlocks(TODAY))[0]?.done_at).toBeTruthy();

    // 5 sets, 48 reps; the summary lives on the Today card now.
    const summary = page.getByRole('region', { name: 'Summary' });
    await expect(summary).toContainText(/Sets\s*5\s*48 reps/);
    await expect(page.locator('[id^="today-block-"]').getByRole('listitem').filter({ hasText: 'Leg Curl' })).toContainText('Top set 50 lb × 10');

    await page.goto('/gym/logging');
    await expect(page.getByRole('heading', { name: 'Workout complete' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Back to Gym' })).toBeVisible();
  });

  test('finish workout with a lone block part done: the dialog lists what is left, and finishing marks it done', async ({ page, api }) => {
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await page.goto('/gym/logging');
    await expect(page.getByRole('heading', { name: 'Workout complete' })).toHaveCount(0);
    await page.getByRole('button', { name: 'Finish workout' }).click();

    const dialog = page.getByRole('dialog', { name: 'Finish workout?' });
    await expect(dialog).toContainText('These 3 will be marked skipped');
    await expect(dialog).not.toContainText(LEGS.squat.name);
    const done = waitForApi(page, 'PATCH /workout/logs/blocks/:id');
    await dialog.getByRole('button', { name: 'Finish anyway' }).click();
    await expect(page).toHaveURL(/\/gym(\?.*)?$/);
    await done;
    const [lifts] = await api.logBlocks(TODAY);
    expect(lifts?.done_at).toBeTruthy();
    expect(lifts?.skipped_exercise_ids).toEqual(expect.arrayContaining([LEGS.rdl.id, LEGS.legPress.id, LEGS.legCurl.id]));
  });

  test('finish workout with one block left: the dialog lists what is left in it', async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'mobility', label: 'Warmup', mobility_items: ['Leg swings'], position: 0 });
    const [warmup] = await api.logBlocks(TODAY);
    await api.setLogBlockDone(warmup!.id);
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await page.goto('/gym/logging');
    await page.getByRole('button', { name: 'Finish workout' }).click();

    const dialog = page.getByRole('dialog', { name: 'Finish workout?' });
    await expect(dialog).toContainText('These 3 will be marked skipped');
    for (const ex of [LEGS.rdl, LEGS.legPress, LEGS.legCurl]) await expect(dialog).toContainText(ex.name);
    await expect(dialog).not.toContainText(LEGS.squat.name);
    await expect(dialog).not.toContainText('Warmup');
  });

  test('finish workout with blocks not done: a dialog lists them and asks to confirm', async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'mobility', label: 'Warmup', mobility_items: ['Leg swings'], position: 0 });
    await api.addPlanBlock(LEGS_PLAN, { type: 'cardio', cardio_type: 'Bike', cardio_minutes: 10 });
    const [warmup] = await api.logBlocks(TODAY);
    await api.setLogBlockDone(warmup!.id);
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await page.goto('/gym/logging');
    await page.getByRole('button', { name: 'Finish workout' }).click();

    const dialog = page.getByRole('dialog', { name: 'Finish workout?' });
    await expect(dialog).toContainText('These 4 will be marked skipped');
    await expect(dialog).toContainText(LEGS.rdl.name);
    await expect(dialog).toContainText('Bike');
    await expect(dialog).not.toContainText('Warmup');

    await dialog.getByRole('button', { name: 'Keep logging' }).click();
    await expect(dialog).toBeHidden();
    await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);

    await page.getByRole('button', { name: 'Finish workout' }).click();
    await page.getByRole('dialog', { name: 'Finish workout?' }).getByRole('button', { name: 'Finish anyway' }).click();
    await expect(page).toHaveURL(/\/gym(\?.*)?$/);
  });

  test('weight + plates: the setup is logged with the set and persists after a reload', async ({ page, db }) => {
    await openExercise(page, LEGS.squat);
    // No history: it opens on the empty bar.
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 45 pounds/);
    await setupCard(page).click();
    const sheet = page.getByRole('dialog', { name: 'Weight & setup · Back Squat' });
    await sheet.getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await sheet.getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await expect(sheet.getByText('225 lb', { exact: true })).toBeVisible(); // 45 lb bar + 2 x 45 per side
    await sheet.getByRole('button', { name: 'Done' }).click();
    await expect(sheet).toBeHidden();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 225 pounds/);
    await expect(setupCard(page)).toContainText('2×45 a side');

    await setReps(page, 5);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('225 × 5');
    await saved;
    const { rows } = await db.query(`SELECT weight::float AS weight, weight_setup, plate_setup FROM logged_sets WHERE deleted_at IS NULL`);
    expect(rows).toEqual([{ weight: 225, weight_setup: '2×45', plate_setup: { base: 45, mode: 'per_side', plates: { 45: 2 } } }]);

    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('225 × 5');
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 225 pounds/);
    await expect(setupCard(page)).toContainText('2×45 a side');
  });

  test.describe('save failures', () => {
    const failedSet = (page: Page) =>
      page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/api/workout/sets') && r.status() === 500);

    test('persistent DB fault: "Didn\'t save" + Retry saves exactly one set', async ({ page, e2e, db }) => {
      await e2e.fault({ table: 'logged_sets', op: 'create', times: 3 }); // the first try and both auto-retries
      await openExercise(page, LEGS.squat);
      await setReps(page, 8);
      const failures = (async () => {
        for (let i = 0; i < 3; i++) {
          await failedSet(page);
          await page.clock.runFor(5_000); // skip the retry backoff
        }
      })();
      await logButton(page, 1).click();
      await expect(setRow(page, 1)).toContainText('× 8'); // optimistic
      await failures;
      const row = setsList(page).getByRole('listitem');
      await expect(row).toContainText("Didn't save");
      expect((await db.query(`SELECT count(*)::int AS n FROM logged_sets`)).rows[0].n).toBe(0);

      const saved = waitForApi(page, SETS);
      await page.getByRole('button', { name: 'Retry saving set 1' }).click();
      await saved;
      await expect(row).not.toContainText("Didn't save");
      await expect(page.getByRole('button', { name: 'Retry saving set 1' })).toHaveCount(0);

      await freshReload(page);
      await expect(setRow(page, 1)).toContainText('× 8');
      await expect(setRow(page, 2)).toHaveCount(0);
      const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
      expect(rows[0].n).toBe(1);
      const ex = await db.query(`SELECT count(*)::int AS n FROM logged_exercises WHERE deleted_at IS NULL`);
      expect(ex.rows[0].n).toBe(1); // no ghost exercise from the failed attempts
    });

    test('editing a set that did not save re-sends it once, with the new values', async ({ page, e2e, db }) => {
      await e2e.fault({ table: 'logged_sets', op: 'create', times: 3 }); // the first try and both auto-retries
      await openExercise(page, LEGS.squat);
      await setReps(page, 8);
      const failures = (async () => {
        for (let i = 0; i < 3; i++) {
          await failedSet(page);
          await page.clock.runFor(5_000); // skip the retry backoff
        }
      })();
      await logButton(page, 1).click();
      await failures;
      await expect(setsList(page)).toContainText("Didn't save");

      await setRow(page, 1).click();
      await expect(page.getByRole('button', { name: 'Save Set 1', exact: true })).toBeVisible();
      await setReps(page, 11);
      const saved = waitForApi(page, SETS);
      await page.getByRole('button', { name: 'Save Set 1', exact: true }).click();
      await saved;
      await expect(setsList(page)).not.toContainText("Didn't save");

      await freshReload(page);
      await expect(setRow(page, 1)).toContainText('45 × 11');
      await expect(setRow(page, 2)).toHaveCount(0);
      const { rows } = await db.query(`SELECT weight::float8 AS weight, reps::int AS reps FROM logged_sets`);
      expect(rows).toEqual([{ weight: 45, reps: 11 }]);
    });

    test('offline: a set logged offline syncs once when the connection returns', async ({ page, context, db }) => {
      await openExercise(page, LEGS.squat);
      await setReps(page, 8);
      await context.setOffline(true);
      await logButton(page, 1).click();
      await expect(setRow(page, 1)).toContainText('× 8');
      await expect(setsList(page)).not.toContainText('Waiting for connection');
      expect((await db.query(`SELECT count(*)::int AS n FROM logged_sets`)).rows[0].n).toBe(0);

      const saved = waitForApi(page, SETS);
      await context.setOffline(false);
      await saved;

      await freshReload(page);
      await expect(setRow(page, 1)).toContainText('× 8');
      await expect(setRow(page, 2)).toHaveCount(0);
      const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
      expect(rows[0].n).toBe(1);
    });

    test('delete while the set is still saving: nothing is left after the save lands', async ({ page, e2e, db }) => {
      await openExercise(page, LEGS.squat);
      await setReps(page, 8);
      const gate = await e2e.hold(SETS);
      await logButton(page, 1).click();
      await gate.arrived();
      const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
      await page.getByRole('button', { name: 'Delete set 1' }).click();
      await page.getByRole('dialog', { name: 'Confirm Delete Set 1' }).getByRole('button', { name: 'Delete', exact: true }).click();
      await expect(setRow(page, 1)).toHaveCount(0);
      await gate.release(); // the create commits, then the queued delete runs
      await deleted;

      await freshReload(page);
      await expect(logButton(page, 1)).toBeVisible();
      await expect(setRow(page, 1)).toHaveCount(0);
      const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets WHERE deleted_at IS NULL`);
      expect(rows[0].n).toBe(0);
    });
  });

  test('edit the weight of a saved set: the new weight persists', async ({ page, api }) => {
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await openExercise(page, LEGS.squat);
    await setRow(page, 1).click();
    await expect(page.getByRole('button', { name: 'Save Set 1', exact: true })).toBeVisible();
    await setupCard(page).click();
    const sheet = page.getByRole('dialog', { name: 'Weight & setup · Back Squat' });
    // Plate-loaded: no weight to type. 100 is 25 + 2.5 a side; a 5 each side makes 110.
    await expect(sheet.getByRole('spinbutton')).toHaveCount(0);
    await sheet.getByRole('button', { name: 'Add a 5 lb plate each side' }).click();
    await sheet.getByRole('button', { name: 'Done' }).click();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 110 pounds/);

    const saved = waitForApi(page, 'PATCH /workout/sets/:id');
    await page.getByRole('button', { name: 'Save Set 1', exact: true }).click();
    await expect(setRow(page, 1)).toContainText('110 × 8');
    await saved;
    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('110 × 8');
    await expect(setRow(page, 2)).toHaveCount(0);
  });
});
