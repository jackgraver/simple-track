import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { LEGS_PLAN, TODAY, pickSliderValue } from './logger';

// The non-lift blocks of a session: cardio (/gym/logging/cardio/:block) and mobility checklists, ticked
// inline on the session page. The seed plans neither, so each test adds plan blocks to today's "Legs".

/** A block's title row: "<name>[ , done| , up next] <type> · <detail>". */
const blockRow = (page: Page, name: string) =>
  page.getByRole('region', { name, exact: true }).getByRole('button', { name: new RegExp(`^${name}\\b`) }).first();
/** The cardio row under an open cardio block's title. */
const cardioRow = (page: Page, name: string) => page.getByRole('region', { name, exact: true }).getByRole('button').nth(1);
const CARDIO = 'PUT /workout/logs/blocks/:id/cardio';
const MOBILITY = 'PUT /workout/logs/blocks/:id/mobility';

test.describe('gym cardio', { tag: ['@gym'] }, () => {
  test('planned cardio: logging minutes marks the block done, and it persists', async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'cardio', cardio_type: 'Bike', cardio_minutes: 20 });
    await page.goto('/gym/logging');
    await expect(blockRow(page, 'Bike')).toHaveAccessibleName(/^Bike\s*Cardio · 20 min planned$/);
    await expect(blockRow(page, 'Bike')).toHaveAttribute('aria-expanded', 'false');
    await blockRow(page, 'Bike').click();
    await expect(cardioRow(page, 'Bike')).toHaveAccessibleName(/^Bike\s*20 min planned$/);
    await cardioRow(page, 'Bike').click();

    await expect(page).toHaveURL(/\/gym\/logging\/cardio\/\d+$/);
    await expect(page.getByRole('heading', { name: 'Bike', level: 2 })).toBeVisible();
    await pickSliderValue(page, page.getByRole('main'), 30);
    await page.getByRole('textbox', { name: 'Notes' }).fill('Intervals');
    const saved = waitForApi(page, CARDIO);
    await page.getByRole('button', { name: 'Finish cardio' }).click();

    await expect(page).toHaveURL(/\/gym\/logging$/);
    await expect(blockRow(page, 'Bike')).toHaveAccessibleName(/^Bike , done\s*Cardio · 30 min$/);
    await saved;
    await page.reload();
    await expect(blockRow(page, 'Bike')).toHaveAccessibleName(/^Bike , done\s*Cardio · 30 min$/);

    await blockRow(page, 'Bike').click();
    await expect(cardioRow(page, 'Bike')).toHaveAccessibleName(/^Bike , done\s*30 min$/);
    await cardioRow(page, 'Bike').click();
    await expect(page.getByText('Logged', { exact: true })).toBeVisible();
    await expect(page.getByRole('textbox', { name: 'Notes' })).toHaveValue('Intervals');
  });

  test('a cardio URL for a block that is not a cardio block goes back to the gym', async ({ page, api }) => {
    const [lifts] = await api.logBlocks(TODAY);
    await page.goto(`/gym/logging/cardio/${lifts!.id}`);
    await expect(page).toHaveURL(/\/gym$/);
  });
});

test.describe('gym mobility', { tag: ['@gym'] }, () => {
  test('first block: ticked items stay ticked after a reload; Done moves on to the lifts', async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'mobility', label: 'Warmup', mobility_items: ['Leg swings', 'Hip circles'], position: 0 });
    await page.goto('/gym/logging');
    await expect(blockRow(page, 'Warmup')).toHaveAccessibleName(/^Warmup , up next\s*Mobility · 2 items$/);
    await expect(blockRow(page, 'Warmup')).toHaveAttribute('aria-expanded', 'true');

    const swings = page.getByRole('checkbox', { name: 'Leg swings' });
    const circles = page.getByRole('checkbox', { name: 'Hip circles' });
    let saved = waitForApi(page, MOBILITY);
    await swings.click();
    await expect(swings).toBeChecked();
    await expect(blockRow(page, 'Warmup')).toHaveAccessibleName(/1 of 2 done$/);
    await saved;

    await page.reload();
    await expect(swings).toBeChecked();
    await expect(circles).not.toBeChecked();

    saved = waitForApi(page, MOBILITY);
    await circles.click();
    await expect(circles).toBeChecked();
    await saved;
    const done = waitForApi(page, 'PATCH /workout/logs/blocks/:id');
    await page.getByRole('button', { name: 'Done with this block' }).click();
    await expect(blockRow(page, 'Warmup')).toHaveAccessibleName(/^Warmup , done\s*Mobility · 2 of 2 done$/);
    await expect(blockRow(page, 'Lifts')).toHaveAttribute('aria-expanded', 'true');
    await done;
    await page.reload();
    await expect(blockRow(page, 'Warmup')).toHaveAccessibleName(/^Warmup , done/);
    await expect(blockRow(page, 'Lifts')).toHaveAccessibleName(/^Lifts , up next/);
  });

  test('a later block: open it, tick and untick an item, both are saved', async ({ page, api }) => {
    await api.addPlanBlock(LEGS_PLAN, { type: 'mobility', label: 'Stretch', mobility_items: ['Pigeon stretch', 'Couch stretch'] });
    await page.goto('/gym/logging');
    await blockRow(page, 'Stretch').click();
    await expect(blockRow(page, 'Stretch')).toHaveAttribute('aria-expanded', 'true');

    const pigeon = page.getByRole('checkbox', { name: 'Pigeon stretch' });
    let saved = waitForApi(page, MOBILITY);
    await pigeon.click();
    await saved;
    await page.reload();
    await blockRow(page, 'Stretch').click();
    await expect(pigeon).toBeChecked();

    saved = waitForApi(page, MOBILITY);
    await pigeon.click();
    await expect(pigeon).not.toBeChecked();
    await saved;
    await page.reload();
    await blockRow(page, 'Stretch').click();
    await expect(pigeon).not.toBeChecked();
  });
});
