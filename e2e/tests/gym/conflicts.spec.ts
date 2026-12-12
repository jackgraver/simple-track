import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LEGS, SETS, TODAY, logButton, openExercise, saveButton, setReps, setRow } from './logger';

// The other device is the `api` fixture writing mid-test. A write "queued on a killed phone" is a
// request that never answers, then a reload: the outbox replays it on the next start.

const GONE = 'That set was deleted elsewhere, so the edit wasn’t saved';
const SET_URL = '**/api/workout/sets*';
const SET_ID_URL = '**/api/workout/sets/*';

async function neverAnswer(page: Page, url: string, method: string) {
  await page.route(url, (route) => (route.request().method() === method ? undefined : route.fallback()));
}

function waitForStatus(page: Page, method: string, status: number) {
  return page.waitForResponse((r) => r.request().method() === method && r.url().includes('/api/workout/sets/') && r.status() === status);
}

async function liveSets(db: { query(sql: string): Promise<{ rows: { reps: number }[] }> }) {
  return (await db.query(`SELECT reps::int AS reps FROM logged_sets WHERE deleted_at IS NULL ORDER BY id`)).rows.map((r) => r.reps);
}

function outboxSize(page: Page) {
  return page.evaluate(
    () =>
      new Promise<number>((resolve, reject) => {
        const open = indexedDB.open('st-outbox');
        open.onerror = () => reject(open.error);
        open.onsuccess = () => {
          const count = open.result.transaction('entries').objectStore('entries').count();
          count.onsuccess = () => resolve(count.result);
          count.onerror = () => reject(count.error);
        };
      }),
  );
}

async function editReps(page: Page, n: number, reps: number) {
  await setRow(page, n).click();
  await expect(saveButton(page, n)).toBeVisible();
  await setReps(page, reps);
  await saveButton(page, n).click();
}

test.describe('gym: another device and stale pages', { tag: ['@gym'] }, () => {
  test('a set logged on another device while the logger is open: both are kept, in order', async ({ page, api, db }) => {
    await openExercise(page, LEGS.squat);
    await expect(logButton(page, 1)).toBeVisible();
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 5, weight: 100, date: TODAY });

    await setReps(page, 8);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await saved;

    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 5');
    await expect(setRow(page, 2)).toContainText('× 8');
    expect(await liveSets(db)).toEqual([5, 8]);
  });

  test('offline log replayed after another device logged: added once, next to the other set', async ({ page, api, db }) => {
    await openExercise(page, LEGS.squat);
    await setReps(page, 8);
    await neverAnswer(page, SET_URL, 'POST');
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 8');
    await api.logSet({ exerciseId: LEGS.squat.id, reps: 5, weight: 100, date: TODAY });

    await expect.poll(() => outboxSize(page)).toBe(1);
    await page.unroute(SET_URL);
    const replayed = waitForApi(page, SETS);
    await page.reload();
    await replayed;
    await page.reload();
    await expect(setRow(page, 2)).toBeVisible();
    await expect(setRow(page, 3)).toHaveCount(0);
    expect(await liveSets(db)).toEqual([5, 8]);
  });

  test('offline delete replayed after another device edited the set: the delete wins', async ({ page, api, db }) => {
    const { set } = await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
    await openExercise(page, LEGS.squat);
    await expect(setRow(page, 1)).toContainText('× 8');
    await neverAnswer(page, SET_ID_URL, 'DELETE');
    await page.getByRole('button', { name: 'Delete set 1' }).click();
    await page.getByRole('dialog', { name: 'Confirm Delete Set 1' }).getByRole('button', { name: 'Delete', exact: true }).click();
    await expect(setRow(page, 1)).toHaveCount(0);
    await api.patch(`/workout/sets/${set.ID}`, { reps: 12 });

    await expect.poll(() => outboxSize(page)).toBe(1);
    await page.unroute(SET_ID_URL);
    const replayed = waitForApi(page, 'DELETE /workout/sets/:id');
    await page.reload();
    await replayed;
    await page.reload();
    await expect(logButton(page, 1)).toBeVisible();
    await expect(setRow(page, 1)).toHaveCount(0);
    expect(await liveSets(db)).toEqual([]);
  });

  test.describe('the server refuses (404)', () => {
    test.use({ allowedErrors: [/404/] });

    test('editing a set another device deleted: it leaves the list and the user is told', async ({ page, api, db }) => {
      const { set } = await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
      await openExercise(page, LEGS.squat);
      await expect(setRow(page, 1)).toContainText('× 8');
      await api.delete(`/workout/sets/${set.ID}`);

      const refused = waitForStatus(page, 'PATCH', 404);
      await editReps(page, 1, 10);
      await refused;
      await expect(page.getByText(GONE, { exact: true })).toBeVisible();
      await expect(setRow(page, 1)).toHaveCount(0);

      await page.reload();
      await expect(logButton(page, 1)).toBeVisible();
      await expect(setRow(page, 1)).toHaveCount(0);
      expect(await liveSets(db)).toEqual([]);
    });

    test('offline edit replayed after another device deleted the set: not resurrected, and not replayed forever', async ({ page, api, db }) => {
      const { set } = await api.logSet({ exerciseId: LEGS.squat.id, reps: 8, weight: 100, date: TODAY });
      await openExercise(page, LEGS.squat);
      await expect(setRow(page, 1)).toContainText('× 8');
      await neverAnswer(page, SET_ID_URL, 'PATCH');
      await editReps(page, 1, 10);
      await expect(setRow(page, 1)).toContainText('× 10');
      await api.delete(`/workout/sets/${set.ID}`);

      await expect.poll(() => outboxSize(page)).toBe(1);
      await page.unroute(SET_ID_URL);
      const refused = waitForStatus(page, 'PATCH', 404);
      await page.reload();
      await refused;
      await expect(setRow(page, 1)).toHaveCount(0);
      await expect(page.getByText(GONE, { exact: true })).toBeVisible();
      expect(await liveSets(db)).toEqual([]);

      // Left in the outbox, it would be sent again on every start.
      await expect.poll(() => outboxSize(page)).toBe(0);
    });
  });

  // The gym day rolls over at 4 a.m.: a session past midnight stays on its day.
  async function resumeAt(page: Page, e2e: { setClock(d: Date): Promise<void> }, at: Date) {
    await openExercise(page, LEGS.squat);
    await expect(logButton(page, 1)).toBeVisible();
    await e2e.setClock(at);
    await page.clock.setSystemTime(at);
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')));
  }

  test('the logger left open overnight moves to the new day the next morning', async ({ page, e2e }) => {
    await resumeAt(page, e2e, new Date('2026-01-16T07:00:00-05:00'));
    // Friday is a rest day, so the squat isn't on it: the logger hands over to the gym home.
    await expect(page).toHaveURL(/\/gym$/);
    await expect(page.getByRole('link', { name: /^Friday, January 16/ })).toHaveAttribute('aria-current', 'date');
  });

  test('a session that runs past midnight keeps logging to the day it started', async ({ page, e2e, db }) => {
    await resumeAt(page, e2e, new Date('2026-01-16T00:30:00-05:00'));
    await setReps(page, 8);
    const saved = waitForApi(page, SETS);
    await logButton(page, 1).click();
    await saved;
    const { rows } = await db.query(
      `SELECT to_char(d.date AT TIME ZONE 'America/Toronto', 'YYYY-MM-DD') AS day FROM logged_sets s
         JOIN logged_exercises e ON e.id = s.logged_exercise_id
         JOIN workout_logs d ON d.id = e.workout_log_id`,
    );
    expect(rows.map((r: { day: string }) => r.day)).toEqual([TODAY]);
  });
});
