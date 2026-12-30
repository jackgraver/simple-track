import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LEGS_PLAN } from './logger';

// Seed: the epoch is Thu 2026-01-15; "Push Pull Legs" (program 1) has Push on Monday, Pull on
// Wednesday and Legs (Back Squat, Romanian Deadlift, Leg Press, Leg Curl in one lifts block) on Thursday.
const PPL = 1;
const TODAY = '2026-01-15';

const tile = (page: Page, weekday: string) =>
  page.getByRole('list', { name: 'Days this week' }).getByRole('link', { name: new RegExp(`^${weekday},`) });

test.describe('gym cadence', { tag: ['@gym'] }, () => {
  test('an every-2-days routine set in the editor lands on every other day of the week strip', async ({ page, api }) => {
    const planId = await api.createPlan(PPL, 'Conditioning');
    await api.addPlanBlock(planId, { type: 'cardio', cardio_type: 'Row', cardio_minutes: 20 });
    await page.goto(`/gym/plans/${PPL}/days/${planId}`);
    await expect(page.getByRole('heading', { level: 1, name: 'Conditioning' })).toBeVisible();

    const saved = waitForApi(page, 'PUT /workout/plans/:id/schedule');
    await page.getByRole('combobox', { name: 'Repeats' }).selectOption('Every few days');
    await saved;
    await expect(page.getByRole('textbox', { name: 'Starting on' })).toHaveValue(TODAY);
    await expect(page.getByRole('heading', { name: 'Days' })).toHaveCount(0);
    await expect(page.getByText('Next: today', { exact: true })).toBeVisible();

    await page.goto('/gym');
    await expect(tile(page, 'Tuesday')).toHaveAccessibleName(/^Tuesday, January 13, rest day$/);
    await expect(tile(page, 'Thursday')).toHaveAccessibleName(/^Thursday, January 15, Legs \+ Conditioning, planned$/);
    await expect(tile(page, 'Friday')).toHaveAccessibleName(/^Friday, January 16, rest day$/);
    await expect(tile(page, 'Saturday')).toHaveAccessibleName(/^Saturday, January 17, Conditioning/);
    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(tile(page, 'Monday')).toHaveAccessibleName(/^Monday, January 19, Push \+ Conditioning/);
    await expect(tile(page, 'Tuesday')).toHaveAccessibleName(/^Tuesday, January 20, rest day$/);
    await expect(tile(page, 'Wednesday')).toHaveAccessibleName(/^Wednesday, January 21, Pull \+ Conditioning/);

    await page.goto('/gym/plans');
    const everyFewDays = page.getByRole('region', { name: 'Every few days' });
    await expect(everyFewDays).toContainText('Conditioning');
    await expect(everyFewDays).toContainText('Every 2 days · next today');
  });

  // Which sessions and months count is tested in Go (frequency_pg_test.go).
  test('exercises set to every 3rd session and first of the month are left out of the next session', async ({ page, api }) => {
    await page.goto(`/gym/plans/${PPL}/days/${LEGS_PLAN}`);
    const setFrequency = async (exercise: string, choice: string, summary: string) => {
      await page.getByRole('button', { name: new RegExp(exercise), expanded: false }).click();
      const saved = waitForApi(page, 'PATCH /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
      await page.getByRole('group', { name: `How often ${exercise} comes up` }).getByText(choice).click();
      await saved;
      await expect(page.getByRole('listitem').filter({ hasText: exercise })).toContainText(summary);
    };
    await setFrequency('Leg Press', 'First session of the month', 'First session of the month · this month');
    await expect(page.getByLabel('Next time')).toHaveCount(0); // nothing to choose
    await setFrequency('Leg Curl', 'Every 3rd session', 'Every 3rd session · next session');
    await expect(page.getByLabel('Next time').locator('option:checked')).toHaveText('Next session');

    // Thursday Jan 1 is the first Legs session, and Jan 8 the second.
    const notDue = page.getByText(/^Not this session:/);
    await page.goto('/gym/logging?offset=14');
    await expect(page.getByText('4 exercises', { exact: true })).toBeVisible();
    await expect(notDue).toHaveCount(0);
    const lifts = (await api.logBlocks('2026-01-01')).find((b) => b.type === 'lifts');
    await api.setLogBlockDone(lifts!.id);
    await page.goto('/gym/logging?offset=7');
    await expect(page.getByText('2 exercises', { exact: true })).toBeVisible();
    await expect(notDue).toHaveText('Not this session: Leg Press (next month) · Leg Curl (in 2 sessions)');
  });
});
