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
