import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LAST_WEEK, LEGS, SETS, logButton, openExercise, setRow } from './logger';

// The go-up/stay toggle on the logger's setup card. When every set of last session hit the exercise's
// rep rollover, today's weight is last weight + 5 ("up", the default, button reads "Undo +5"); one tap
// keeps last weight ("stay", "Redo +5") until the first set is logged. Seed: last week 100 lb x 12, 12
// on Back Squat, rollover 12.

const SQUAT = LEGS.squat;
const weightToggle = (page: Page) => page.getByRole('button', { name: /^(Undo|Redo)\s*\+\s*5$/ });
const undo = (page: Page) => page.getByRole('button', { name: /^Undo\s*\+\s*5$/ });
const redo = (page: Page) => page.getByRole('button', { name: /^Redo\s*\+\s*5$/ });
const setupCard = (page: Page) => page.getByRole('button', { name: /Change weight and setup$/ });

test.describe('gym weight choice', { tag: ['@gym'] }, () => {
  test.beforeEach(async ({ api, db }) => {
    await db.query(`UPDATE exercises SET rep_rollover = 12 WHERE id = $1`, [SQUAT.id]);
    await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 100, date: LAST_WEEK });
  });

  test('earned increase: goes up by default, one tap stays, and it can flip back', async ({ page }) => {
    await openExercise(page, SQUAT);
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 105 pounds/);
    await expect(undo(page)).toBeVisible();

    await undo(page).click();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 100 pounds/);
    await expect(redo(page)).toBeVisible();

    await redo(page).click();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 105 pounds/);
    await expect(undo(page)).toBeVisible();
    await expect(page.getByRole('dialog')).toHaveCount(0); // the toggle is not the card's tap target
  });

  test('plates follow the choice, loaded heaviest first', async ({ page }) => {
    // 100 on a 45 lb bar is 27.5 a side (25 + 2.5); 105 is 30 a side (25 + 5).
    await openExercise(page, SQUAT);
    await expect(setupCard(page)).toContainText('25 + 5 a side');
    await undo(page).click();
    await expect(setupCard(page)).toContainText('25 + 2.5 a side');
    await redo(page).click();
    await expect(setupCard(page)).toContainText('25 + 5 a side');
  });

  test('the choice is logged with the set, and the toggle goes away after set 1', async ({ page, db }) => {
    await openExercise(page, SQUAT);
    await undo(page).click();
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 ×');
    await saved;
    await expect(weightToggle(page)).toHaveCount(0);
    const { rows } = await db.query(
      `SELECT s.weight FROM logged_sets s
         JOIN logged_exercises le ON le.id = s.logged_exercise_id
         JOIN workout_logs l ON l.id = le.workout_log_id
        WHERE le.exercise_id = $1 AND l.date = (SELECT max(date) FROM workout_logs)`,
      [SQUAT.id],
    );
    expect(rows.map((r) => Number(r.weight))).toEqual([100]);
  });

  test('leaving and coming back before set 1 keeps the choice', async ({ page }) => {
    await openExercise(page, SQUAT);
    await undo(page).click();
    await page.goto('/gym/logging');
    await openExercise(page, SQUAT);
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 100 pounds/);
    await expect(redo(page)).toBeVisible();
  });

  test('no earned increase: no toggle', async ({ page, db }) => {
    await db.query(`UPDATE exercises SET rep_rollover = 15 WHERE id = $1`, [SQUAT.id]);
    await openExercise(page, SQUAT);
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 100 pounds/);
    await expect(weightToggle(page)).toHaveCount(0);
  });
});

// A +10 step (the user's own setting) and last session on plates: going up reloads them heaviest
// first, and staying puts last session's plates back.
test.describe('gym weight choice: +10 on plates', { tag: ['@gym'] }, () => {
  const undo10 = (page: Page) => page.getByRole('button', { name: /^Undo\s*\+\s*10$/ });
  const redo10 = (page: Page) => page.getByRole('button', { name: /^Redo\s*\+\s*10$/ });

  test.beforeEach(async ({ api, db }) => {
    await db.query(`UPDATE exercises SET rep_rollover = 12 WHERE id = $1`, [SQUAT.id]);
    await api.saveExerciseSettings(SQUAT.id, { weight_step: 10 });
    // 45 + 10 + 10 a side on a 45 lb bar: 175.
    for (let i = 0; i < 2; i++) {
      await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 175, date: LAST_WEEK, platesPerSide: { 45: 1, 10: 2 } });
    }
  });

  test('going up shows 45 + 25, undo puts back 45 + 2×10, and the plates are logged', async ({ page, db }) => {
    await openExercise(page, SQUAT);
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 185 pounds/);
    await expect(setupCard(page)).toContainText('45 + 25 a side');

    await undo10(page).click();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 175 pounds/);
    await expect(setupCard(page)).toContainText('45 + 2×10 a side');

    await redo10(page).click();
    await expect(setupCard(page)).toHaveAccessibleName(/^Weight 185 pounds/);
    await expect(setupCard(page)).toContainText('45 + 25 a side');

    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await saved;
    const { rows } = await db.query(
      `SELECT s.weight::float AS weight, s.plate_setup FROM logged_sets s
         JOIN logged_exercises le ON le.id = s.logged_exercise_id
         JOIN workout_logs l ON l.id = le.workout_log_id
        WHERE le.exercise_id = $1 AND l.date = (SELECT max(date) FROM workout_logs)`,
      [SQUAT.id],
    );
    expect(rows).toEqual([{ weight: 185, plate_setup: { base: 45, mode: 'per_side', plates: { 45: 1, 25: 1 } } }]);
  });
});
