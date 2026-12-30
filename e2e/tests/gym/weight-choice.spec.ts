import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LAST_WEEK, LEGS, SETS, TODAY, logButton, openExercise } from './logger';

// The go-up/stay toggle on the logger's setup card: every set of last session hit the rollover, so
// today opens one step up ("Undo +10"); one tap stays at last weight ("Redo +10") until set 1 is logged.
// When an increase is earned is covered by domain/weightProgression.test.ts.
const SQUAT = LEGS.squat;
const undo = (page: Page) => page.getByRole('button', { name: /^Undo\s*\+\s*10$/ });
const redo = (page: Page) => page.getByRole('button', { name: /^Redo\s*\+\s*10$/ });
const setupCard = (page: Page) => page.getByRole('button', { name: /Change weight and setup$/ });

async function expectSetup(page: Page, weight: number, plates: string) {
  await expect(setupCard(page)).toHaveAccessibleName(new RegExp(`^Weight ${weight} pounds`));
  await expect(setupCard(page)).toContainText(`${plates} a side`);
}

test('gym weight choice: goes up by the user\'s step, staying is kept on return, and the set logs the choice', { tag: ['@gym'] }, async ({
  page,
  api,
  db,
}) => {
  await db.query(`UPDATE exercises SET rep_rollover = 12 WHERE id = $1`, [SQUAT.id]);
  await api.saveExerciseSettings(SQUAT.id, { weight_step: 10 });
  // 45 + 10 + 10 a side on a 45 lb bar: 175.
  for (let i = 0; i < 2; i++) {
    await api.logSet({ exerciseId: SQUAT.id, reps: 12, weight: 175, date: LAST_WEEK, platesPerSide: { 45: 1, 10: 2 } });
  }
  await openExercise(page, SQUAT);
  await expectSetup(page, 185, '45 + 25');
  await undo(page).click();
  await expectSetup(page, 175, '45 + 2×10');
  await expect(page.getByRole('dialog')).toHaveCount(0); // the toggle is not the card's tap target

  await page.goto('/gym/logging');
  await openExercise(page, SQUAT);
  await expectSetup(page, 175, '45 + 2×10');
  await redo(page).click();
  await expectSetup(page, 185, '45 + 25');
  await undo(page).click();

  const saved = waitForApi(page, SETS);
  await logButton(page, 1).click();
  await saved;
  await expect(undo(page).or(redo(page))).toHaveCount(0);
  const { rows } = await db.query(
    `SELECT s.weight::float AS weight, s.plate_setup FROM logged_sets s
       JOIN logged_exercises le ON le.id = s.logged_exercise_id
       JOIN workout_logs l ON l.id = le.workout_log_id
      WHERE l.date = $1`,
    [TODAY],
  );
  expect(rows).toEqual([{ weight: 175, plate_setup: { base: 45, mode: 'per_side', plates: { 45: 1, 10: 2 } } }]);
});
