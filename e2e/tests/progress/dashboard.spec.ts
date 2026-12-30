import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { arrangeProgram, BENCH, logSteps, logWeights } from './helpers';

// Fixed clock: Thursday 2026-01-15. Weeks start on Monday here, so the current week is Mon Jan 12 and
// the week before it (Jan 5-11) is closed.
const MONDAY = 1;
const LAST_WEEK = '2026-01-05';

async function arrangeHistory(api: Parameters<typeof arrangeProgram>[0]) {
  await arrangeProgram(api, { weekStartsOn: MONDAY, stepsTarget: 8000 });
  await logWeights(api, '2025-12-29', '2026-01-15', 180); // flat weigh-ins: the trend is exactly 180
  await logSteps(api, '2026-01-05', '2026-01-15', 8500);
  await api.logSet({ exerciseId: BENCH, reps: 3, weight: 205, date: '2026-01-06' }); // e1RM 225.5
  await api.logSet({ exerciseId: BENCH, reps: 3, weight: 205, date: '2026-01-13' });
}

const openHome = async (page: Page) => {
  await page.goto('/home');
  await expect(page.getByRole('heading', { name: /^Cut · week \d+$/ })).toBeVisible();
};

test.describe('progress: dashboard', { tag: ['@phone-only', '@progress'] }, () => {
  test('arranged weights, steps and bench sets show up as the trend and the goal lift line', { tag: ['@smoke'] }, async ({ page, api }) => {
    await arrangeHistory(api);
    await openHome(page);

    await expect(page.getByRole('heading', { name: 'Cut · week 5' })).toBeVisible();
    const weight = page.getByRole('region', { name: 'Body weight' });
    await expect(weight.getByText(/^180\s*lb$/)).toBeVisible();
    await expect(weight.getByText(/^\d+ this week$/)).toBeVisible();

    const lifts = page.getByRole('region', { name: 'Goal lifts' });
    await expect(lifts.getByText(/205×3/).locator('visible=true').first()).toBeVisible();
    await expect(lifts.getByRole('heading', { name: /^All goal lifts/ })).toBeVisible();
    // tapping a lift picks it out on the chart; tapping it again lets go
    const bench = lifts.getByRole('radio', { name: /Barbell Bench Press/ });
    await lifts.getByText('Barbell Bench Press', { exact: true }).click();
    await expect(bench).toBeChecked();
    await expect(lifts.getByRole('heading', { name: /^Barbell Bench Press/ })).toBeVisible();
    await expect(lifts.getByText('Goal 225×2 · e1RM 240')).toBeVisible();
    await lifts.getByText('Barbell Bench Press', { exact: true }).click();
    await expect(bench).not.toBeChecked();
    await page.mouse.move(0, 0); // a resting mouse still previews the row it is over
    await expect(lifts.getByRole('heading', { name: /^All goal lifts/ })).toBeVisible();
    await expect(lifts.getByText('Not trained this week', { exact: true })).toHaveCount(0);

    const week = page.getByRole('region', { name: 'This week' });
    await expect(week.getByText(/8,500 \/ 8,000 avg/)).toBeVisible();
  });

  test('from the gym to the current week, rate its diet, then open a closed week from the history', async ({ page, api }) => {
    await arrangeHistory(api);
    await page.goto('/gym');
    await page.getByRole('link', { name: /Progress\s*Goal lifts and weekly check-in/ }).click();
    await expect(page).toHaveURL(/\/home$/);
    const rating = page.getByRole('group', { name: 'How was the diet this week?' }).getByRole('radio', { name: '4' });
    await expect(rating).toBeEnabled(); // the forced check doesn't wait for it
    const saved = waitForApi(page, 'PUT /progress/week-notes/:start');
    await rating.check({ force: true });
    await saved;
    await page.reload();
    await expect(rating).toBeChecked();
    await expect(page.getByText('Jan 12 – Jan 18')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Next week' })).toBeDisabled();

    // The phase began Dec 15, so weeks are listed back to it, without the current one.
    await page.goto('/progress/history');
    const weeks = page.getByRole('region', { name: 'Weeks' });
    await expect(weeks.getByRole('link', { name: /Jan 5 – Jan 11/ })).toContainText('Cut · week 4');
    await expect(weeks.getByRole('link', { name: /Dec 29 – Jan 4/ })).toBeVisible();
    await expect(weeks.getByRole('link', { name: /Jan 12 – Jan 18/ })).toHaveCount(0);
    await weeks.getByRole('link', { name: /Jan 5 – Jan 11/ }).click();
    await expect(page).toHaveURL(new RegExp(`/home\\?week=${LAST_WEEK}$`));
    await expect(page.getByRole('heading', { name: 'Cut · week 4' })).toBeVisible();
    await expect(page.getByText('(week closed)')).toBeVisible();
    await expect(rating).toBeDisabled();

    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(page).toHaveURL(/\/home$/);
    await expect(rating).toBeChecked();
    await page.getByRole('button', { name: 'Previous week' }).click();
    await page.reload();
    await expect(page).toHaveURL(new RegExp(`/home\\?week=${LAST_WEEK}$`));
    await expect(page.getByText('Jan 5 – Jan 11')).toBeVisible();
  });
});
