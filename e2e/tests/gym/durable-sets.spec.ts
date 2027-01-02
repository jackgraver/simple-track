import { expect, outboxCount, restartReachable, test, waitForApi } from '../../fixtures';
import { LEGS, SETS, logButton, openExercise, setRow } from './logger';

const SETS_URL = '**/api/workout/sets';

test.describe('gym durable sets', { tag: ['@gym'] }, () => {
  test('a set whose save never answered survives a reload and is saved exactly once', async ({ page, db }) => {
    await openExercise(page, LEGS.squat);
    // Never answers: the page is reloaded (a killed PWA) before the save can finish.
    await page.route(SETS_URL, (route) => (route.request().method() === 'POST' ? undefined : route.fallback()));
    await logButton(page, 1).click();
    await expect(setRow(page, 1)).toContainText('× 6');
    expect((await db.query(`SELECT count(*)::int AS n FROM logged_sets`)).rows[0].n).toBe(0);
    // The outbox write is queued asynchronously; a killed page only replays what it already stored.
    await expect.poll(() => outboxCount(page)).toBe(1);

    await restartReachable(page, SETS_URL, () => waitForApi(page, SETS));
    await expect(setRow(page, 1)).toContainText('× 6');
    await expect(setRow(page, 2)).toHaveCount(0);

    await page.reload();
    await expect(setRow(page, 1)).toContainText('× 6');
    await expect(setRow(page, 2)).toHaveCount(0);
    const { rows } = await db.query(`SELECT count(*)::int AS n FROM logged_sets WHERE deleted_at IS NULL`);
    expect(rows[0].n).toBe(1);
  });
});
