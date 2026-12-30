import type { APIRequestContext, Page } from '@playwright/test';
import { expect, expectAnnounced, feedbackGone, test, waitForApi } from '../../fixtures';
import type { Api } from '../../fixtures/api';
import { arrangeProgram, logSteps, logWeights, openChangeLog } from './helpers';

// A week stays "closing" until the day after it is over (4 a.m. in the user's zone), and a
// closing week still offers quick actions. The fixed clock is Thursday 2026-01-15, so weeks that start
// on Thursday make Jan 8-14 the week that ended yesterday: closing, one step before it freezes.
const THURSDAY = 4;
const CLOSING_WEEK = '2026-01-08';
const STEPS_ACTION = 'Lower steps to 6,000';

async function arrangeClosingWeek(api: Api) {
  await arrangeProgram(api, { weekStartsOn: THURSDAY, stepsTarget: 10000 });
  await logWeights(api, '2026-01-01', '2026-01-15', 180);
  await logSteps(api, CLOSING_WEEK, '2026-01-14', 6000); // averages 6,000 against a 10,000 target
}

test.describe('progress: quick actions', { tag: ['@progress'] }, () => {
  test('a below-target steps signal on a closing week: confirm the action with a reason', { tag: ['@smoke'] }, async ({ page, api }) => {
    await arrangeClosingWeek(api);
    await page.goto(`/home?week=${CLOSING_WEEK}`);
    await expect(page.getByText('Closing tonight', { exact: true })).toBeVisible();

    const signals = page.getByRole('region', { name: 'Needs attention' });
    await expect(signals.getByRole('heading', { name: 'Steps are below target' })).toBeVisible();
    await signals.getByRole('button', { name: STEPS_ACTION }).click();

    const dialog = page.getByRole('dialog', { name: STEPS_ACTION });
    await expect(dialog).toContainText('Steps target 10,000 → 6,000 per day');
    await dialog.getByRole('textbox', { name: 'Reason' }).fill('knee is sore, walking less');
    const applied = waitForApi(page, 'POST /progress/actions');
    await dialog.getByRole('button', { name: STEPS_ACTION }).click();
    await applied;

    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expectAnnounced(page, /^Steps target 10,000 → 6,000/);
    await expect(signals.getByText('Done: Steps target 10,000 → 6,000/day')).toBeVisible();
    await expect(signals.getByRole('button', { name: STEPS_ACTION })).toHaveCount(0);

    const log = await openChangeLog(page);
    await expect(log.getByText(/^Steps target 10,000 → 6,000/)).toBeVisible();
    await expect(log.getByText('knee is sore, walking less', { exact: true })).toBeVisible();
    await expect(log.getByText('Action', { exact: true })).toBeVisible();

    const targets = (await api.get<{ targets: { steps_per_day: number; effective_from: string; reason: string }[] }>('/progress/habit-targets')).targets;
    expect(targets[0]).toMatchObject({ steps_per_day: 6000, effective_from: '2026-01-15', reason: 'knee is sore, walking less' });
  });

  test.use({ allowedErrors: [/status of 409/] }); // the 409 test below provokes one

  test('applying the same target twice is a 409 and the dialog shows why', async ({ page, api }) => {
    await arrangeClosingWeek(api);
    await page.goto(`/home?week=${CLOSING_WEEK}`);
    await page.getByRole('region', { name: 'Needs attention' }).getByRole('button', { name: STEPS_ACTION }).click();

    // Someone else applies the same target between the page loading and the confirm.
    await api.post('/progress/actions', { kind: 'steps_target', params: { steps_per_day: 6000 }, reason: 'first', week_start: CLOSING_WEEK });

    const dialog = page.getByRole('dialog', { name: STEPS_ACTION });
    const conflict = page.waitForResponse((r) => r.url().endsWith('/api/progress/actions') && r.status() === 409);
    await dialog.getByRole('button', { name: STEPS_ACTION }).click();
    await conflict;
    await expect(dialog.getByRole('alert')).toContainText('steps target is already 6,000');
    await expect(dialog).toBeVisible();
  });
});

test.describe('progress: calorie action with macro ranges', { tag: ['@progress'] }, () => {
  // The seeded plan is 2500 kcal, P180, C280, F70. A flat weight on a cut suggests cutting 150 kcal.
  const CUT = 'Cut 150 kcal';

  test.beforeEach(async ({ api }) => {
    await arrangeProgram(api, { weekStartsOn: THURSDAY });
    await logWeights(api, '2025-12-20', '2026-01-15', 180);
  });

  async function openCutDialog(page: Page) {
    await page.goto(`/home?week=${CLOSING_WEEK}`);
    await page.getByRole('region', { name: 'Needs attention' }).getByRole('button', { name: CUT }).click();
    return page.getByRole('dialog', { name: CUT });
  }

  test('ranges saved in setup decide the macros the dialog shows and the action applies', async ({ page, api }) => {
    await page.goto('/progress/setup');
    const ranges = page.getByRole('region', { name: 'Macro ranges' });
    const field = (name: string) => ranges.getByRole('spinbutton', { name });
    const save = ranges.getByRole('button', { name: 'Save ranges' });
    await field('Protein minimum').fill('160');
    await field('Fat minimum').fill('80');
    await field('Fat maximum').fill('65');
    await field('Fat maximum').blur();
    await expect(ranges.getByText("The minimum can't be above the maximum.")).toBeVisible();
    await expect(save).toBeDisabled();
    await field('Fat minimum').fill('50');
    await field('Fat minimum').blur();
    let saved = waitForApi(page, 'PUT /progress/macro-ranges');
    await save.click();
    await saved;
    await expect(save).toBeDisabled();

    await field('Protein minimum').fill('');
    await field('Protein minimum').blur();
    saved = waitForApi(page, 'PUT /progress/macro-ranges');
    await feedbackGone(page);
    await save.click();
    await saved;
    await page.reload();
    await expect(field('Protein minimum')).toHaveValue('');
    await expect(field('Fat minimum')).toHaveValue('50');
    await expect(field('Fat maximum')).toHaveValue('65');

    const dialog = await openCutDialog(page);
    for (const line of ['Calories 2,500 → 2,350 kcal', 'Protein stays at 180 g', 'Carbs 280 → 254 g', 'Fat 70 → 65 g']) {
      await expect(dialog.getByText(line, { exact: true })).toBeVisible();
    }
    const applied = waitForApi(page, 'POST /progress/actions');
    await dialog.getByRole('button', { name: CUT }).click();
    await applied;
    const plan = (await api.dietPlans()).find((p) => p.calories === 2350);
    expect(plan).toMatchObject({ protein: 180, carbs: 254, fat: 65 });
  });

  test.use({ allowedErrors: [/status of 409/] }); // the refused preview below provokes one

  test('a change that does not fit the ranges is refused before confirming', async ({ page, api }) => {
    await api.put('/progress/macro-ranges', { protein_min_g: 400 });
    const dialog = await openCutDialog(page);
    await expect(dialog.getByRole('alert')).toContainText("doesn't fit your protein and fat ranges");
    await expect(dialog.getByRole('button', { name: CUT })).toBeDisabled();
  });
});

test('the API refuses the same steps target twice with a 409', { tag: ['@progress'] }, async ({ api }) => {
  await arrangeClosingWeek(api);
  const body = { kind: 'steps_target', params: { steps_per_day: 6000 }, reason: 'x', week_start: CLOSING_WEEK };
  await api.post('/progress/actions', body);
  const r = await (api.request as APIRequestContext).post(`${api.baseUrl}/progress/actions`, { data: body });
  expect(r.status()).toBe(409);
});
