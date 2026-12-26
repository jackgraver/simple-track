import { expect, test, waitForApi } from '../../fixtures';
import {
  LAST_WEEK,
  LEGS,
  SETS,
  TODAY,
  expectReps,
  logButton,
  openExercise,
  repsSlider,
  saveButton,
  scrollSettled,
  setReps,
  setRow,
  setsList,
  tapSlider,
  wheelRuler,
} from './logger';

// Seed: "Legs" is today's plan (the epoch is a Thursday), Back Squat is exercise 9. Weight starts
// at 0 and the reps slider is the only way to set reps (helpers in ./logger).
const SQUAT = LEGS.squat.id;
const open = (page: import('@playwright/test').Page) => openExercise(page, LEGS.squat);

test.describe('gym logging', { tag: ['@gym'] }, () => {
  test('log a set: it shows at once and survives a reload', async ({ page, db }) => {
    await open(page);
    await setReps(page, 8);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 8');
    await saved;
    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 8');
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets WHERE reps = 8`);
    expect(rows[0].n).toBe(1);
  });

  test('ruler: tapping a tick beside the centre line sets reps, and Log saves it', async ({ page }) => {
    await open(page);
    await setReps(page, 5);
    await tapSlider(repsSlider(page), 3);
    await expectReps(page, 8);
    await scrollSettled(page);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 8');
  });

  test('ruler: a tap beside the big number leaves reps alone', async ({ page }) => {
    await open(page);
    await setReps(page, 5);
    await tapSlider(repsSlider(page), -3, 'top');
    await tapSlider(repsSlider(page), 3, 'top');
    await scrollSettled(page);
    await expectReps(page, 5);
  });

  test('ruler: scrolling it commits the tick it snaps to, and Log saves it', async ({ page }) => {
    await open(page);
    await setReps(page, 5);
    await wheelRuler(repsSlider(page), 4);
    await scrollSettled(page);
    await expectReps(page, 9);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 9');
  });

  test('ruler: the pill for an off-screen marker jumps to it', async ({ page }) => {
    await open(page);
    await setReps(page, 40); // the seeded squat's rollover is 12, far off to the left
    const pill = repsSlider(page).getByText('‹ Rollover 12');
    const box = await pill.boundingBox();
    if (!box) throw new Error('marker pill not visible');
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await expectReps(page, 12);
    await scrollSettled(page);
    await expect(pill).toBeHidden();
  });

  test('edit: changing a saved set persists', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: TODAY });
    await open(page);
    await expect(setRow(page, 1)).toContainText('100 × 8');
    await setRow(page, 1).click();
    await expect(saveButton(page, 1)).toBeVisible(); // edit state settled
    await expectReps(page, 8);
    await setReps(page, 9);
    const saved = waitForApi(page, 'PATCH /workout/sets/:id');
    await saveButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 9');
    await saved;
    await page.reload();
    await expect(setRow(page, 1)).toContainText('100 × 9');
  });

  test('delete: asks first; only the deleted set is gone after a reload', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: SQUAT, reps: 9, weight: 100, date: TODAY });
    await open(page);
    await expect(setRow(page, 2)).toContainText('× 9');
    const confirm = page.getByRole('dialog', { name: 'Confirm Delete Set 1' });
    // Cancel keeps the set.
    await page.getByRole('button', { name: 'Delete set 1' }).click();
    await confirm.getByRole('button', { name: 'Cancel' }).click();
    await expect(confirm).toBeHidden();
    await expect(setRow(page, 1)).toContainText('× 8');

    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete set 1' }).click();
    await confirm.getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 9');
    await expect(setRow(page, 2)).toHaveCount(0);
  });

  test('history: last session\'s sets show next to today\'s', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 9, weight: 100, date: TODAY });
    await open(page);
    await expect(setRow(page, 1)).toContainText('100 × 9');
    await expect(setsList(page)).toContainText('Last 100 × 8');
  });

  // Starting reps (initialReps): set 1 = last session's first set at the start weight; set N = set N-1.
  test('reps: set 1 starts on last session\'s first set at the start weight, not its best', async ({ page, api, db }) => {
    await db.query(`UPDATE exercises SET rep_rollover = 15 WHERE id = $1`, [SQUAT]);
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 10, weight: 100, date: LAST_WEEK });
    await open(page);
    await expect(logButton(page, 1)).toBeVisible();
    await expectReps(page, 8);
  });

  test('reps: the draft follows the set before it, through edits and deletes', async ({ page, api }) => {
    // Last session had 4 sets, so set 3 is planned (reps 5: below every value used below).
    for (let i = 0; i < 4; i++) await api.logSet({ exerciseId: SQUAT, reps: 5, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 10, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: TODAY });
    await open(page);
    await expect(logButton(page, 3)).toBeVisible();
    await expectReps(page, 8); // set 2's reps, not set 1's
    await setReps(page, 5); // changed by hand: editing set 2 still wins

    const edit = async (n: number, reps: number) => {
      await setRow(page, n).click();
      await expect(saveButton(page, n)).toBeVisible();
      await setReps(page, reps);
      const saved = waitForApi(page, 'PATCH /workout/sets/:id');
      await saveButton(page, n).click();
      await saved;
      await expect(logButton(page, 3)).toBeVisible();
    };
    await edit(2, 9);
    await expectReps(page, 9);
    await setReps(page, 4); // changed by hand again: editing an earlier set keeps it
    await edit(1, 12); // not the set before the draft
    await expectReps(page, 4);

    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete set 2' }).click();
    await page.getByRole('dialog', { name: 'Confirm Delete Set 2' }).getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    await expect(logButton(page, 2)).toBeVisible();
    await expectReps(page, 12); // falls back to set 1
  });

  test('draft: weight and reps changed by hand survive a cancelled edit and a reload, and are what gets logged', async ({ page, api, db }) => {
    for (let i = 0; i < 4; i++) await api.logSet({ exerciseId: SQUAT, reps: 5, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 10, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: TODAY });
    await open(page);
    const weight = (lbs: number) => page.getByRole('button', { name: `Weight ${lbs} pounds. Change weight and setup` });
    await weight(100).click();
    const sheet = page.getByRole('dialog', { name: 'Weight & setup · Back Squat' });
    await sheet.getByRole('button', { name: 'Add a 5 lb plate each side' }).click();
    await sheet.getByRole('button', { name: 'Done' }).click();
    await expect(weight(110)).toBeVisible();
    await setReps(page, 4);

    await setRow(page, 1).click();
    await expect(saveButton(page, 1)).toBeVisible();
    await expect(weight(100)).toBeVisible();
    await expectReps(page, 10);
    await setReps(page, 15); // never saved
    await setRow(page, 1).click(); // tapping the set again cancels
    await expect(logButton(page, 3)).toBeVisible();
    await expect(weight(110)).toBeVisible();
    await expectReps(page, 4);

    await page.reload();
    await expect(logButton(page, 3)).toBeVisible();
    await expect(weight(110)).toBeVisible();
    await expectReps(page, 4);
    const saved = waitForApi(page, SETS);
    await logButton(page, 3).click();
    await saved;
    const { rows } = await db.query(`SELECT weight::float8 AS weight, reps::int AS reps FROM logged_sets ORDER BY id OFFSET 4`);
    expect(rows).toEqual([{ weight: 100, reps: 10 }, { weight: 100, reps: 8 }, { weight: 110, reps: 4 }]);
  });

  test('reopening a collapsed block starts the exercise picker over', async ({ page, hasTouch }) => {
    await page.goto('/gym/logging');
    const block = page.getByRole('region', { name: 'Lifts', exact: true });
    const toggle = block.locator('button[aria-expanded]').first();
    const box = block.getByRole('combobox', { name: 'Add an exercise…' });
    await box.fill('dumbell');
    await expect(page.getByRole('option', { name: 'Dumbbell Curl' })).toBeVisible();
    await expect(page.getByRole('option', { name: 'Face Pull' })).toHaveCount(0);
    // Collapse with the results still open: a tap unmounts the picker before it can clear its own text.
    await (hasTouch ? toggle.tap() : toggle.click());
    await expect(box).toHaveCount(0);
    await toggle.click();
    await box.click();
    await expect(box).toHaveValue('');
    await expect(page.getByRole('option', { name: 'Face Pull' })).toBeVisible();
  });

  test('mobile: on a short phone the Log button is pinned inside the viewport', async ({ page, isMobile }) => {
    test.skip(!isMobile, 'sticky bar is a phone layout');
    await page.setViewportSize({ width: 390, height: 480 });
    await open(page);
    const log = logButton(page, 1);
    await expect(log).toBeInViewport({ ratio: 1 });
  });

  test('header: history shows last session set by set, Back returns to the workout', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 6, weight: 105, date: LAST_WEEK });
    await open(page);
    await page.getByRole('button', { name: 'Exercise history' }).click();
    const lastTime = page.getByRole('dialog').getByRole('region', { name: 'Last time' });
    await expect(lastTime.getByRole('listitem')).toHaveText(['Set 1100 × 8', 'Set 2105 × 6']);
    await page.getByRole('dialog').getByRole('button', { name: 'Show progression' }).click();
    await expect(page.getByRole('dialog').getByRole('group', { name: 'Range' })).toBeVisible();
    await page.keyboard.press('Escape');
    await page.getByRole('button', { name: 'Back', exact: true }).click();
    await expect(page).toHaveURL(/\/gym\/logging(\?|$)/);
  });

  test('dropped response: the retry does not duplicate the set', async ({ page, e2e, db }) => {
    await open(page);
    await setReps(page, 8);
    const gate = await e2e.hold(SETS, { phase: 'after' });
    await logButton(page, 1).click();
    await gate.arrived(); // committed; the response is held
    const saved = waitForApi(page, SETS);
    await gate.drop();
    await page.clock.fastForward(5_000);
    await saved;
    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 8');
    await expect(setRow(page, 2)).toHaveCount(0);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
    expect(rows[0].n).toBe(1);
  });
});
