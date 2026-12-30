import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';

// /gym/progression: the Graph view is a canvas, so the spec reads the List view (one group per day,
// newest first). What each range includes is in useProgressionCharts.test.ts.
const SQUAT = 9;

async function pickExercise(page: Page, name: string) {
  await page.getByRole('combobox', { name: 'Search exercises…' }).fill(name);
  await page.getByRole('option', { name }).click();
  await expect(page.getByText(name, { exact: true }).first()).toBeVisible();
}

const control = (page: Page, label: 'Range' | 'View') => page.getByRole('group', { name: label });
const dayGroups = (page: Page) => page.getByRole('main').getByText(/^[A-Z][a-z]{2} \d{1,2}, \d{4}/);
const sets = (page: Page) => page.getByRole('main').getByRole('listitem');

test.describe('gym progression', { tag: ['@gym'] }, () => {
  test('an exercise without sets says so; switching to one with sets shows them per day, by range', async ({ page, api }) => {
    await api.logSet({ exerciseId: SQUAT, reps: 8, weight: 100, date: '2026-01-08' });
    await api.logSet({ exerciseId: SQUAT, reps: 6, weight: 100, date: '2026-01-08' });
    await api.logSet({ exerciseId: SQUAT, reps: 5, weight: 105, date: '2026-01-13' });
    await api.logSet({ exerciseId: SQUAT, reps: 10, weight: 80, date: '2025-06-01' });
    await api.logSet({ exerciseId: SQUAT, reps: 0, weight: 100, date: '2026-01-14' }); // 0 reps: excluded

    await page.goto('/gym/progression');
    await pickExercise(page, 'Leg Curl');
    await expect(page.getByText('No data in the last month')).toBeVisible();
    await control(page, 'Range').getByRole('button', { name: 'All' }).click();
    await expect(page.getByText('No data yet')).toBeVisible();
    await control(page, 'Range').getByRole('button', { name: '1 mo' }).click();

    await pickExercise(page, 'Back Squat');
    await expect(page.getByText(/^No (chart )?data/)).toHaveCount(0);
    await control(page, 'View').getByRole('button', { name: 'List' }).click();
    await expect(dayGroups(page)).toHaveText(['Jan 13, 2026', 'Jan 8, 2026']);
    await expect(sets(page)).toHaveText(['- Set 1: 105x5', '- Set 1: 100x8', '- Set 2: 100x6']);
    await control(page, 'Range').getByRole('button', { name: 'All' }).click();
    await expect(dayGroups(page)).toHaveText(['Jan 13, 2026', 'Jan 8, 2026', 'Jun 1, 2025']);
  });
});
