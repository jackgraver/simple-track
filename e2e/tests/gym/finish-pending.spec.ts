import type { Page } from '@playwright/test';
import type { Client } from 'pg';
import { expect, test, waitForApi } from '../../fixtures';
import type { E2E } from '../../fixtures/e2e';
import { LAST_WEEK, LEGS, SETS, logButton, openExercise, setRow, setsList } from './logger';

const finishButton = (page: Page) => page.getByRole('button', { name: `Finish ${LEGS.squat.name}` });
const waitingButton = (page: Page, name: string) => page.getByRole('button', { name, exact: true });
const anyDialog = (page: Page) => page.getByRole('dialog');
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

  test('quick save: Finish shows "Saving…" briefly and lands on the session list with no dialog', async ({ page, e2e, db }) => {
    const gate = await e2e.hold(SETS);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 8');
    await expect(setsList(page).getByRole('listitem')).not.toHaveAttribute('aria-busy');
    await gate.arrived();

    await finishButton(page).click();
    await expect(waitingButton(page, 'Saving…')).toHaveAttribute('aria-busy', 'true');
    await expect(page.getByRole('button', { name: /^\+ Add set/ })).toHaveCount(0);
    await page.clock.runFor(1_000);
    await expect(anyDialog(page)).toHaveCount(0);

    const saved = waitForApi(page, SETS);
    await gate.release();
    await saved;
    await expectBackOnSessionList(page);
    await expect(anyDialog(page)).toHaveCount(0);
    await expectPersisted(page, db);
  });

  test('slow save: past 1.5s the unsaved drawer opens and finishes by itself once the set lands', async ({ page, e2e, db }) => {
    const gate = await e2e.hold(SETS);
    await logButton(page, 1).click();
    await gate.arrived();

    await finishButton(page).click();
    await expect(waitingButton(page, 'Saving…')).toBeVisible();
    await page.clock.runFor(1_600);
    const dialog = page.getByRole('dialog', { name: "1 set isn't saved" });
    await expect(dialog.getByRole('listitem')).toHaveAttribute('aria-busy', 'true');
    await expect(dialog.getByRole('button', { name: 'Saving…', exact: true })).toBeVisible();
    await expect(page).toHaveURL(/\/gym\/logging\/9/);

    const saved = waitForApi(page, SETS);
    await gate.release();
    await saved;
    await expect(dialog).toBeHidden();
    await expectBackOnSessionList(page);
    await expectPersisted(page, db);
  });

  test('offline: Finish opens the drawer at once and finishes by itself when back online', async ({ page, context, db }) => {
    await context.setOffline(true);
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('100 × 8');
    await expect(setsList(page)).not.toContainText('Waiting for connection');

    await finishButton(page).click();
    const dialog = page.getByRole('dialog', { name: "1 set isn't saved" });
    await expect(dialog.getByRole('listitem')).toContainText('Waiting for connection');
    await expect(dialog.getByRole('button', { name: 'Waiting for connection…', exact: true })).toBeVisible();
    await expect(page).toHaveURL(/\/gym\/logging\/9/);

    const saved = waitForApi(page, SETS);
    await context.setOffline(false);
    await saved;
    await expect(dialog).toBeHidden();
    await expectBackOnSessionList(page);
    await expectPersisted(page, db);
  });

  async function failDuringFinish(page: Page, e2e: E2E) {
    await e2e.fault({ table: 'logged_sets', op: 'create', times: 3 }); // the first try and both auto-retries
    const failedSet = () =>
      page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/api/workout/sets') && r.status() === 500);

    const first = failedSet();
    await logButton(page, 1).click();
    await first;

    for (let i = 0; i < 2; i++) {
      const retried = failedSet();
      await page.clock.runFor(5_000); // skip the retry backoff
      await retried;
    }
    await expect(setsList(page)).toContainText("Didn't save");
    await finishButton(page).click();

    const dialog = page.getByRole('dialog', { name: "1 set didn't save" });
    await expect(dialog.getByRole('listitem')).toHaveText(/^Set 1 · 100 × 8\s*Didn't save$/);
    await expect(page).toHaveURL(/\/gym\/logging\/9/);
    return dialog;
  }

  test('Discard unsaved deletes the failed set and stays when no set is left', async ({ page, e2e, db }) => {
    const dialog = await failDuringFinish(page, e2e);
    await expect(dialog.getByRole('button', { name: 'Retry set', exact: true })).toBeVisible();

    const deleted = waitForApi(page, 'DELETE /workout/sets/:id');
    await dialog.getByRole('button', { name: 'Discard unsaved', exact: true }).click();
    await deleted;
    await expect(dialog).toBeHidden();
    await expect(setsList(page)).toHaveCount(0);
    await expect(page).toHaveURL(/\/gym\/logging\/9/);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets`);
    expect(rows[0].n).toBe(1); // last week's set only
  });

  test('Retry keeps the dialog open while the set saves, then finishes', async ({ page, e2e, db }) => {
    const dialog = await failDuringFinish(page, e2e);
    const gate = await e2e.hold(SETS);

    await dialog.getByRole('button', { name: 'Retry set', exact: true }).click();
    await gate.arrived();
    await expect(dialog.getByRole('listitem')).toHaveAttribute('aria-busy', 'true');
    await expect(dialog.getByRole('listitem')).not.toContainText("Didn't save");
    await expect(dialog.getByRole('button', { name: 'Saving…', exact: true })).toHaveAttribute('aria-busy', 'true');

    const saved = waitForApi(page, SETS);
    await gate.release();
    await saved;
    await expect(dialog).toBeHidden();
    await expectBackOnSessionList(page);
    await expectPersisted(page, db);
  });
});
