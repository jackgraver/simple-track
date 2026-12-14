import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LEGS, LEGS_PLAN, SETS, logButton, pickSliderValue, setReps, setRow } from './logger';

// Plans as ordered blocks (simple-track-90): build a routine from an empty canvas, then log a day
// block by block. Seed: program 1 "Push Pull Legs", Legs (plan 3) is today's plan with one lifts
// block; Friday 2026-01-16 is a rest day. Exercise ids follow the seed order (Dumbbell Curl 7,
// Face Pull 8).

const PPL = 1;
const FRIDAY = new Date('2026-01-16T12:00:00-05:00');
const CURL = { id: 7, name: 'Dumbbell Curl' };
const FACE_PULL = { id: 8, name: 'Face Pull' };
const PLAN_BLOCK = 'PATCH /workout/plans/:id/blocks/:blockId';
const LOG_BLOCK = 'PATCH /workout/logs/blocks/:id';

async function count(db: import('pg').Client, sql: string, params: unknown[] = []): Promise<number> {
  const { rows } = await db.query(`SELECT count(*)::int AS n FROM ${sql}`, params);
  return rows[0].n;
}

test.describe('gym blocks: plan editor', { tag: ['@gym'] }, () => {
  const editorBlock = (page: Page, title: string) => page.getByRole('region', { name: new RegExp(`^${title}\\b`) });
  const blockHeadings = (page: Page) => page.getByRole('main').getByRole('heading', { level: 2 }).filter({ hasNotText: /^Days$/ });

  async function addBlock(page: Page, button: 'Add first block' | 'Add block', type: 'Mobility' | 'Lifts' | 'Cardio') {
    const created = waitForApi(page, 'POST /workout/plans/:id/blocks');
    await page.getByRole('button', { name: button }).click();
    await page.getByRole('menuitem', { name: type }).click();
    await created;
  }

  async function renameBlock(page: Page, from: string, to: string) {
    await page.getByRole('button', { name: `${from} block actions` }).click();
    await page.getByRole('menuitem', { name: 'Rename block' }).click();
    const dialog = page.getByRole('dialog', { name: 'Rename block' });
    await dialog.getByRole('textbox', { name: 'Block name' }).fill(to);
    const saved = waitForApi(page, PLAN_BLOCK);
    await dialog.getByRole('button', { name: 'Save' }).click();
    await saved;
    await expect(editorBlock(page, to)).toBeVisible();
  }

  async function addExercise(page: Page, block: string, search: string, name: string) {
    await editorBlock(page, block).getByRole('button', { name: 'Add exercise' }).click();
    const dialog = page.getByRole('dialog', { name: `Add to ${block}` });
    await dialog.getByRole('textbox', { name: 'Search' }).fill(search);
    const added = waitForApi(page, 'POST /workout/plans/:id/blocks/:blockId/exercises');
    await dialog.getByRole('button', { name }).click();
    await added;
    await expect(dialog).toHaveCount(0);
  }

  test('build a routine from an empty canvas: blocks of every type, two lifts blocks, reordered; it persists and is no longer "Not set up"', async ({ page, api, db }) => {
    const planId = await api.createPlan(PPL, 'Full Body', 5);
    await page.goto('/gym/plans');
    await expect(page.getByText('Not set up', { exact: true }).filter({ visible: true }).first()).toBeVisible();

    await page.goto(`/gym/plans/${PPL}/days/${planId}`);
    await expect(page.getByRole('heading', { level: 1, name: 'Full Body' })).toBeVisible();
    await expect(page.getByText('No blocks yet')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Add block' })).toHaveCount(0);

    await addBlock(page, 'Add first block', 'Mobility');
    await expect(page.getByText('No blocks yet')).toHaveCount(0);
    await renameBlock(page, 'Mobility', 'Warmup');
    const warmup = editorBlock(page, 'Warmup');
    await warmup.getByRole('button', { name: 'Add move' }).click();
    const moveSaved = waitForApi(page, PLAN_BLOCK);
    await warmup.getByRole('textbox', { name: 'Add to Warmup' }).fill('Cat cow');
    await warmup.getByRole('textbox', { name: 'Add to Warmup' }).press('Enter');
    await moveSaved;

    await addBlock(page, 'Add block', 'Lifts');
    await renameBlock(page, 'Lifts', 'Upper');
    await addExercise(page, 'Upper', 'Face', FACE_PULL.name);

    await addBlock(page, 'Add block', 'Cardio');
    const cardio = editorBlock(page, 'Cardio');
    await cardio.getByRole('textbox', { name: 'Cardio type' }).fill('Bike');
    await cardio.getByRole('spinbutton').fill('10');
    const cardioSaved = waitForApi(page, PLAN_BLOCK);
    await cardio.getByRole('spinbutton').press('Enter');
    await cardioSaved;

    // A second lifts block is its own block, after the cardio until it is moved up.
    await addBlock(page, 'Add block', 'Lifts');
    await renameBlock(page, 'Lifts', 'Arms');
    await addExercise(page, 'Arms', 'Curl', CURL.name);
    await expect(blockHeadings(page)).toHaveText([/^Warmup/, /^Upper/, /^Cardio/, /^Arms/]);

    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/reorder');
    await page.getByRole('button', { name: 'Arms block actions' }).click();
    await page.getByRole('menuitem', { name: 'Move up' }).click();
    await expect(blockHeadings(page)).toHaveText([/^Warmup/, /^Upper/, /^Arms/, /^Cardio/]);
    await reordered;

    await page.reload();
    await expect(blockHeadings(page)).toHaveText([/^Warmup/, /^Upper/, /^Arms/, /^Cardio/]);
    await expect(warmup.getByRole('listitem').filter({ hasNot: page.getByRole('textbox') })).toHaveText([/Cat cow/]);
    await expect(editorBlock(page, 'Upper')).toContainText(FACE_PULL.name);
    await expect(editorBlock(page, 'Upper')).not.toContainText(CURL.name);
    await expect(editorBlock(page, 'Arms')).toContainText(CURL.name);
    await expect(cardio.getByRole('textbox', { name: 'Cardio type' })).toHaveValue('Bike');

    const { rows } = await db.query(
      `SELECT type, label FROM workout_plan_blocks WHERE workout_plan_id = $1 ORDER BY position`,
      [planId],
    );
    expect(rows).toEqual([
      { type: 'mobility', label: 'Warmup' },
      { type: 'lifts', label: 'Upper' },
      { type: 'lifts', label: 'Arms' },
      { type: 'cardio', label: '' },
    ]);

    await page.goto('/gym/plans');
    await expect(page.getByRole('button', { name: 'Open Full Body' })).toBeVisible();
    await expect(page.getByText('Not set up', { exact: true })).toHaveCount(0);
  });
});

test.describe('gym blocks: logging', { tag: ['@gym'] }, () => {
  /** A block's title row on the session page: "<name>[ , done| , up next] <type> · <detail>". */
  const blockRow = (page: Page, name: string) =>
    page.getByRole('region', { name, exact: true }).getByRole('button', { name: new RegExp(`^${name}\\b`) }).first();
  const blockSection = (page: Page, name: string) => page.getByRole('region', { name, exact: true });
  const progress = (page: Page, done: number, total: number) => page.getByText(`${done} / ${total} ${total === 1 ? 'block' : 'blocks'} done`);

  /** From the session page: open an exercise in a block, log one set of `reps`, "Finish early" back to the list. */
  async function logOneSet(page: Page, block: string, ex: { id: number; name: string }, reps: number) {
    await blockSection(page, block).getByRole('button', { name: new RegExp(`^${ex.name}\\b`) }).click();
    await expect(page).toHaveURL(new RegExp(`/gym/logging/${ex.id}\\?block=\\d+$`));
    await expect(page.getByRole('heading', { name: ex.name })).toBeVisible();
    await setReps(page, reps);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText(`× ${reps}`);
    await saved;
    await page.getByRole('button', { name: 'Finish early' }).click();
    await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
  }

  async function doneWithBlock(page: Page, block: string) {
    const done = waitForApi(page, LOG_BLOCK);
    await blockSection(page, block).getByRole('button', { name: 'Done with this block' }).click();
    await expect(blockRow(page, block)).toHaveAccessibleName(new RegExp(`^${block} , done`));
    await done;
  }

  test('log a day block by block: done moves on, skipping ahead and going back work, two lifts blocks stay apart', async ({ page, api, db }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'mobility', label: 'Warmup', mobility_items: ['Leg swings'], position: 0 });
    await api.addPlanBlock(LEGS_PLAN, { type: 'lifts', label: 'Accessories', exercise_ids: [FACE_PULL.id] });
    await api.addPlanBlock(LEGS_PLAN, { type: 'cardio', cardio_type: 'Bike', cardio_minutes: 10 });
    await page.goto('/gym/logging');

    await expect(progress(page, 0, 4)).toBeVisible();
    await expect(blockRow(page, 'Warmup')).toHaveAccessibleName(/^Warmup , up next/);
    await expect(blockRow(page, 'Warmup')).toHaveAttribute('aria-expanded', 'true');
    for (const b of ['Lifts', 'Accessories', 'Bike']) await expect(blockRow(page, b)).toHaveAttribute('aria-expanded', 'false');

    // 1. Warmup: tick, done; the lifts block opens next.
    const ticked = waitForApi(page, 'PUT /workout/logs/blocks/:id/mobility');
    await page.getByRole('checkbox', { name: 'Leg swings' }).click();
    await ticked;
    await doneWithBlock(page, 'Warmup');
    await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next/);
    await expect(blockRow(page, 'Lifts')).toHaveAttribute('aria-expanded', 'true');
    await expect(progress(page, 1, 4)).toBeVisible();

    // 2. Lifts: each lifts block holds only its own exercises.
    await expect(blockSection(page, 'Lifts')).toContainText(LEGS.squat.name);
    await expect(blockSection(page, 'Lifts')).not.toContainText(FACE_PULL.name);
    await logOneSet(page, 'Lifts', LEGS.squat, 8);
    await expect(blockSection(page, 'Lifts').getByRole('region', { name: 'Done' })).toContainText(LEGS.squat.name);
    await doneWithBlock(page, 'Lifts');
    await expect(blockRow(page, 'Accessories')).toHaveAccessibleName(/^Accessories , up next/);
    await expect(blockRow(page, 'Accessories')).toHaveAttribute('aria-expanded', 'true');

    // 3. Skip ahead: log the cardio before Accessories. Accessories stays up next.
    await blockRow(page, 'Bike').click();
    await blockSection(page, 'Bike').getByRole('button').nth(1).click();
    await expect(page).toHaveURL(/\/gym\/logging\/cardio\/\d+$/);
    await pickSliderValue(page, page.getByRole('main'), 15);
    const cardio = waitForApi(page, 'PUT /workout/logs/blocks/:id/cardio');
    await page.getByRole('button', { name: 'Finish cardio' }).click();
    await expect(page).toHaveURL(/\/gym\/logging$/);
    await cardio;
    await expect(blockRow(page, 'Bike')).toHaveAccessibleName(/^Bike , done\s*Cardio · 15 min$/);
    await expect(blockRow(page, 'Accessories')).toHaveAccessibleName(/^Accessories , up next/);
    await expect(progress(page, 3, 4)).toBeVisible();

    // 4. Go back: a done block can be reopened, and it is up next again.
    await blockRow(page, 'Lifts').click();
    const undone = waitForApi(page, LOG_BLOCK);
    await blockSection(page, 'Lifts').getByRole('button', { name: 'Not done yet' }).click();
    await undone;
    await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next/);
    await expect(progress(page, 2, 4)).toBeVisible();
    await doneWithBlock(page, 'Lifts');

    // 5. Done again opens the one block left; its exercise is logged into it, then the workout is complete.
    await expect(blockRow(page, 'Accessories')).toHaveAttribute('aria-expanded', 'true');
    await logOneSet(page, 'Accessories', FACE_PULL, 12);
    await doneWithBlock(page, 'Accessories');
    await expect(page.getByRole('heading', { name: 'Workout complete' })).toBeVisible();
    await expect(page.getByText('All 4 blocks done')).toBeVisible();

    await page.reload();
    await expect(page.getByRole('heading', { name: 'Workout complete' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Back to Gym' })).toBeVisible();
    for (const b of ['Warmup', 'Lifts', 'Accessories', 'Bike']) await expect(blockRow(page, b)).toHaveAccessibleName(new RegExp(`^${b} , done`));

    const { rows } = await db.query(
      `SELECT b.label, b.type, b.done_at IS NOT NULL AS done,
              (SELECT array_agg(e.name ORDER BY e.name) FROM logged_exercises le JOIN exercises e ON e.id = le.exercise_id
                WHERE le.log_block_id = b.id AND le.deleted_at IS NULL) AS logged
         FROM workout_log_blocks b ORDER BY b.position`,
    );
    expect(rows).toEqual([
      { label: 'Warmup', type: 'mobility', done: true, logged: null },
      { label: '', type: 'lifts', done: true, logged: [LEGS.squat.name] },
      { label: 'Accessories', type: 'lifts', done: true, logged: [FACE_PULL.name] },
      { label: '', type: 'cardio', done: true, logged: null },
    ]);
  });

  test('add blocks mid-workout: they join today\'s log only, the plan is untouched', async ({ page, db }) => {
    await page.goto('/gym/logging');
    await expect(page.getByRole('heading', { name: 'Legs', level: 1 })).toBeVisible();
    await expect(page.getByText(/block done/)).toHaveCount(0);
    await expect(blockSection(page, 'Lifts').getByRole('button', { name: 'Done with this block' })).toHaveCount(0);

    let added = waitForApi(page, 'POST /workout/logs/blocks');
    await page.getByRole('button', { name: 'Add to this workout' }).click();
    await page.getByRole('menuitem', { name: 'Mobility' }).click();
    await added;
    await expect(blockRow(page, 'Mobility')).toHaveAttribute('aria-expanded', 'true');
    await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next/);
    await expect(progress(page, 0, 2)).toBeVisible();
    await expect(blockSection(page, 'Mobility').getByRole('button', { name: 'Done with this block' })).toBeVisible();

    const move = page.getByRole('textbox', { name: 'Add a move to Mobility' });
    for (const item of ['Hip circles', 'Pigeon stretch']) {
      const saved = waitForApi(page, LOG_BLOCK);
      await move.fill(item);
      await move.press('Enter');
      await expect(page.getByRole('checkbox', { name: item })).toBeVisible();
      await saved;
    }
    const ticked = waitForApi(page, 'PUT /workout/logs/blocks/:id/mobility');
    await page.getByRole('checkbox', { name: 'Hip circles' }).click();
    await ticked;

    added = waitForApi(page, 'POST /workout/logs/blocks');
    await page.getByRole('button', { name: 'Add to this workout' }).click();
    await page.getByRole('menuitem', { name: 'Cardio' }).click();
    await added;
    await expect(blockRow(page, 'Cardio')).toHaveAttribute('aria-expanded', 'true');

    await page.reload();
    await expect(progress(page, 0, 3)).toBeVisible();
    await expect(page.getByRole('main').getByRole('region', { name: /^(Lifts|Mobility|Cardio)$/ })).toHaveCount(3);
    await blockRow(page, 'Mobility').click();
    await expect(page.getByRole('checkbox', { name: 'Hip circles' })).toBeChecked();
    await expect(page.getByRole('checkbox', { name: 'Pigeon stretch' })).not.toBeChecked();

    const { rows } = await db.query(`SELECT type, plan_block_id IS NULL AS added FROM workout_log_blocks ORDER BY position`);
    expect(rows).toEqual([
      { type: 'lifts', added: false },
      { type: 'mobility', added: true },
      { type: 'cardio', added: true },
    ]);
    expect(await count(db, `workout_plan_blocks WHERE workout_plan_id = $1`, [LEGS_PLAN])).toBe(1);
  });

  test.describe('on a rest day', () => {
    test.use({ now: FRIDAY });

    test('unplanned day: "Nothing planned", Add first block, then an exercise opens its logger; it persists', async ({ page, db }) => {
      await page.goto('/gym/logging');
      await expect(page.getByText('Nothing planned', { exact: true })).toBeVisible();
      await expect(page.getByRole('link', { name: 'Set up plan' })).toHaveCount(0);

      const added = waitForApi(page, 'POST /workout/logs/blocks');
      await page.getByRole('button', { name: 'Add first block' }).click();
      await page.getByRole('menuitem', { name: 'Lifts' }).click();
      await added;
      await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next\s*No exercises yet$/);

      await page.getByRole('combobox', { name: 'Add an exercise…' }).fill('Face');
      await page.getByRole('option', { name: FACE_PULL.name }).click();
      await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
      await blockSection(page, 'Lifts').getByRole('button', { name: new RegExp(`^${FACE_PULL.name}\\b`) }).click();
      await expect(page).toHaveURL(new RegExp(`/gym/logging/${FACE_PULL.id}\\?block=\\d+$`));
      await expect(page.getByRole('heading', { name: FACE_PULL.name })).toBeVisible();
      await setReps(page, 10);
      const saved = waitForApi(page, SETS);
      await logButton(page, 1).click();
      await saved;
      await page.getByRole('button', { name: 'Finish early' }).click();

      await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
      await page.reload();
      await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/1 of 1 done$/);
      await expect(blockSection(page, 'Lifts').getByRole('region', { name: 'Done' })).toContainText(FACE_PULL.name);
      expect(await count(db, `workout_plan_blocks`)).toBe(3);
    });

    test('a routine with no blocks: Today offers Set up plan / Add first block; logging adds to today only', async ({ page, api, db }) => {
      const planId = await api.createPlan(PPL, 'Upper', 5);
      await page.goto('/gym');
      await expect(page.getByRole('link', { name: 'Set up plan' })).toBeVisible();
      await page.getByRole('link', { name: 'Add first block' }).click();

      await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
      await expect(page.getByText("Upper isn't set up yet")).toBeVisible();
      await expect(page.getByRole('link', { name: 'Set up plan' })).toHaveAttribute('href', `/gym/plans/${PPL}/days/${planId}`);
      const added = waitForApi(page, 'POST /workout/logs/blocks');
      await page.getByRole('button', { name: 'Add first block' }).click();
      await page.getByRole('menuitem', { name: 'Cardio' }).click();
      await added;

      await blockSection(page, 'Cardio').getByRole('button').nth(1).click();
      await expect(page).toHaveURL(/\/gym\/logging\/cardio\/\d+$/);
      await pickSliderValue(page, page.getByRole('main'), 20);
      const cardio = waitForApi(page, 'PUT /workout/logs/blocks/:id/cardio');
      await page.getByRole('button', { name: 'Finish cardio' }).click();
      await cardio;
      await expect(blockRow(page, 'Cardio')).toHaveAccessibleName(/^Cardio , done\s*20 min$/);

      expect(await count(db, `workout_plan_blocks WHERE workout_plan_id = $1`, [planId])).toBe(0);
      await page.reload();
      await expect(blockRow(page, 'Cardio')).toHaveAccessibleName(/^Cardio , done/);

      await page.goto(`/gym/plans/${PPL}/days/${planId}`);
      await expect(page.getByText('No blocks yet')).toBeVisible();
    });
  });
});
