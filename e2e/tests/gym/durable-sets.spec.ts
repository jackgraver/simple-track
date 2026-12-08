import { expect, test, waitForApi } from '../../fixtures';
import { LEGS, SETS, logButton, openExercise, setReps, setRow } from './logger';

const SETS_URL = '**/api/workout/sets';

test.describe('gym durable sets', { tag: ['@gym'] }, () => {
  test('a set whose save never answered survives a reload and is saved exactly once', async ({ page, db }) => {
    await openExercise(page, LEGS.squat);
    await setReps(page, 8);
    // Never answers: the page is reloaded (a killed PWA) before the save can finish.
    await page.route(SETS_URL, (route) => (route.request().method() === 'POST' ? undefined : route.fallback()));
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 8');
    expect((await db.query(`SELECT count(*)::int AS n FROM logged_sets`)).rows[0].n).toBe(0);

    await page.unroute(SETS_URL);
    const saved = waitForApi(page, SETS);
    await page.reload();
    await saved;
    await expect(setRow(page, 1)).toContainText('× 8');
    await expect(setRow(page, 2)).toHaveCount(0);

    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 8');
    await expect(setRow(page, 2)).toHaveCount(0);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets WHERE deleted_at IS NULL`);
    expect(rows[0].n).toBe(1);
  });
});
