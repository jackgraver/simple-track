import { QUERY_ATTEMPTS, expect, failAllAttempts, test } from '../../fixtures';

// Cold-load failures on the tracking pages: the fault fails every automatic attempt, so the page's
// ErrorState shows; Retry then reaches the database again and succeeds. One test, one page after another.
const PAGES = [
  {
    url: '/gym/weight',
    fault: { table: 'body_weight_logs', op: 'query' },
    request: /\/api\/tracking\/weight$/,
    error: "Couldn't load your weight history",
    loaded: 'Previous',
    saves: true,
  },
  {
    url: '/gym/steps',
    fault: { table: 'step_logs', op: 'query' },
    request: /\/api\/tracking\/steps$/,
    error: "Couldn't load your step history",
    loaded: 'Previous',
    saves: true,
  },
  {
    url: '/gym/progression',
    fault: { table: 'logged_exercises', op: 'row' }, // a gorm Scan: the "row" callback
    request: /\/api\/workout\/exercises\/progression\/\d+$/,
    error: "Couldn't load progression",
    loaded: 'No data in the last month',
    saves: false,
  },
] as const;

test('gym tracking: weight, steps and progression recover from a failed load with Retry', { tag: ['@gym'] }, async ({ page, api, e2e }) => {
  await api.saveWeight('2026-01-10', 180);
  for (const p of PAGES) {
    await test.step(p.url, async () => {
      await e2e.fault({ ...p.fault, times: QUERY_ATTEMPTS });
      await failAllAttempts(page, p.request, () => page.goto(p.url));
      const alert = page.getByRole('alert').filter({ hasText: p.error });
      await expect(alert).toBeVisible();
      const save = page.getByRole('button', { name: 'Save', exact: true });
      // Without the logs, Save would overwrite the day without asking.
      if (p.saves) await expect(save).toBeDisabled();
      await alert.getByRole('button', { name: 'Retry' }).click();
      await expect(alert).toHaveCount(0);
      await expect(page.getByText(p.loaded, { exact: true })).toBeVisible();
      if (p.saves) await expect(save).toBeEnabled();
      await expect(page.getByText('No history through this day yet.')).toHaveCount(0); // weight: the Jan 10 log loaded
    });
  }
});
