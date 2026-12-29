import type { Page } from '@playwright/test';
import { expect, test, waitForApi, waitForApiCount } from '../../fixtures';
import { dragReorder } from '../../fixtures/drag';

// /gym/plans (the week schedule + routine library) and a routine's page (/gym/plans/:programId/days/:id).
// The risk here is losing a routine or its exercises, so every delete checks that only the clicked
// thing went away. Seed: program 1 "Push Pull Legs" (active): Push id 1 (Mon, exercises 1-4), Pull id 2
// (Wed, 5-8), Legs id 3 (Thu, 9-12: Back Squat, Romanian Deadlift, Leg Press, Leg Curl). The epoch is
// Thursday 2026-01-15; weeks start on Sunday.
//
// Desktop (lg) shows the week as seven day cards ("Friday: rest day. Choose routine"); mobile shows a
// list with one row per day ("Fri Rest"). Both open the same day picker.

const PPL = 1;
const PUSH = 1;
const LEGS = 3;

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

test.describe('gym plans: programs', { tag: ['@gym'] }, () => {
  test('create a program, schedule a routine, make it active: /gym follows it', async ({ page, isMobile, db }) => {
    await openSchedule(page);
    await page.getByRole('button', { name: 'Program actions' }).click();
    await page.getByRole('menuitem', { name: 'New program' }).click();
    const create = page.getByRole('dialog', { name: 'New program' });
    await create.getByRole('textbox', { name: 'Program name' }).fill('Upper Lower');
    const created = waitForApi(page, 'POST /workout/programs');
    await create.getByRole('button', { name: 'Create' }).click();
    await created;

    // The new program is shown, not active (Push Pull Legs still is), with an empty week.
    await expect(page.getByRole('combobox', { name: 'Program' })).toHaveValue(/\d+/);
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Upper Lower');
    await expect(page.getByRole('button', { name: 'Make active' })).toBeVisible();
    await expect(page.getByText('No routines in this program')).toBeVisible();

    // A routine for Friday, straight from the day picker.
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
    // The active program with routines is the one shown first.
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Upper Lower');
    await expect(page.getByText('Active', { exact: true })).toBeVisible();
    await expectDay(page, isMobile, 5, 'Upper');
    await expectDay(page, isMobile, 1, null);
    // The old program is no longer active, and still has its routines.
    await page.getByRole('combobox', { name: 'Program' }).selectOption({ label: 'Push Pull Legs' });
    await expect(page.getByRole('button', { name: 'Make active' })).toBeVisible();
    await expectDay(page, isMobile, 1, 'Push');

    const { rows } = await db.query(`SELECT name FROM workout_programs WHERE is_active ORDER BY id`);
    expect(rows.map((r) => r.name)).toEqual(['Upper Lower']);

    // /gym's week strip follows the new active program.
    await page.goto('/gym');
    await expect(stripDay(page, 5)).toHaveAccessibleName(/^Friday, January 16, Upper\b/);
    await expect(stripDay(page, 1)).toHaveAccessibleName(/^Monday, January 12, rest day/);
    await expect(stripDay(page, 3)).toHaveAccessibleName(/^Wednesday, January 14, rest day/);
  });

  test('delete a program: it goes with its routines, and the active one is shown', async ({ page, api }) => {
    const { program } = await api.post<{ program: { ID: number } }>('/workout/programs', { name: 'Upper Lower' });
    await api.createPlan(program.ID, 'Upper', 4);
    await api.createPlan(program.ID, 'Lower');
    await page.goto(`/gym/plans?program=${program.ID}`);
    const shown = page.getByRole('combobox', { name: 'Program' }).locator('option:checked');
    await expect(shown).toHaveText('Upper Lower');

    const openDelete = async () => {
      await page.getByRole('button', { name: 'Program actions' }).click();
      await page.getByRole('menuitem', { name: 'Delete program' }).click();
    };
    const dialog = page.getByRole('dialog', { name: 'Delete Upper Lower?' });
    await openDelete();
    await expect(dialog).toContainText('Also deletes 2 routines. Logged workouts stay.');
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(shown).toHaveText('Upper Lower');

    await openDelete();
    const deleted = waitForApi(page, 'DELETE /workout/programs/:id');
    await dialog.getByRole('button', { name: 'Delete program' }).click();
    await deleted;
    await expect(page.getByText('Deleted Upper Lower', { exact: true })).toBeVisible();
    await expect(shown).toHaveText('Push Pull Legs');
    await page.reload();
    await expect(shown).toHaveText('Push Pull Legs');
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option')).toHaveCount(1);

    await page.getByRole('button', { name: 'Program actions' }).click();
    await expect(page.getByRole('menuitem', { name: "Can't delete the active program" })).toBeDisabled();
  });

  test('empty state: with no programs, "Create a program" makes an active one', async ({ page, db }) => {
    // The active program can't be deleted, so the state is arranged in the DB (README principle 7).
    for (const t of ['workout_plan_exercises', 'workout_plan_days', 'workout_plans', 'workout_programs']) await db.query(`DELETE FROM ${t}`);
    await page.goto('/gym/plans');
    await expect(page.getByText('No programs yet', { exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Create a program' }).click();
    const dialog = page.getByRole('dialog', { name: 'New program' });
    await dialog.getByRole('textbox', { name: 'Program name' }).fill('Full Body');
    const created = waitForApi(page, 'POST /workout/programs');
    await dialog.getByRole('button', { name: 'Create' }).click();
    await created;
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Full Body');
    await page.reload();
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Full Body');
    await expect(page.getByText('Active', { exact: true })).toBeVisible(); // the first program is made active
    await expect(page.getByText('No routines in this program')).toBeVisible();
  });

  test('load error: "Couldn\'t load your programs", and Retry recovers', async ({ page, e2e }) => {
    await e2e.fault({ table: 'workout_programs', op: 'query', times: 3 }); // the first try and both auto-retries
    const failed = () =>
      page.waitForResponse((r) => r.url().includes('/api/workout/programs') && r.status() === 500);
    const failures = (async () => {
      for (let i = 0; i < 3; i++) {
        await failed();
        await page.clock.runFor(5_000); // skip the retry backoff
      }
    })();
    await page.goto('/gym/plans');
    await failures;
    await expect(page.getByRole('alert')).toContainText("Couldn't load your programs");
    await page.getByRole('button', { name: 'Retry' }).click();
    await expect(page.getByRole('combobox', { name: 'Program' }).locator('option:checked')).toHaveText('Push Pull Legs');
    await expect(page.getByRole('alert')).toHaveCount(0);
  });
});

test.describe('gym plans: routines', { tag: ['@gym'] }, () => {
  test('create a routine: it joins the library and persists', async ({ page, db }) => {
    await openSchedule(page);
    await page.getByRole('button', { name: 'New routine' }).click();
    const dialog = page.getByRole('dialog', { name: 'New routine' });
    await dialog.getByRole('textbox', { name: 'Routine name' }).fill('Arms');
    const created = waitForApi(page, 'POST /workout/programs/:id/plans');
    await dialog.getByRole('button', { name: 'Create' }).click();
    await created;
    await expect(page.getByRole('button', { name: 'Open Arms' })).toBeVisible();
    await page.reload();
    await page.getByRole('button', { name: 'Open Arms' }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'Arms' })).toBeVisible();
    await expect(page.getByText('No days yet')).toBeVisible();
    expect(await count(db, `workout_plans WHERE deleted_at IS NULL`)).toBe(4);
  });

  test('rename a routine: the new name persists, exercises and days stay', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    await page.getByRole('button', { name: 'Routine actions' }).click();
    await page.getByRole('menuitem', { name: 'Rename' }).click();
    const dialog = page.getByRole('dialog', { name: 'Rename routine' });
    await expect(dialog.getByRole('textbox', { name: 'Routine name' })).toHaveValue('Legs');
    await dialog.getByRole('textbox', { name: 'Routine name' }).fill('Lower');
    const renamed = waitForApi(page, 'PATCH /workout/plans/:id');
    await dialog.getByRole('button', { name: 'Rename' }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'Lower' })).toBeVisible();
    await renamed;
    await page.reload();
    await expect(page.getByRole('heading', { level: 1, name: 'Lower' })).toBeVisible();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
    await expect(page.getByRole('button', { name: 'Thursday', pressed: true })).toBeVisible();
  });

  test('delete a routine: only that routine leaves the schedule', async ({ page, isMobile, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    await page.getByRole('button', { name: 'Routine actions' }).click();
    const deleted = waitForApi(page, 'DELETE /workout/plans/:id');
    await page.getByRole('menuitem', { name: 'Delete routine' }).click();
    await deleted;
    await expect(page).toHaveURL(/\/gym\/plans\?program=1$/);
    await expect(page.getByText('Deleted Legs', { exact: true })).toBeVisible();
    await page.reload();
    await expect(page.getByRole('button', { name: 'Open Legs' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Open Push' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Open Pull' })).toBeVisible();
    await expectDay(page, isMobile, 4, null);
    await expectDay(page, isMobile, 1, 'Push');
    await expectDay(page, isMobile, 3, 'Pull');
    // Soft delete: Legs is marked deleted, the others and every routine's exercises are untouched.
    const { rows } = await db.query(`SELECT name FROM workout_plans WHERE deleted_at IS NOT NULL`);
    expect(rows.map((r) => r.name)).toEqual(['Legs']);
    expect(await count(db, `workout_plans WHERE deleted_at IS NULL`)).toBe(2);
    expect(await count(db, `workout_plan_exercises`)).toBe(12);
    expect(await count(db, `exercises`)).toBe(12);
  });

  test('delete a routine, then Undo: it comes back with its day and exercises', async ({ page, isMobile }) => {
    await openRoutine(page, LEGS, 'Legs');
    await page.getByRole('button', { name: 'Routine actions' }).click();
    const deleted = waitForApi(page, 'DELETE /workout/plans/:id');
    await page.getByRole('menuitem', { name: 'Delete routine' }).click();
    await deleted;
    const restored = waitForApi(page, 'POST /workout/plans/:id/restore');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(page.getByRole('heading', { level: 1, name: 'Legs' })).toBeVisible();
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
    await expect(page.getByRole('button', { name: 'Thursday', pressed: true })).toBeVisible();
    await openSchedule(page);
    await expectDay(page, isMobile, 4, 'Legs');
  });
});

test.describe('gym plans: routine exercises', { tag: ['@gym'] }, () => {
  test('add an existing exercise: it goes to the end and persists', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    await page.getByRole('button', { name: 'Add exercise' }).click();
    const dialog = page.getByRole('dialog', { name: 'Add to Lifts' });
    await dialog.getByRole('textbox', { name: 'Search' }).fill('Face');
    const added = waitForApi(page, 'POST /workout/plans/:id/blocks/:blockId/exercises');
    await dialog.getByRole('button', { name: 'Face Pull' }).click();
    await expect(dialog).toHaveCount(0);
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl', 'Face Pull']);
    await added;
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl', 'Face Pull']);
  });

  test('"Create and add": opens a form with the typed name, then creates and adds the exercise', async ({ page, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    await page.getByRole('button', { name: 'Add exercise' }).click();
    const dialog = page.getByRole('dialog', { name: 'Add to Lifts' });
    await dialog.getByRole('textbox', { name: 'Search' }).fill('Hip Thrust');
    await dialog.getByRole('button', { name: 'Create and add "Hip Thrust"' }).click();

    await expect(dialog.getByRole('textbox', { name: 'Name' })).toHaveValue('Hip Thrust');
    expect(await count(db, `exercises WHERE name = 'Hip Thrust'`)).toBe(0);
    await dialog.getByRole('switch', { name: 'Unilateral' }).click();
    await dialog.getByRole('textbox', { name: 'Cues' }).fill('Chin tucked');
    const added = waitForApi(page, 'POST /workout/plans/:id/blocks/:blockId/exercises');
    await dialog.getByRole('button', { name: 'Create and add' }).click();
    await added;
    await expect(dialog).toHaveCount(0);
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl', 'Hip Thrust']);
    expect(await count(db, `exercises WHERE name = 'Hip Thrust' AND unilateral AND cues = 'Chin tucked'`)).toBe(1);
  });

  test.describe('taken name', () => {
    test.use({ allowedErrors: [/status of 409/] });

    test('"Create and add": Back keeps the search text, and a taken name shows on the field', async ({ page, db }) => {
      await openRoutine(page, LEGS, 'Legs');
      await page.getByRole('button', { name: 'Add exercise' }).click();
      const dialog = page.getByRole('dialog', { name: 'Add to Lifts' });
      const search = dialog.getByRole('textbox', { name: 'Search' });
      await search.fill('Bulga');
      await dialog.getByRole('button', { name: 'Create and add "Bulga"' }).click();
      await dialog.getByRole('button', { name: 'Back' }).click();
      await expect(search).toHaveValue('Bulga');
      await expect(search).toBeFocused();

      await dialog.getByRole('button', { name: 'Create and add "Bulga"' }).click();
      const name = dialog.getByRole('textbox', { name: 'Name' });
      await name.fill('Face Pull');
      await dialog.getByRole('button', { name: 'Create and add' }).click();
      await expect(dialog.getByText('An exercise with this name already exists')).toBeVisible();
      await expect(name).toBeFocused();
      expect(await count(db, `exercises WHERE name IN ('Bulga', 'Face Pull')`)).toBe(1);
    });
  });

  test('remove an exercise: only that one goes, the rest keep their order', async ({ page, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    const removed = waitForApi(page, 'DELETE /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
    await rowAction(page, 'Romanian Deadlift', 'Remove');
    await expectLifts(page, ['Back Squat', 'Leg Press', 'Leg Curl']);
    await removed;
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Leg Press', 'Leg Curl']);
    // Only the routine link went: the exercise stays in the library, other routines are untouched.
    expect(await count(db, `workout_plan_exercises WHERE workout_plan_id = $1`, [LEGS])).toBe(3);
    expect(await count(db, `workout_plan_exercises`)).toBe(11);
    expect(await count(db, `exercises WHERE name = 'Romanian Deadlift'`)).toBe(1);
  });

  test('remove an exercise, then Undo: it goes back in its place', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    const removed = waitForApi(page, 'DELETE /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
    await rowAction(page, 'Romanian Deadlift', 'Remove');
    await removed;
    // Undo re-adds (to the end) and then reorders back to the old position.
    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
    await reordered;
    await page.reload();
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  test('drag an exercise to a new place: it saves without opening the row, and persists', async ({ page, isMobile }) => {
    await openRoutine(page, LEGS, 'Legs');
    const row = (name: string) => lifts(page).getByRole('listitem').filter({ hasText: name });
    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await dragReorder(page, row('Back Squat'), row('Leg Press'), isMobile);
    await reordered;
    await expectLifts(page, ['Romanian Deadlift', 'Leg Press', 'Back Squat', 'Leg Curl']);
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await page.reload();
    await expectLifts(page, ['Romanian Deadlift', 'Leg Press', 'Back Squat', 'Leg Curl']);
  });

  test('edit an exercise: the rep rollover persists', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    await rowAction(page, 'Leg Press', 'Edit exercise');
    const dialog = page.getByRole('dialog', { name: 'Edit Leg Press' });
    const rollover = dialog.getByLabel('Rep rollover', { exact: true });
    await expect(rollover).toHaveValue('12');
    await rollover.fill('15');
    const saved = waitForApi(page, 'PUT /workout/exercises/:id');
    await dialog.getByRole('button', { name: 'Save' }).click();
    await saved;
    await expect(dialog).toHaveCount(0);
    await page.reload();
    await rowAction(page, 'Leg Press', 'Edit exercise');
    await expect(page.getByRole('dialog', { name: 'Edit Leg Press' }).getByLabel('Rep rollover', { exact: true })).toHaveValue('15');
  });
});

test.describe('gym plans: machine settings', { tag: ['@gym'] }, () => {
  test('edit an exercise: your own machine settings persist, and can be cleared', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    await rowAction(page, 'Leg Press', 'Edit exercise');
    let dialog = page.getByRole('dialog', { name: 'Edit Leg Press' });
    await dialog.getByRole('button', { name: 'Add setting' }).click();
    await dialog.getByLabel('Setting label').fill('Seat');
    await dialog.getByLabel('Setting value').fill('4');
    const saved = waitForApi(page, 'PUT /workout/exercises/:id/settings');
    await dialog.getByRole('button', { name: 'Save' }).click();
    await saved;
    await expect(dialog).toHaveCount(0);
    await page.reload();
    await rowAction(page, 'Leg Press', 'Edit exercise');
    dialog = page.getByRole('dialog', { name: 'Edit Leg Press' });
    await expect(dialog.getByLabel('Setting label')).toHaveValue('Seat');
    await expect(dialog.getByLabel('Setting value')).toHaveValue('4');
    await dialog.getByRole('button', { name: 'Remove setting' }).click();
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(dialog).toHaveCount(0);
    await page.reload();
    await rowAction(page, 'Leg Press', 'Edit exercise');
    await expect(page.getByRole('dialog', { name: 'Edit Leg Press' }).getByLabel('Setting label')).toHaveCount(0);
  });
});

test.describe('gym plans: scheduling', { tag: ['@gym'] }, () => {
  test('day picker: put a routine on a free day; the schedule and /gym show it', async ({ page, isMobile }) => {
    await openSchedule(page);
    await dayCell(page, isMobile, 5).click();
    const picker = page.getByRole('dialog', { name: 'Friday' });
    await expect(picker.getByRole('button', { name: /^Pull\b/ })).toContainText('also Wed');
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await picker.getByRole('button', { name: /^Pull\b/ }).click();
    await assigned;
    await page.keyboard.press('Escape');
    await expectDay(page, isMobile, 5, 'Pull');
    await page.reload();
    await expectDay(page, isMobile, 5, 'Pull');
    await expectDay(page, isMobile, 3, 'Pull'); // a routine can be on several days
    await page.goto('/gym');
    await expect(stripDay(page, 5)).toHaveAccessibleName(/^Friday, January 16, Pull\b/);
    await expect(stripDay(page, 3)).toHaveAccessibleName(/^Wednesday, January 14, Pull\b/);
  });

  test('day picker: "Rest day" clears a day and keeps the routine', async ({ page, isMobile, db }) => {
    await openSchedule(page);
    await dayCell(page, isMobile, 1).click();
    const cleared = waitForApi(page, 'DELETE /workout/plans/:id/assign-day');
    await page.getByRole('dialog', { name: 'Monday' }).getByRole('button', { name: /^Rest day/ }).click();
    await expectDay(page, isMobile, 1, null);
    await cleared;
    await page.reload();
    await expectDay(page, isMobile, 1, null);
    await expect(page.getByRole('button', { name: 'Open Push' })).toBeVisible();
    expect(await count(db, `workout_plan_exercises WHERE workout_plan_id = $1`, [PUSH])).toBe(4);
  });

  test('day picker: a day takes a second routine, and tapping one again takes it off', async ({ page, isMobile, db }) => {
    await openSchedule(page);
    await dayCell(page, isMobile, 1).click();
    const picker = page.getByRole('dialog', { name: 'Monday' });
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await picker.getByRole('button', { name: /^Legs\b/ }).click();
    await assigned;
    await expect(picker.getByRole('button', { name: /^Push\b/ })).toContainText('On this day');
    await expect(picker.getByRole('button', { name: /^Legs\b/ })).toContainText('On this day');
    await page.keyboard.press('Escape');
    await page.reload();
    await expectDay(page, isMobile, 1, 'Push + Legs');
    await expectDay(page, isMobile, 4, 'Legs');

    await dayCell(page, isMobile, 1).click();
    const cleared = waitForApi(page, 'DELETE /workout/plans/:id/assign-day');
    await page.getByRole('dialog', { name: 'Monday' }).getByRole('button', { name: /^Push\b/ }).click();
    await cleared;
    await page.keyboard.press('Escape');
    await page.reload();
    await expectDay(page, isMobile, 1, 'Legs');
    expect(await count(db, `workout_plan_days WHERE day_of_week = 1`)).toBe(1);
  });

  test('routine page: a day another routine is on can be added without moving it', async ({ page, isMobile, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    const monday = page.getByRole('button', { name: 'Monday, also Push' });
    await expect(monday).toHaveAttribute('aria-pressed', 'false');
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await monday.click();
    await assigned;
    await page.reload();
    await expect(page.getByRole('button', { name: 'Monday, also Push' })).toHaveAttribute('aria-pressed', 'true');
    await expect(page.getByRole('button', { name: 'Thursday', pressed: true })).toBeVisible();

    await openSchedule(page);
    await expectDay(page, isMobile, 1, 'Push + Legs');
    await expectDay(page, isMobile, 4, 'Legs');
    expect(await count(db, `workout_plan_days WHERE day_of_week = 1`)).toBe(2);
    await page.goto('/gym');
    await expect(stripDay(page, 1)).toHaveAccessibleName(/^Monday, January 12, Push\b/);
  });

  test('drag a routine from the library onto a day (desktop)', async ({ page, isMobile }) => {
    test.skip(isMobile, 'drag and drop is desktop only (the day columns render at lg)');
    await openSchedule(page);
    const assigned = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await page.getByRole('button', { name: 'Open Legs' }).dragTo(dayCell(page, false, 6));
    await expectDay(page, false, 6, 'Legs');
    await assigned;
    await page.reload();
    await expectDay(page, false, 6, 'Legs');
    await expectDay(page, false, 4, 'Legs');
  });

  test('drag a day onto another day moves the routine at once (desktop)', async ({ page, e2e, isMobile }) => {
    test.skip(isMobile, 'drag and drop is desktop only (the day columns render at lg)');
    await openSchedule(page);
    const gate = await e2e.hold('POST /workout/plans/:id/assign-day');
    const moved = waitForApi(page, 'POST /workout/plans/:id/assign-day');
    await dayCell(page, false, 3).getByText('Pull', { exact: true }).dragTo(dayCell(page, false, 2));
    await gate.arrived();
    await expectDay(page, false, 2, 'Pull');
    await expectDay(page, false, 3, null);
    await gate.release();
    await moved;
    await page.reload();
    await expectDay(page, false, 2, 'Pull');
    await expectDay(page, false, 3, null);
  });

  test('a failed move leaves the routine on its day (desktop)', async ({ page, e2e, isMobile }) => {
    test.skip(isMobile, 'drag and drop is desktop only (the day columns render at lg)');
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

test.describe('gym plans: blocks', { tag: ['@gym'] }, () => {
  const BLOCK = 'PATCH /workout/plans/:id/blocks/:blockId';

  async function addBlock(page: Page, type: 'Mobility' | 'Lifts' | 'Cardio') {
    const created = waitForApi(page, 'POST /workout/plans/:id/blocks');
    await page.getByRole('button', { name: 'Add block' }).click();
    await page.getByRole('menuitem', { name: type }).click();
    await created;
    return page.getByRole('region', { name: new RegExp(`^${type}`) });
  }

  test('mobility moves: add and remove persist', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    const mobility = await addBlock(page, 'Mobility');
    const moves = mobility.getByRole('listitem').filter({ hasNot: page.getByRole('textbox') });
    await mobility.getByRole('button', { name: 'Add move' }).click();
    for (const item of ['Cat cow', 'Leg swings']) {
      const saved = waitForApi(page, BLOCK);
      await mobility.getByRole('textbox', { name: 'Add to Mobility' }).fill(item);
      await mobility.getByRole('textbox', { name: 'Add to Mobility' }).press('Enter');
      await saved;
    }
    await page.reload();
    await expect(moves).toHaveText(['Cat cow', 'Leg swings'].map((t) => new RegExp(t)));

    const saved = waitForApi(page, BLOCK);
    await mobility.getByRole('button', { name: 'Cat cow' }).click();
    await mobility.getByRole('button', { name: 'Remove', exact: true }).click();
    await expect(moves).toHaveText([/Leg swings/]);
    await saved;
    await page.reload();
    await expect(moves).toHaveText([/Leg swings/]);
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  test('mobility moves: drag and rapid Move up/down keep the final order, with the add row still working', async ({ page, api, e2e, isMobile }) => {
    await api.addPlanBlock(LEGS, { type: 'mobility', label: 'Warmup', mobility_items: ['Cat cow', 'Leg swings', 'Hip circles', 'Ankle rocks'] });
    await openRoutine(page, LEGS, 'Legs');
    const mobility = page.getByRole('region', { name: /^Warmup/ });
    const moves = mobility.getByRole('listitem').filter({ hasNot: page.getByRole('textbox') });
    const row = (name: string) => moves.filter({ hasText: name });
    const expectMoves = (names: string[]) => expect(moves).toHaveText(names.map((n) => new RegExp(n)));

    const dragged = waitForApi(page, BLOCK);
    await row('Cat cow').evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await dragReorder(page, row('Cat cow'), row('Hip circles'), isMobile);
    await dragged;
    await expectMoves(['Leg swings', 'Hip circles', 'Cat cow', 'Ankle rocks']);

    const firstSave = await e2e.hold(BLOCK);
    const allSaved = waitForApiCount(page, BLOCK, 4);
    await row('Ankle rocks').getByRole('button', { name: 'Ankle rocks' }).click();
    const up = mobility.getByRole('button', { name: 'Move Ankle rocks up' });
    await up.focus();
    for (let i = 0; i < 3; i++) await page.keyboard.press('Enter');
    await expect(up).toBeDisabled();
    const down = mobility.getByRole('button', { name: 'Move Ankle rocks down' });
    await expect(down).toBeFocused();
    await page.keyboard.press('Enter');
    const finalOrder = ['Leg swings', 'Ankle rocks', 'Hip circles', 'Cat cow'];
    await expectMoves(finalOrder);
    await firstSave.arrived();
    await firstSave.release();
    await allSaved;
    await page.reload();
    await expectMoves(finalOrder);

    const added = waitForApi(page, BLOCK);
    await mobility.getByRole('textbox', { name: 'Add to Warmup' }).fill('Pigeon');
    await mobility.getByRole('textbox', { name: 'Add to Warmup' }).press('Enter');
    await added;
    await page.reload();
    await expectMoves([...finalOrder, 'Pigeon']);
  });

  test('cardio: type and typed minutes save on Enter', async ({ page }) => {
    await openRoutine(page, LEGS, 'Legs');
    const cardio = await addBlock(page, 'Cardio');
    await cardio.getByRole('textbox', { name: 'Cardio type' }).fill('Bike');
    await cardio.getByRole('spinbutton').fill('15');
    const saved = waitForApi(page, BLOCK);
    await cardio.getByRole('spinbutton').press('Enter');
    await saved;
    await page.reload();
    await expect(cardio.getByRole('textbox', { name: 'Cardio type' })).toHaveValue('Bike');
    await expect(cardio.getByRole('spinbutton')).toHaveValue('15');
  });

  test('delete a block, then Undo: it comes back in its place with its exercises', async ({ page, db }) => {
    await openRoutine(page, LEGS, 'Legs');
    await addBlock(page, 'Cardio');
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

  test('drag a block by its heading: it moves as a whole, is announced and persists', async ({ page, isMobile }) => {
    if (!isMobile) await page.setViewportSize({ width: 1280, height: 1200 }); // clear of the edge, where auto-scroll moves the target
    await openRoutine(page, LEGS, 'Legs');
    await addBlock(page, 'Mobility');
    await addBlock(page, 'Cardio');
    const block = page.getByRole('region', { name: /^(Lifts|Mobility|Cardio)/ });
    const heading = (name: string) => page.getByRole('heading', { level: 2, name: new RegExp(`^${name}`) });
    await expect(block).toHaveText([/^\s*1\s*Lifts/, /^\s*2\s*Mobility/, /^\s*3\s*Cardio/]);

    const up = waitForApi(page, 'PUT /workout/plans/:id/blocks/reorder');
    await dragReorder(page, heading('Cardio'), heading('Lifts'), isMobile, { foldsOnPickup: true });
    await up;
    await expect(block).toHaveText([/^\s*1\s*Cardio/, /^\s*2\s*Lifts/, /^\s*3\s*Mobility/]);
    await expect(page.getByText('Cardio moved to number 1')).toBeAttached();
    await expect(page.getByText('Back Squat')).toBeVisible(); // the next drag measures the opened blocks

    const down = waitForApi(page, 'PUT /workout/plans/:id/blocks/reorder');
    await dragReorder(page, heading('Lifts'), heading('Mobility'), isMobile, { foldsOnPickup: true });
    await down;
    const order = [/^\s*1\s*Cardio/, /^\s*2\s*Mobility/, /^\s*3\s*Lifts/];
    await expect(block).toHaveText(order);
    await page.reload();
    await expect(block).toHaveText(order);
    await expectLifts(page, ['Back Squat', 'Romanian Deadlift', 'Leg Press', 'Leg Curl']);
  });

  test('holding a block folds every block and keeps its heading under the pointer; Escape puts it back', async ({ page, isMobile }) => {
    test.skip(isMobile, 'mouse and Escape');
    await openRoutine(page, LEGS, 'Legs');
    await addBlock(page, 'Cardio');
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

  test('drag an exercise inside a block: only the exercise moves, even past the next block', async ({ page, isMobile }) => {
    await openRoutine(page, LEGS, 'Legs');
    await addBlock(page, 'Mobility');
    const blockReorders: string[] = [];
    page.on('request', (r) => {
      if (r.url().endsWith('/blocks/reorder')) blockReorders.push(r.url());
    });
    const row = lifts(page).getByRole('listitem').filter({ hasText: 'Back Squat' });
    const reordered = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    await dragReorder(page, row, lifts(page).getByRole('listitem').filter({ hasText: 'Leg Press' }), isMobile);
    await reordered;
    await expectLifts(page, ['Romanian Deadlift', 'Leg Press', 'Back Squat', 'Leg Curl']);

    const again = waitForApi(page, 'PUT /workout/plans/:id/blocks/:blockId/exercises/reorder');
    const first = lifts(page).getByRole('listitem').filter({ hasText: 'Romanian Deadlift' });
    await dragReorder(page, first, page.getByRole('heading', { level: 2, name: /^Mobility/ }), isMobile);
    await again;
    await expectLifts(page, ['Leg Press', 'Back Squat', 'Leg Curl', 'Romanian Deadlift']);
    await expect(page.getByRole('region', { name: /^(Lifts|Mobility)/ })).toHaveText([/^\s*1\s*Lifts/, /^\s*2\s*Mobility/]);
    expect(blockReorders).toEqual([]);
  });
});
