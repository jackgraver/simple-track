import type { Page } from '@playwright/test';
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

// Seed: Back Squat has no history, so its logger opens on the empty bar (45 lb) at 6 reps. Which
// weight and reps a set starts on is covered by useExerciseLoggingSession.sets.test.ts and domain/*.test.ts.
const SQUAT = LEGS.squat.id;
const open = (page: Page) => openExercise(page, LEGS.squat);
const weightCard = (page: Page, lbs: number) =>
  page.getByRole('button', { name: `Weight ${lbs} pounds. Change weight and setup` });
const weightSheet = (page: Page) => page.getByRole('dialog', { name: 'Weight', exact: true });

/** A reload that starts from the server's state only: the logger keeps its draft in sessionStorage. */
async function freshReload(page: Page) {
  await page.evaluate(() => sessionStorage.clear());
  await page.reload();
}

test.describe('gym logging', { tag: ['@gym'] }, () => {
  test('log a set: a tap and a swipe on the ruler set the reps; the set shows at once and survives a reload', async ({ page, db }) => {
    await open(page);
    await expectReps(page, 6);
    await tapSlider(repsSlider(page), 3);
    await expectReps(page, 9);
    await scrollSettled(page);
    await wheelRuler(repsSlider(page), 4);
    await scrollSettled(page);
    await expectReps(page, 13);

    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('45 × 13');
    await saved;
    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('45 × 13');
    const { rows } = await db.query(`SELECT reps::int AS reps FROM logged_sets`);
    expect(rows).toEqual([{ reps: 13 }]);
  });

  test('draft: plates and reps picked before logging survive a reload, and are saved with the set', async ({ page, db }) => {
    await open(page);
    await weightCard(page, 45).click();
    const addPlate = weightSheet(page).getByRole('button', { name: 'Add a 45 lb plate each side' });
    await addPlate.click();
    await addPlate.click();
    await expect(weightSheet(page).getByText('225 lb', { exact: true })).toBeVisible();
    await weightSheet(page).getByRole('button', { name: 'Done' }).click();
    await expect(weightCard(page, 225)).toContainText('2×45 a side');
    await setReps(page, 4);

    await page.reload();
    await expect(weightCard(page, 225)).toContainText('2×45 a side');
    await expectReps(page, 4);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await saved;

    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('225 × 4');
    await expect(weightCard(page, 225)).toContainText('2×45 a side');
    const { rows } = await db.query(`SELECT weight::float AS weight, reps::int AS reps, weight_setup, plate_setup FROM logged_sets`);
    expect(rows).toEqual([
      { weight: 225, reps: 4, weight_setup: '2×45', plate_setup: { base: 45, mode: 'per_side', plates: { 45: 2 } } },
    ]);
  });

  test('Edit exercise from the weight sheet: settings, cues and the bar weight save, and the draft is kept', async ({ page }) => {
    await open(page);
    await weightCard(page, 45).click();
    await weightSheet(page).getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await weightSheet(page).getByRole('button', { name: 'Done' }).click();
    await setReps(page, 4);
    await weightCard(page, 135).click();
    await weightSheet(page).getByRole('button', { name: 'Edit exercise' }).click();

    const dialog = page.getByRole('dialog', { name: 'Edit Back Squat' });
    await dialog.getByRole('button', { name: 'Cable', exact: true }).click();
    await dialog.getByRole('textbox', { name: 'Attachment', exact: true }).fill('Rope');
    await dialog.getByLabel('Cable height', { exact: true }).fill('7');
    await dialog.getByLabel('Cues', { exact: true }).fill('Elbows tucked');
    await dialog.getByText('Name, weight type and sides').click();
    await dialog.getByLabel('Base weight (lb)', { exact: true }).fill('35');
    await expect(dialog.getByRole('button', { name: 'Save' })).toBeInViewport({ ratio: 1 });
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(dialog).toHaveCount(0);

    // The plates and reps stay; only the bar under them changed.
    const card = weightCard(page, 125);
    const expectSetup = async () => {
      await expect(card).toContainText('45 a side');
      await expect(card).toContainText('Rope');
      await expect(card).toContainText(/Cable height\s*7/);
      await expect(card).toContainText('Elbows tucked');
    };
    await expectSetup();
    await expectReps(page, 4);
    await page.reload();
    await expectSetup();

    // A weight changed in the sheet isn't lost by going on to Edit exercise.
    await card.click();
    await weightSheet(page).getByRole('button', { name: 'Add a 45 lb plate each side' }).click();
    await weightSheet(page).getByRole('button', { name: 'Edit exercise' }).click();
    await expect(dialog).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(weightCard(page, 215)).toContainText('2×45 a side');
  });

  test('edit and delete: a new weight and reps are saved; delete asks first and takes only that set', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: TODAY });
    await api.logSet({ exerciseId: SQUAT, reps: 9, weight: 100, date: TODAY });
    await open(page);
    await setRow(page, 2).click();
    await expect(saveButton(page, 2)).toBeVisible(); // edit state settled
    await expectReps(page, 9);
    await weightCard(page, 100).click();
    // Plate-loaded: no weight to type. 100 is 25 + 2.5 a side; a 5 each side makes 110.
    await expect(weightSheet(page).getByRole('spinbutton')).toHaveCount(0);
    await weightSheet(page).getByRole('button', { name: 'Add a 5 lb plate each side' }).click();
    await weightSheet(page).getByRole('button', { name: 'Done' }).click();
    await setReps(page, 7);
    const patched = waitForApi(page, 'PATCH /workout/sets/:id');
    await saveButton(page, 2).click();
    await expect(setRow(page, 2)).toContainText('110 × 7');
    await patched;

    const confirm = page.getByRole('dialog', { name: 'Confirm Delete Set 1' });
    await page.getByRole('button', { name: 'Delete set 1' }).click();
    await confirm.getByRole('button', { name: 'Cancel' }).click();
    await expect(confirm).toBeHidden();
    await expect(setRow(page, 1)).toContainText('100 × 8');
    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.getByRole('button', { name: 'Delete set 1' }).click();
    await confirm.getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;

    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('110 × 7');
    await expect(setRow(page, 2)).toHaveCount(0);
  });

  test('history: last session shows next to today\'s sets and in the history sheet', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 6, weight: 105, date: LAST_WEEK });
    await api.logSet({ exerciseId: SQUAT, reps: 9, weight: 100, date: TODAY });
    await open(page);
    await expect(setRow(page, 1)).toContainText('100 × 9');
    await expect(setsList(page)).toContainText('Last 100 × 8');

    await page.getByRole('button', { name: 'Exercise history' }).click();
    const sheet = page.getByRole('dialog');
    await expect(sheet.getByRole('region', { name: 'Last time' }).getByRole('listitem')).toHaveText(['Set 1100 × 8', 'Set 2105 × 6']);
    await sheet.getByRole('button', { name: 'Show progression' }).click();
    await expect(sheet.getByRole('group', { name: 'Range' })).toBeVisible();
    await page.keyboard.press('Escape');
    await page.getByRole('button', { name: 'Back', exact: true }).click();
    await expect(page).toHaveURL(/\/gym\/logging(\?|$)/);
  });

  // Real touch events: a tap on the header unmounts the picker before it can clear its own text.
  test('reopening a collapsed block starts the exercise picker over', async ({ page }) => {
    await page.goto('/gym/logging');
    const block = page.getByRole('region', { name: 'Lifts', exact: true });
    const toggle = block.locator('button[aria-expanded]').first();
    const box = block.getByRole('combobox', { name: 'Add an exercise…' });
    await box.fill('dumbell');
    await expect(page.getByRole('option', { name: 'Dumbbell Curl' })).toBeVisible();
    await expect(page.getByRole('option', { name: 'Face Pull' })).toHaveCount(0);
    await toggle.tap(); // with the results still open
    await expect(box).toHaveCount(0);
    await toggle.click();
    await box.click();
    await expect(box).toHaveValue('');
    await expect(page.getByRole('option', { name: 'Face Pull' })).toBeVisible();
  });

  test('after the first set the setup card folds to the weight, fits the screen, and opens again', async ({ page, api }) => {
    const machine_settings = ['Cable height', 'Attachment', 'Bench angle'].map((label) => ({ label, value: 'A long setting value' }));
    await api.put(`/workout/exercises/${SQUAT}/settings`, { machine_settings });
    await open(page);
    const settings = page.getByText('Cable height');
    await expect(settings).toBeVisible();
    await expect(page.getByRole('button', { name: 'Show setup' })).toHaveCount(0);
    await logButton(page, 1).click();

    await page.getByRole('button', { name: 'Show setup' }).click();
    await expect(settings).toBeInViewport({ ratio: 1 });
    await page.getByRole('button', { name: 'Hide setup' }).click();
    await expect(settings).not.toBeInViewport();
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow).toBeLessThanOrEqual(0);
    await expect(page.getByRole('dialog')).toHaveCount(0);
  });

  test('on a short phone the Log button is pinned inside the viewport', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 480 });
    await open(page);
    await expect(logButton(page, 1)).toBeInViewport({ ratio: 1 });
  });

  test('dropped response: the retry does not duplicate the set', async ({ page, e2e, db }) => {
    await open(page);
    const gate = await e2e.hold(SETS, { phase: 'after' });
    await logButton(page, 1).click();
    await gate.arrived(); // committed; the response is held
    const saved = waitForApi(page, SETS);
    await gate.drop();
    await page.clock.fastForward(5_000);
    await saved;
    await freshReload(page);
    await expect(setRow(page, 1)).toContainText('45 × 6');
    await expect(setRow(page, 2)).toHaveCount(0);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
    expect(rows[0].n).toBe(1);
  });
});
