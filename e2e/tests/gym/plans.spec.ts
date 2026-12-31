import type { Page } from '@playwright/test';
import { QUERY_ATTEMPTS, expect, failAllAttempts, feedbackGone, test, waitForApi, waitForApiCount } from '../../fixtures';
import { dragReorder } from '../../fixtures/drag';

// /gym/plans (the week schedule + routine library) and a routine's page (/gym/plans/:programId/days/:id).
// The risk here is losing a routine or its exercises, so every delete checks that only the clicked
// thing went away. Seed: program 1 "Push Pull Legs" (active): Push id 1 (Mon, exercises 1-4), Pull id 2
// (Wed, 5-8), Legs id 3 (Thu, 9-12: Back Squat, Romanian Deadlift, Leg Press, Leg Curl). The epoch is
// Thursday 2026-01-15; weeks start on Sunday.
//
// Desktop (lg) shows the week as seven day cards ("Friday: rest day. Choose routine"); mobile shows a
// list with one row per day ("Fri Rest"). Both open the same day picker. Only tests that use the week
// or drag something run on both projects; the rest of these pages is the same on desktop.

const PPL = 1;
const PUSH = 1;
const LEGS = 3;
const LEG_PRESS = 11;

const DAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/** The schedule's control for one weekday (0 = Sunday), whichever layout this project renders. */
function dayCell(page: Page, isMobile: boolean, dow: number) {
  const name = DAYS[dow];
  return isMobile
    ? page.getByRole('button', { name: new RegExp(`^${name.slice(0, 3)}\\b`) })
    : page.getByRole('button', { name: new RegExp(`^${name}: `) });
}

/** What the schedule shows on a weekday: "Rest" or the routine names ("Push + Legs"). */
async function expectDay(page: Page, isMobile: boolean, dow: number, routine: string | null) {
  const cell = dayCell(page, isMobile, dow);
  const shown = (routine ?? 'Rest').replace(/[+]/g, '\\+');
  if (isMobile) await expect(cell).toHaveAccessibleName(new RegExp(`^${DAYS[dow].slice(0, 3)} ${shown}\\b`));
  else await expect(cell).toHaveAccessibleName(`${DAYS[dow]}: ${routine ?? 'rest day'}. Choose routine`);
}

/** The /gym home week strip's link for a weekday of the epoch's week. */
const stripDay = (page: Page, dow: number) =>
  page.getByRole('list', { name: 'Days this week' }).getByRole('link', { name: new RegExp(`^${DAYS[dow]},`) });

async function openSchedule(page: Page) {
  await page.goto('/gym/plans');
  await expect(page.getByRole('combobox', { name: 'Program' })).toBeVisible();
}

async function openRoutine(page: Page, id: number, name: string, programId = PPL) {
  await page.goto(`/gym/plans/${programId}/days/${id}`);
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible();
}

const lifts = (page: Page) => page.getByRole('region', { name: /^Lifts/ });
/** Exercise names on the routine page, in order (row text is "<n> <name>"). */
async function expectLifts(page: Page, names: string[]) {
  await expect(lifts(page).getByRole('listitem').filter({ hasNotText: 'Add exercise' })).toHaveText(names.map((n, i) => new RegExp(`^\\s*${i + 1}\\s*${n}\\s*$`)));
}

/** Open the exercise's row in place and press one of its panel's buttons. */
async function rowAction(page: Page, exercise: string, action: string) {
  await lifts(page).getByRole('button', { name: new RegExp(`^\\d+ ${exercise}$`) }).click();
  await lifts(page).getByRole('button', { name: action, exact: true }).click();
}

async function count(db: import('pg').Client, sql: string, params: unknown[] = []): Promise<number> {
  const { rows } = await db.query(`SELECT count(*)::int AS n FROM ${sql}`, params);
  return rows[0].n;
}

/** The schedule page's own "New routine" button (a different one on desktop). */
async function newRoutine(page: Page, name: string) {
  await page.getByRole('button', { name: 'New routine' }).click();
  const dialog = page.getByRole('dialog', { name: 'New routine' });
  await dialog.getByRole('textbox', { name: 'Routine name' }).fill(name);
  const created = waitForApi(page, 'POST /workout/programs/:id/plans');
  await dialog.getByRole('button', { name: 'Create' }).click();
  await created;
  await expect(page.getByRole('button', { name: `Open ${name}` })).toBeVisible();
}

test.describe('gym plans: programs', { tag: ['@gym', '@phone-only'] }, () => {
  test('a new program: schedule a routine, make it active, delete the old one; /gym follows it', async ({ page, isMobile }) => {
    await openSchedule(page);
    const shown = page.getByRole('combobox', { name: 'Program' }).locator('option:checked');
    const programMenu = async (item: string) => {
      await page.getByRole('button', { name: 'Program actions' }).click();
      await page.getByRole('menuitem', { name: item }).click();
    };
    await programMenu('New program');
    const create = page.getByRole('dialog', { name: 'New program' });
    await create.getByRole('textbox', { name: 'Program name' }).fill('Upper Lower');
    const created = waitForApi(page, 'POST /workout/programs');
    await create.getByRole('button', { name: 'Create' }).click();
    await created;
    await expect(shown).toHaveText('Upper Lower');
    await expect(page.getByText('No routines in this program')).toBeVisible();

    await dayCell(page, isMobile, 5).click();
    await page.getByRole('dialog', { name: 'Friday' }).getByRole('button', { name: 'New routine for Friday' }).click();
    const routine = page.getByRole('dialog', { name: 'New routine for Friday' });
    await routine.getByRole('textbox', { name: 'Routine name' }).fill('Upper');
    const planned = waitForApi(page, 'POST /workout/programs/:id/plans');
    await routine.getByRole('button', { name: 'Create' }).click();
    await planned;
    await expectDay(page, isMobile, 5, 'Upper');

    const activated = waitForApi(page, 'POST /workout/programs/:id/activate');
    await page.getByRole('button', { name: 'Make active' }).click();
    await activated;
    await expect(page.getByText('Active', { exact: true })).toBeVisible();
    await page.reload();
    await expect(shown).toHaveText('Upper Lower');
    await expectDay(page, isMobile, 5, 'Upper');
    await expectDay(page, isMobile, 1, null);

    // The old program keeps its routines until it is deleted.
    await page.getByRole('combobox', { name: 'Program' }).selectOption({ label: 'Push Pull Legs' });
    await expectDay(page, isMobile, 1, 'Push');
    const dialog = page.getByRole('dialog', { name: 'Delete Push Pull Legs?' });
    await programMenu('Delete program');
    await expect(dialog).toContainText('Also deletes 3 routines. Logged workouts stay.');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(shown).toHaveText('Push Pull Legs');
    await programMenu('Delete program');
    const deleted = waitForApi(page, 'DELETE /workout/programs/:id');
    await dialog.getByRole('button', { name: 'Delete program' }).click();
    await deleted;
    await expect(shown).toHaveText('Upper Lower');
    await page.reload();
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option')).toHaveText(['Upper Lower']);
    await page.getByRole('button', { name: 'Program actions' }).click();
    await expect(page.getByRole('menuitem', { name: "Can't delete the active program" })).toBeDisabled();

    await page.goto('/gym');
    await expect(stripDay(page, 5)).toHaveAccessibleName(/^Friday, January 16, Upper\b/);
    await expect(stripDay(page, 1)).toHaveAccessibleName(/^Monday, January 12, rest day/);
  });

  test('starting with no programs: the first one is active, and takes a routine', async ({ page, db }) => {
    // The active program can't be deleted, so the state is arranged in the DB (README principle 7).
    for (const t of ['workout_plan_exercises', 'workout_plan_days', 'workout_plans', 'workout_programs']) await db.query(`DELETE FROM ${t}`);
    await page.goto('/gym/plans');
    await expect(page.getByText('No programs yet', { exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Create a program' }).click();
    const program = page.getByRole('dialog', { name: 'New program' });
    await program.getByRole('textbox', { name: 'Program name' }).fill('Full Body');
    await program.getByRole('button', { name: 'Create' }).click();
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Full Body');
    await expect(page.getByText('Active', { exact: true })).toBeVisible();

    await newRoutine(page, 'Arms');
    await page.reload();
    await expect(page.getByText('Active', { exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Open Arms' }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'Arms' })).toBeVisible();
    await expect(page.getByText('No days yet')).toBeVisible();
  });

  test('load error: "Couldn\'t load your programs", and Retry recovers', async ({ page, e2e }) => {
    await e2e.fault({ table: 'workout_programs', op: 'query', times: QUERY_ATTEMPTS });
    await failAllAttempts(page, /\/api\/workout\/programs$/, () => page.goto('/gym/plans'));
    await expect(page.getByRole('alert')).toContainText("Couldn't load your programs");
    await page.getByRole('button', { name: 'Retry' }).click();
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Push Pull Legs');
    await expect(page.getByRole('alert')).toHaveCount(0);
  });
});

test.describe('gym plans: scheduling', { tag: ['@gym'] }, () => {
  test('day picker: a day takes routines, gives one up, or becomes a rest day; the schedule and /gym show it', async ({ page, isMobile, db }) => {
    await openSchedule(page);
    await dayCell(page, isMobile, 5).click();
    const picker = page.getByRole('dialog', { name: 'Friday' });
    const option = (name: string) => picker.getByRole('button', { name: new RegExp(`^${name}\\b`) });
    await expect(option('Pull')).toContainText('also Wed');
    for (const name of ['Pull', 'Legs']) {
      const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
      await option(name).click();
      await assigned;
      await expect(option(name)).toContainText('On this day');
    }
    const cleared = waitForApi(page, 'DELETE /workout/plans/:id/assign-day');
    await option('Pull').click();
    await cleared;
    await expect(option('Pull')).not.toContainText('On this day');
    await page.keyboard.press('Escape');

    await dayCell(page, isMobile, 1).click();
    const rested = waitForApi(page, 'DELETE /workout/plans/:id/assign-day');
    await page.getByRole('dialog', { name: 'Monday' }).getByRole('button', { name: /^Rest day/ }).click();
    await rested;

    await page.reload();
    await expectDay(page, isMobile, 1, null);
    await expectDay(page, isMobile, 3, 'Pull');
    await expectDay(page, isMobile, 4, 'Legs');
    await expectDay(page, isMobile, 5, 'Legs');
    await expect(page.getByRole('button', { name: 'Open Push' })).toBeVisible();
    expect(await count(db, `workout_plan_exercises WHERE workout_plan_id = $1`, [PUSH])).toBe(4);
    await page.goto('/gym');
    await expect(stripDay(page, 5)).toHaveAccessibleName(/^Friday, January 16, Legs\b/);
    await expect(stripDay(page, 1)).toHaveAccessibleName(/^Monday, January 12, rest day/);
  });

  // Drag and drop is desktop only (the day columns render at lg).
  test('drag a new routine onto a day, and a day onto another (desktop)', { tag: ['@desktop-only'] }, async ({ page, e2e }) => {
    await openSchedule(page);
    await newRoutine(page, 'Arms');
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await page.getByRole('button', { name: 'Open Arms' }).dragTo(dayCell(page, false, 6));
    await assigned;
    await expectDay(page, false, 6, 'Arms');

    const gate = await e2e.hold('POST /workout/plans/:id/assign-day');
    const moved = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await dayCell(page, false, 3).getByText('Pull', { exact: true }).dragTo(dayCell(page, false, 2));
    await gate.arrived();
    await expectDay(page, false, 2, 'Pull'); // before the server answers
    await expectDay(page, false, 3, null);
    await gate.release();
    await moved;
    await page.reload();
    await expectDay(page, false, 6, 'Arms');
    await expectDay(page, false, 2, 'Pull');
    await expectDay(page, false, 3, null);
  });

  // Drag and drop is desktop only (the day columns render at lg).
  test('a failed move leaves the routine on its day (desktop)', { tag: ['@desktop-only'] }, async ({ page, e2e }) => {
    await openSchedule(page);
    // The second half: the new day is written, then taking the old one off fails.
    await e2e.fault({ table: 'workout_plan_days', op: 'delete', times: 1 });
    await dayCell(page, false, 3).getByText('Pull', { exact: true }).dragTo(dayCell(page, false, 2));
    await expect(page.getByRole('button', { name: 'Retry' })).toBeVisible();
    await expectDay(page, false, 3, 'Pull');
    await expectDay(page, false, 2, null);
    await page.reload();
    await expectDay(page, false, 3, 'Pull');
    await expectDay(page, false, 2, null);
  });
});

test.describe('gym plans: a routine', { tag: ['@gym'] }, () => {
  test('add a day, rename, delete, Undo: only that routine goes, and it comes back whole', { tag: ['@phone-only'] }, async ({ page, isMobile, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await page.getByRole('button', { name: 'Monday, also Push', pressed: false }).click();
    await assigned;

    await page.getByRole('button', { name: 'Routine actions' }).click();
    await page.getByRole('menuitem', { name: 'Rename' }).click();
    const dialog = page.getByRole('dialog', { name: 'Rename routine' });
    await expect(dialog.getByRole('textbox', { name: 'Routine name' })).toHaveValue('Legs');
    await dialog.getByRole('textbox', { name: 'Routine name' }).fill('Lower');
    const renamed = waitForApi(page, 'PATCH /workout/plans/:id');
    await dialog.getByRole('button', { name: 'Rename' }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'Lower' })).toBeVisible();
    await renamed;

    await page.getByRole('button', { name: 'Routine actions' }).click();
    const deleted = waitForApi(page, 'DELETE /workout/plans/:id');
    await page.getByRole('menuitem', { name: 'Delete routine' }).click();
    await deleted;
    await expect(page).toHaveURL(/\/gym\/plans\?program=1$/);
    await expect(page.getByRole('button', { name: 'Open Lower' })).toHaveCount(0);
    await expectDay(page, isMobile, 1, 'Push');
    await expectDay(page, isMobile, 3, 'Pull');
    await expectDay(page, isMobile, 4, null);
    const { rows } = await db.query(`SELECT name FROM workout_plans WHERE deleted_at IS NOT NULL`);
    expect(rows.map((r) => r.name)).toEqual(['Lower']);
    expect(await count(db, `workout_plan_exercises`)).toBe(12);

    const restored = waitForApi(page, 'POST /workout/plans/:id/restore');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(page.getByRole('heading', { level: 1, name: 'Lower' })).toBeVisible();
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
    await expect(page.getByRole('button', { name: 'Thursday', pressed: true })).toBeVisible();
    await openSchedule(page);
    await expectDay(page, isMobile, 1, 'Push + Lower');
    await expectDay(page, isMobile, 4, 'Lower');
  });

  test.describe('new exercise', { tag: ['@phone-only'] }, () => {
    test.use({ allowedErrors: [/status of 409/] });

    test('"Create and add": keeps what was typed, refuses a taken name, then creates and adds it', async ({ page, db }) => {
      await openRoutine(page, LEGS, 'Legs');
      await page.getByRole('button', { name: 'Add exercise' }).click();
      const dialog = page.getByRole('dialog', { name: 'Add to Lifts' });
      const search = dialog.getByRole('textbox', { name: 'Search' });
      await search.fill('Hip Thrust');
      await dialog.getByRole('button', { name: 'Create and add "Hip Thrust"' }).click();
      const name = dialog.getByRole('textbox', { name: 'Name' });
      await expect(name).toHaveValue('Hip Thrust');
      await dialog.getByRole('button', { name: 'Back' }).click();
      await expect(search).toHaveValue('Hip Thrust');
      await dialog.getByRole('button', { name: 'Create and add "Hip Thrust"' }).click();

      await dialog.getByRole('switch', { name: 'Unilateral' }).click();
      await dialog.getByRole('textbox', { name: 'Cues' }).fill('Chin tucked');
      await name.fill('Face Pull');
      await dialog.getByRole('button', { name: 'Create and add' }).click();
      await expect(dialog.getByText('An exercise with this name already exists')).toBeVisible();
      await expect(name).toBeFocused();

      await name.fill('Hip Thrust');
      const added = waitForApi(page, 'POST /workout/plans/:id/blocks/:blockId/exercises');
      await dialog.getByRole('button', { name: 'Create and add' }).click();
      await added;
      await expect(dialog).toHaveCount(0);
      await page.reload();
      await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl', 'Hip Thrust']);
      expect(await count(db, `exercises WHERE name = 'Hip Thrust' AND unilateral AND cues = 'Chin tucked'`)).toBe(1);
      expect(await count(db, `exercises`)).toBe(13);
    });
  });

  test('remove an exercise, then Undo: only that one goes, and it goes back in its place', { tag: ['@phone-only'] }, async ({ page, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    const removed = waitForApi(page, 'DELETE /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
    await rowAction(page, 'Romanian Deadlift', 'Remove');
    await expectLifts(page, ['Back Squat', 'Leg Press', 'Leg Curl']);
    await removed;
    expect(await count(db, `workout_plan_exercises WHERE workout_plan_id = $1`, [LEGS])).toBe(3);
    expect(await count(db, `workout_plan_exercises`)).toBe(11);
    expect(await count(db, `exercises WHERE name = 'Romanian Deadlift'`)).toBe(1);

    // Undo re-adds (to the end) and then reorders back to the old position.
    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await reordered;
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  test('edit an exercise: the rep rollover and your machine settings persist', { tag: ['@phone-only'] }, async ({ page, api }) => {
    await api.put(`/workout/exercises/${LEG_PRESS}/settings`, { machine_settings: [{ label: 'Pad', value: '2' }] });
    await openRoutine(page, LEGS, 'Legs');
    await rowAction(page, 'Leg Press', 'Edit exercise');
    const dialog = page.getByRole('dialog', { name: 'Edit Leg Press' });
    const rollover = dialog.getByLabel('Rep rollover', { exact: true });
    await expect(rollover).toHaveValue('12');
    await rollover.fill('15');
    await expect(dialog.getByLabel('Setting label')).toHaveValue('Pad');
    await dialog.getByRole('button', { name: 'Remove Pad' }).click();
    await dialog.getByRole('button', { name: 'Custom', exact: true }).click();
    await dialog.getByLabel('Setting label').fill('Seat');
    await dialog.getByLabel('Setting value').fill('4');
    await dialog.getByLabel('Notes', { exact: true }).fill('Feet high');
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(dialog.getByRole('button', { name: 'Saved' })).toBeVisible();
    await feedbackGone(page);
    await expect(dialog).toHaveCount(0);

    await page.reload();
    await rowAction(page, 'Leg Press', 'Edit exercise');
    await expect(rollover).toHaveValue('15');
    await expect(dialog.getByLabel('Setting label')).toHaveValue('Seat'); // the only one left
    await expect(dialog.getByLabel('Setting value')).toHaveValue('4');
    await expect(dialog.getByLabel('Notes', { exact: true })).toHaveValue('Feet high');
  });

  test('drag an exercise: only it moves, even past the next block, and it persists', async ({ page, api, isMobile }) => {
    await api.addPlanBlock(LEGS, { type: 'mobility' });
    await openRoutine(page, LEGS, 'Legs');
    const blockReorders: string[] = [];
    page.on('request', (r) => {
      if (r.url().endsWith('/blocks/reorder')) blockReorders.push(r.url());
    });
    const row = (name: string) => lifts(page).getByRole('listitem').filter({ hasText: name });
    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await dragReorder(page, row('Back Squat'), row('Leg Press'), isMobile);
    await reordered;
    await expectLifts(page, ['Romanian Deadlift', 'Leg Press', 'Back Squat', 'Leg Curl']); // and no row opened

    const again = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await dragReorder(page, row('Romanian Deadlift'), page.getByRole('heading', { level: 2, name: /^Mobility/ }), isMobile);
    await again;
    await page.reload();
    await expectLifts(page, ['Leg Press', 'Back Squat', 'Leg Curl', 'Romanian Deadlift']);
    await expect(page.getByRole('region', { name: /^(Lifts|Mobility)/ })).toHaveText([/^\s*1\s*Lifts/, /^\s*2\s*Mobility/]);
    expect(blockReorders).toEqual([]);
  });
});

test.describe('gym plans: blocks', { tag: ['@gym'] }, () => {
  test('mobility moves: rapid Move up/down keep the final order, and add and remove still work', { tag: ['@phone-only'] }, async ({ page, api, e2e }) => {
    const BLOCK = 'PATCH /workout/plans/:id/blocks/:blockId';
    await api.addPlanBlock(LEGS, { type: 'mobility', label: 'Warmup', mobility_items: ['Leg swings', 'Hip circles', 'Cat cow', 'Ankle rocks'] });
    await openRoutine(page, LEGS, 'Legs');
    const mobility = page.getByRole('region', { name: /^Warmup/ });
    const moves = mobility.getByRole('listitem').filter({ hasNot: page.getByRole('textbox') });
    const expectMoves = (names: string[]) => expect(moves).toHaveText(names.map((n) => new RegExp(n)));

    const firstSave = await e2e.hold(BLOCK);
    const allSaved = waitForApiCount(page, BLOCK, 4);
    await mobility.getByRole('button', { name: 'Ankle rocks' }).click();
    const up = mobility.getByRole('button', { name: 'Move Ankle rocks up' });
    await up.focus();
    for (let i = 0; i < 3; i++) await page.keyboard.press('Enter');
    await expect(up).toBeDisabled();
    await expect(mobility.getByRole('button', { name: 'Move Ankle rocks down' })).toBeFocused();
    await page.keyboard.press('Enter');
    await expectMoves(['Leg swings', 'Ankle rocks', 'Hip circles', 'Cat cow']);
    await firstSave.arrived();
    await firstSave.release();
    await allSaved;
    await page.reload();
    await expectMoves(['Leg swings', 'Ankle rocks', 'Hip circles', 'Cat cow']);

    const added = waitForApi(page, BLOCK);
    await mobility.getByRole('textbox', { name: 'Add to Warmup' }).fill('Pigeon');
    await mobility.getByRole('textbox', { name: 'Add to Warmup' }).press('Enter');
    await added;
    const removed = waitForApi(page, BLOCK);
    await mobility.getByRole('button', { name: 'Cat cow' }).click();
    await mobility.getByRole('button', { name: 'Remove', exact: true }).click();
    await removed;
    await page.reload();
    await expectMoves(['Leg swings', 'Ankle rocks', 'Hip circles', 'Pigeon']);
  });

  test('delete a block, then Undo: it comes back in its place with its exercises', { tag: ['@phone-only'] }, async ({ page, api, db }) => {
    await api.addPlanBlock(LEGS, { type: 'cardio' });
    await openRoutine(page, LEGS, 'Legs');
    const deleted = waitForApi(page, 'DELETE /workout/plans/:id/blocks/:blockId');
    await page.getByRole('button', { name: 'Lifts block actions' }).click();
    await page.getByRole('menuitem', { name: 'Delete block' }).click();
    await expect(lifts(page)).toHaveCount(0);
    await deleted;
    expect(await count(db, `workout_plan_exercises WHERE workout_plan_id = $1`, [LEGS])).toBe(0);
    const restored = waitForApi(page, 'POST /workout/plans/:id/blocks');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await page.reload();
    await expect(page.getByRole('region', { name: /^(Lifts|Cardio)/ })).toHaveText([/^\s*1\s*Lifts/, /^\s*2\s*Cardio/]);
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  // The next test drags a block with the mouse.
  test('drag a block by its heading: it moves as a whole, is announced and persists', { tag: ['@phone-only'] }, async ({ page, api, isMobile }) => {
    await api.addPlanBlock(LEGS, { type: 'mobility' });
    await api.addPlanBlock(LEGS, { type: 'cardio' });
    await openRoutine(page, LEGS, 'Legs');
    const block = page.getByRole('region', { name: /^(Lifts|Mobility|Cardio)/ });
    const heading = (name: string) => page.getByRole('heading', { level: 2, name: new RegExp(`^${name}`) });
    const moved = waitForApi(page, 'PUT /workout/plans/:id/blocks/reorder');
    await dragReorder(page, heading('Lifts'), heading('Mobility'), isMobile, { foldsOnPickup: true });
    await moved;
    await expect(page.getByText('Lifts moved to number 2')).toBeAttached();
    await page.reload();
    await expect(block).toHaveText([/^\s*1\s*Mobility/, /^\s*2\s*Lifts/, /^\s*3\s*Cardio/]);
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  // Mouse and Escape.
  test('holding a block folds every block and keeps its heading under the pointer; Escape puts it back', { tag: ['@desktop-only'] }, async ({ page, api }) => {
    await api.addPlanBlock(LEGS, { type: 'cardio' });
    await openRoutine(page, LEGS, 'Legs');
    const heading = page.getByRole('heading', { level: 2, name: /^Cardio/ });
    const exercise = page.getByText('Back Squat');
    const before = (await heading.boundingBox())!;
    const pointer = { x: before.x + 20, y: before.y + before.height / 2 };
    await page.mouse.move(pointer.x, pointer.y);
    await page.mouse.down();
    await page.mouse.move(pointer.x, pointer.y + 8, { steps: 2 });
    await expect(exercise).toBeHidden();
    const held = (await page.locator('[data-dnd-dragging]').boundingBox())!;
    expect(held.y).toBeLessThan(pointer.y + 8);
    expect(held.y + held.height).toBeGreaterThan(pointer.y + 8);

    await page.keyboard.press('Escape');
    await page.mouse.up();
    await expect(exercise).toBeVisible();
    await expect(page.getByRole('region', { name: /^(Lifts|Cardio)/ })).toHaveText([/^\s*1\s*Lifts/, /^\s*2\s*Cardio/]);
  });
});
