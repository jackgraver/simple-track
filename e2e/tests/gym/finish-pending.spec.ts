import type { Page } from '@playwright/test';
import type { Client } from 'pg';
import { expect, test, waitForApi } from '../../fixtures';
import { LAST_WEEK, LEGS, SETS, logButton, openExercise, setRow } from './logger';

// Finish on the per-exercise logger while the last set is still saving (simple-track-99): it waits
// for the save (up to 3s) instead of opening "Sets not saved yet", and the dialog it does open
// (slow save, offline) follows the save live and finishes by itself.

const finishButton = (page: Page) => page.getByRole('button', { name: `Finish ${LEGS.squat.name}` });
const savingButton = (page: Page) => page.getByRole('button', { name: 'Saving…' });
const unsavedDialog = (page: Page) => page.getByRole('dialog', { name: 'Sets not saved yet' });
const squatRow = (page: Page) => page.getByRole('main').getByRole('button', { name: new RegExp(`^${LEGS.squat.name}\\b`) });

async function expectBackOnSessionList(page: Page) {
  await expect(page).toHaveURL(/\/gym\/logging(\?.*)?$/);
  await expect(squatRow(page)).toHaveAccessibleName(/, done\s*100 lb × 8$/);
}

async function expectPersisted(page: Page, db: Client) {
  await page.evaluate(() => sessionStorage.clear());
  await page.reload();
  await expect(squatRow(page)).toHaveAccessibleName(/, done\s*100 lb × 8$/);
  const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
  expect(rows[0].n).toBe(2); // last week's set + exactly one for today
}

test.describe('gym finish with a set still saving', { tag: ['@gym'] }, () => {
  test.beforeEach(async ({ page, api }) => {
    // One set last week: today's plan is one set at 100 x 8, so logging it makes Finish the next step.
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: LAST_WEEK });
    await openExercise(page, LEGS.squat);
  });

  test('slow save: Finish shows "Saving…", waits without a dialog and lands on the session list', async ({ page, e2e, db }) => {
    const gate = await e2e.hold(SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 8');
    await gate.arrived();

    await finishButton(page).click();
    await expect(savingButton(page)).toHaveAttribute('aria-busy', 'true');
    await expect(unsavedDialog(page)).toHaveCount(0);

    const saved = waitForApi(page, SETS);
    await gate.release();
    await saved;
    await expectBackOnSessionList(page);
    await expect(unsavedDialog(page)).toHaveCount(0);
    await expectPersisted(page, db);
  });

  test('save slower than the wait: the dialog says "still saving" and finishes by itself once saved', async ({ page, e2e, db }) => {
    const gate = await e2e.hold(SETS);
    await logButton(page, 1).click();
    await gate.arrived();

    await finishButton(page).click();
    await expect(savingButton(page)).toBeVisible();
    await page.clock.runFor(3_000);
    const dialog = unsavedDialog(page);
    await expect(dialog).toContainText('1 set still saving. Finishes once saved.');
    await expect(dialog.getByRole('button', { name: /^Retry/ })).toHaveCount(0);

    const saved = waitForApi(page, SETS);
    await gate.release();
    await saved;
    await expect(dialog).toHaveCount(0);
    await expectBackOnSessionList(page);
    await expectPersisted(page, db);
  });

  test('offline: Finish opens "waiting for connection" at once and finishes by itself when back online', async ({ page, context, db }) => {
    await context.setOffline(true);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 8');

    await finishButton(page).click();
    const dialog = unsavedDialog(page);
    await expect(dialog).toContainText("1 set waiting for connection. Finishes once you're back online.");
    await expect(page).toHaveURL(/\/gym\/logging\/9/);

    const saved = waitForApi(page, SETS);
    await context.setOffline(false);
    await saved;
    await expect(dialog).toHaveCount(0);
    await expectBackOnSessionList(page);
    await expectPersisted(page, db);
  });
});
