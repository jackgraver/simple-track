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

  test('an every-3rd-session exercise is in session 1, off for 2 and 3, and back for 4', async ({ page, api }) => {
    await page.goto(`/gym/plans/${PPL}/days/${LEGS_PLAN}`);
    await page.getByRole('button', { name: /Leg Curl/, expanded: false }).click();
    const saved = waitForApi(page, 'PATCH /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
    await page.getByRole('group', { name: 'How often Leg Curl comes up' }).getByText('Every 3rd session').click();
    await saved;
    await expect(page.getByLabel('Next time')).toHaveValue('0');
    await expect(page.getByLabel('Next time').locator('option:checked')).toHaveText('Next session');
    await expect(page.getByRole('listitem').filter({ hasText: 'Leg Curl' })).toContainText('Every 3rd session · next session');

    const notDue = page.getByText(/^Not this session:/);
    const sessions: [string, number, string | null][] = [
      ['2026-01-01', 14, null],
      ['2026-01-08', 7, 'Not this session: Leg Curl (in 2 sessions)'],
      [TODAY, 0, 'Not this session: Leg Curl (next session)'],
      ['2026-01-22', -7, null],
    ];
    for (const [date, offset, line] of sessions) {
      await page.goto(offset === 0 ? '/gym/logging' : `/gym/logging?offset=${offset}`);
      await expect(page.getByRole('heading', { level: 1, name: 'Legs' })).toBeVisible();
      if (line) {
        await expect(notDue).toHaveText(line);
        await expect(page.getByText('3 exercises', { exact: true })).toBeVisible();
      } else {
        await expect(page.getByText('4 exercises', { exact: true })).toBeVisible();
        await expect(notDue).toHaveCount(0);
      }
      const lifts = (await api.logBlocks(date)).find((b) => b.type === 'lifts');
      await api.setLogBlockDone(lifts!.id);
    }
  });

  test('a first-session-of-the-month exercise is in the month\'s first session only', async ({ page, api }) => {
    await page.goto(`/gym/plans/${PPL}/days/${LEGS_PLAN}`);
    await page.getByRole('button', { name: /Leg Press/, expanded: false }).click();
    const saved = waitForApi(page, 'PATCH /workout/plans/:id/blocks/:blockId/exercises/:exerciseId');
    await page.getByRole('group', { name: 'How often Leg Press comes up' }).getByText('First session of the month').click();
    await saved;
    await expect(page.getByLabel('Next time')).toHaveCount(0);
    await expect(page.getByRole('listitem').filter({ hasText: 'Leg Press' })).toContainText('First session of the month · this month');

    const notDue = page.getByText(/^Not this session:/);
    const sessions: [string, number, string | null][] = [
      ['2026-01-01', 14, null],
      ['2026-01-08', 7, 'Not this session: Leg Press (next month)'],
      ['2026-02-05', -21, null],
    ];
    for (const [date, offset, line] of sessions) {
      await page.goto(`/gym/logging?offset=${offset}`);
      await expect(page.getByRole('heading', { level: 1, name: 'Legs' })).toBeVisible();
      if (line) {
        await expect(notDue).toHaveText(line);
        await expect(page.getByText('3 exercises', { exact: true })).toBeVisible();
      } else {
        await expect(page.getByText('4 exercises', { exact: true })).toBeVisible();
        await expect(notDue).toHaveCount(0);
      }
      const lifts = (await api.logBlocks(date)).find((b) => b.type === 'lifts');
      await api.setLogBlockDone(lifts!.id);
    }
  });
});
