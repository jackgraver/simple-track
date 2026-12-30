import type { Page } from '@playwright/test';
import { expect, test, waitForApi, waitForApiCount } from '../../fixtures';
import { ADD, addMeals, createSavedMeals, dayCard, expectEmpty, OFFSET, plannedChip, rail, railMeal } from './plan-helpers';

// /diet/edit-planned ("Plan meals", simple-track-146): a Week view of day columns and a Day view, with
// a meal rail (desktop) or an add sheet (mobile). Epoch is Thu 2026-01-15, so the default week is
// Sun 11 .. Sat 17. Day edits are optimistic, so each write awaits its response before a reload.

const REMOVE = 'DELETE /diet/meals/planned';
const REORDER = 'POST /diet/meals/planned/reorder';
const COPY_PAIRS = 'POST /diet/meals/planned/copy';
const UNDO = 'POST /diet/meals/planned/copy/undo';

const PLAN = '/diet/edit-planned';
const FRI = 'Fri 16';
const SAT = 'Sat 17';

async function openPlan(page: Page, query = '') {
  await page.goto(PLAN + query);
  await expect(page.getByRole('heading', { level: 3 }).first()).toBeVisible();
}

const dayView = (page: Page, long: string) => page.getByRole('region', { name: long });
/** The meal names from a column's list items: each item's first line that isn't a number. */
const names = (list: string[]) => list.map((t) => t.split('\n').map((l) => l.trim()).find((l) => l && !/^\d+$/.test(l)) ?? '');

test.describe('diet plan: Week view', { tag: ['@diet'] }, () => {
  test('add meals to a day: persists and shows on /diet for that day', async ({ page, api, isMobile }) => {
    await createSavedMeals(api);
    await openPlan(page);
    await expectEmpty(page, FRI);

    await addMeals(page, isMobile, FRI, ['Oats bowl']);
    await expect(plannedChip(page, FRI, 'Oats bowl')).toBeVisible();
    await page.reload();
    await expect(plannedChip(page, FRI, 'Oats bowl')).toBeVisible();
    await expect(dayCard(page, FRI).getByText('150 / 2,500 kcal')).toBeVisible();
    await expectEmpty(page, SAT);

    await page.goto('/diet?offset=-1');
    await expect(page.getByRole('button', { name: 'Oats bowl eaten', pressed: false })).toBeVisible();
  });

  test('pick several meals, then + on several days adds them in pick order', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    await createSavedMeals(api);
    await openPlan(page);

    await railMeal(page, 'Banana').click();
    await railMeal(page, 'Oats bowl').click({ modifiers: ['ControlOrMeta'] });
    await expect(rail(page).getByLabel('Picked 1')).toBeVisible();
    await expect(rail(page).getByText('2 picked')).toBeVisible();
    for (const day of ['Wed 14', FRI]) {
      const saved = waitForApiCount(page, ADD, 2);
      await dayCard(page, day).getByRole('button', { name: `Add 2 meals to ${day}` }).click();
      await saved;
    }
    // Esc drops the picks: the buttons are plain Add again.
    await page.keyboard.press('Escape');
    await expect(dayCard(page, FRI).getByRole('button', { name: `Add meals to ${FRI}` })).toBeVisible();

    await page.reload();
    expect(await api.plannedMeals(OFFSET.wed)).toEqual(['Banana', 'Oats bowl']);
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Banana', 'Oats bowl']);
    expect(await api.plannedMeals(OFFSET.thu)).toEqual([]);
  });

  test('drag a meal to reorder the day: order persists', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'week columns sit side by side only at lg; touch drags need a long press');
    const { oats, banana, chicken } = await createSavedMeals(api);
    for (const id of [oats, banana, chicken]) await api.addPlannedFromSaved(id, OFFSET.fri);
    await openPlan(page);
    const order = async () => names(await dayCard(page, FRI).getByRole('listitem').allInnerTexts());
    await expect(plannedChip(page, FRI, 'Chicken and rice')).toBeVisible();

    const from = (await plannedChip(page, FRI, 'Chicken and rice').boundingBox())!;
    const to = (await plannedChip(page, FRI, 'Oats bowl').boundingBox())!;
    const saved = waitForApi(page, REORDER);
    await page.mouse.move(from.x + 10, from.y + from.height / 2);
    await page.mouse.down();
    await page.mouse.move(from.x + 10, from.y + from.height / 2 - 10, { steps: 5 });
    await page.mouse.move(to.x + 10, to.y + 2, { steps: 15 });
    await page.mouse.up();
    await saved;
    await expect.poll(order).toEqual(['Chicken and rice', 'Oats bowl', 'Banana']);
    await page.reload();
    await expect.poll(order).toEqual(['Chicken and rice', 'Oats bowl', 'Banana']);
  });

  test('move earlier / later and remove from the peek, or with Delete: order persists', async ({ page, api }) => {
    const { oats, banana, chicken } = await createSavedMeals(api);
    for (const id of [oats, banana, chicken]) await api.addPlannedFromSaved(id, OFFSET.fri);
    await openPlan(page);
    const order = async () => names(await dayCard(page, FRI).getByRole('listitem').allInnerTexts());
    await expect(plannedChip(page, FRI, 'Chicken and rice')).toBeVisible();
    expect(await order()).toEqual(['Oats bowl', 'Banana', 'Chicken and rice']);

    await plannedChip(page, FRI, 'Banana').click();
    let saved = waitForApi(page, REORDER);
    await page.getByRole('dialog').getByRole('button', { name: 'Earlier', exact: true }).click();
    await saved;
    await expect.poll(order).toEqual(['Banana', 'Oats bowl', 'Chicken and rice']);

    await plannedChip(page, FRI, 'Chicken and rice').click();
    await expect(page.getByRole('dialog').getByText(/Chicken Breast/)).toBeVisible();
    await expect(page.getByRole('dialog').getByRole('button', { name: 'Later', exact: true })).toBeDisabled();
    await page.keyboard.press('Escape');
    await plannedChip(page, FRI, 'Oats bowl').click();
    saved = waitForApi(page, REORDER);
    await page.getByRole('dialog').getByRole('button', { name: 'Later', exact: true }).click();
    await saved;
    await expect.poll(order).toEqual(['Banana', 'Chicken and rice', 'Oats bowl']);

    let removed = waitForApi(page, REMOVE);
    await plannedChip(page, FRI, 'Chicken and rice').click();
    await page.getByRole('dialog').getByRole('button', { name: 'Remove', exact: true }).click();
    await expect(plannedChip(page, FRI, 'Chicken and rice')).toHaveCount(0);
    await removed;

    // Delete on a focused meal removes it too.
    removed = waitForApi(page, REMOVE);
    await plannedChip(page, FRI, 'Banana').focus();
    await page.keyboard.press('Delete');
    await expect(plannedChip(page, FRI, 'Banana')).toHaveCount(0);
    await removed;
    await page.reload();
    await expect(plannedChip(page, FRI, 'Oats bowl')).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl']);
  });

  test('"Same as Fri" on an empty day after a planned one copies it; Undo takes it back', async ({ page, api }) => {
    const { oats, chicken } = await createSavedMeals(api);
    for (const id of [oats, chicken]) await api.addPlannedFromSaved(id, OFFSET.fri);
    await openPlan(page);
    await expect(plannedChip(page, FRI, 'Chicken and rice')).toBeVisible();
    // Thu's neighbour is empty and Fri is planned: neither offers it.
    await expect(dayCard(page, 'Thu 15').getByRole('button', { name: /^Same as/ })).toHaveCount(0);
    await expect(dayCard(page, FRI).getByRole('button', { name: /^Same as/ })).toHaveCount(0);

    // The copy shows before the server answers.
    let release!: () => void;
    const held = new Promise<void>((r) => (release = r));
    await page.route('**/api/diet/meals/planned/copy', async (route) => {
      await held;
      await route.continue();
    });
    const copied = waitForApi(page, COPY_PAIRS);
    await dayCard(page, SAT).getByRole('button', { name: 'Same as Fri' }).click();
    await expect(plannedChip(page, SAT, 'Chicken and rice')).toBeVisible();
    release();
    await copied;
    await expect(page.getByText('Copied Fri 16 to Sat 17', { exact: true })).toBeVisible();
    await expect(plannedChip(page, SAT, 'Chicken and rice')).toBeVisible();
    expect(await api.plannedMeals(OFFSET.sat)).toEqual(['Oats bowl', 'Chicken and rice']);

    const undone = waitForApi(page, 'POST /diet/meals/planned/copy/undo');
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    await expectEmpty(page, SAT);
    expect(await api.plannedMeals(OFFSET.sat)).toEqual([]);
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl', 'Chicken and rice']);
  });

  test('week paging: Previous / Next week, Today, empty days have no meals', async ({ page, api }) => {
    const { banana } = await createSavedMeals(api);
    await api.addPlannedFromSaved(banana, OFFSET.fri);
    await openPlan(page);
    await expect(page.getByRole('button', { name: 'Today' })).toHaveCount(0);
    await expect(dayCard(page, 'Thu 15').getByText('Today')).toBeVisible();
    for (const d of ['Sun 11', 'Mon 12', 'Tue 13', 'Wed 14']) await expectEmpty(page, d);
    await expectEmpty(page, 'Thu 15');

    await page.getByRole('button', { name: 'Previous week' }).click();
    await expect(page).toHaveURL(/offset=7/);
    await expect(page.getByRole('list', { name: 'Week of Jan 4 – 10' })).toBeVisible();
    await page.reload();
    await expect(page.getByRole('list', { name: 'Week of Jan 4 – 10' })).toBeVisible();

    await page.getByRole('button', { name: 'Today' }).click();
    await expect(page.getByRole('list', { name: 'Week of Jan 11 – 17' })).toBeVisible();
    await expect(plannedChip(page, FRI, 'Banana')).toBeVisible();

    await page.getByRole('button', { name: 'Next week' }).click();
    await expect(page.getByRole('list', { name: 'Week of Jan 18 – 24' })).toBeVisible();
  });

  test('a past day can still be planned (no read-only guard)', async ({ page, api, isMobile }) => {
    await createSavedMeals(api);
    await openPlan(page);
    await addMeals(page, isMobile, 'Tue 13', ['Banana']);
    await page.reload();
    await expect(plannedChip(page, 'Tue 13', 'Banana')).toBeVisible();
    expect(await api.plannedMeals(OFFSET.tue)).toEqual(['Banana']);
  });
});

test.describe('diet plan: Day view', { tag: ['@diet'] }, () => {
  test('open a day, add from the rail, reorder and remove; the open day leads back to the week', async ({ page, api, isMobile }) => {
    const { oats, banana } = await createSavedMeals(api);
    for (const id of [oats, banana]) await api.addPlannedFromSaved(id, OFFSET.fri);
    await openPlan(page);

    await dayCard(page, FRI).getByRole('button', { name: `Open ${FRI}` }).click();
    await expect(page).toHaveURL(/view=day/);
    await expect(page).toHaveURL(/offset=-1/);
    const day = dayView(page, 'Friday, Jan 16');
    await expect(day.getByRole('heading', { name: 'Friday, Jan 16' })).toBeVisible();
    await expect(day.getByText(/^255 \/ 2,?500$/)).toBeVisible();

    const added = waitForApi(page, ADD);
    if (isMobile) {
      await page.getByRole('button', { name: 'Add meals' }).click();
      const sheet = page.getByRole('dialog', { name: `Add to ${FRI}` });
      await railMeal(sheet, 'Chicken and rice').click();
      await added;
      await sheet.getByRole('button', { name: 'Done' }).click();
    } else {
      await railMeal(page, 'Chicken and rice').click();
      await added;
    }
    await expect(day.getByText(/^715 \/ 2,?500$/)).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl', 'Banana', 'Chicken and rice']);

    // Open a row: Move up is the keyboard path to reorder; Remove is in the same panel.
    await day.getByRole('button', { name: /Chicken and rice/ }).first().click();
    const reordered = waitForApi(page, REORDER);
    await day.getByRole('button', { name: 'Move Chicken and rice up' }).click();
    await reordered;
    await expect.poll(() => api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl', 'Chicken and rice', 'Banana']);

    await day.getByRole('button', { name: /^\d?\s*Oats bowl/ }).first().click();
    const removed = waitForApi(page, REMOVE);
    await day.getByRole('button', { name: 'Remove' }).click();
    await removed;
    await expect(day.getByText(/^565 \/ 2,?500$/)).toBeVisible();

    // Undo puts it back first, where it was, not at the end.
    const restored = waitForApi(page, UNDO);
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(day.getByText(/^715 \/ 2,?500$/)).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl', 'Chicken and rice', 'Banana']);

    // The day strip: another day switches, the open day goes back to the week.
    await page.getByRole('button', { name: `Open ${SAT}` }).click();
    await expect(dayView(page, 'Saturday, Jan 17')).toBeVisible();
    await expect(page.getByText('Nothing planned for Sat')).toBeVisible();
    await page.getByRole('button', { name: `${SAT}, open. Back to the week` }).click();
    await expect(page).not.toHaveURL(/view=day/);
    await expect(page.getByRole('list', { name: 'Week of Jan 11 – 17' })).toBeVisible();
    await expect(plannedChip(page, FRI, 'Banana')).toBeVisible();
  });

  test('clear day, then Undo: the same planned meals come back', async ({ page, api, db }) => {
    const { oats, banana } = await createSavedMeals(api);
    for (const id of [oats, banana]) await api.addPlannedFromSaved(id, OFFSET.fri);
    await api.addPlannedFromSaved(banana, OFFSET.sat);
    const planned = async () =>
      (await db.query(`SELECT id, meal_id, saved_meal_id, display_order FROM planned_meals WHERE deleted_at IS NULL ORDER BY id`)).rows;
    const before = await planned();
    await openPlan(page, '?offset=-1&view=day');
    const day = dayView(page, 'Friday, Jan 16');
    await expect(day.getByText(/^255 \/ 2,?500$/)).toBeVisible();

    const removed = waitForApiCount(page, REMOVE, 2);
    await page.getByRole('button', { name: 'Clear day' }).click();
    await removed;
    await expect(page.getByText('Nothing planned for Fri')).toBeVisible();
    await expect.poll(() => api.plannedMeals(OFFSET.fri)).toEqual([]);
    expect(await api.plannedMeals(OFFSET.sat)).toEqual(['Banana']);

    const restored = waitForApi(page, UNDO);
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(day.getByText(/^255 \/ 2,?500$/)).toBeVisible();
    expect(await planned()).toEqual(before);

    await page.reload();
    await expect(day.getByText(/^255 \/ 2,?500$/)).toBeVisible();
  });

  test('Copy day: shift-click picks a range; planned days keep their meals; Undo', async ({ page, api }) => {
    const { oats, banana } = await createSavedMeals(api);
    for (const id of [oats, banana]) await api.addPlannedFromSaved(id, OFFSET.thu);
    await api.addPlannedFromSaved(banana, OFFSET.sat);
    await openPlan(page, '?offset=0&view=day');

    await page.getByRole('button', { name: 'Copy day' }).click();
    const dialog = page.getByRole('dialog', { name: 'Copy Thu 15' });
    await expect(dialog).toContainText('2 meals · 255 kcal');
    await dialog.getByRole('button', { name: /^Fri, Jan 16/ }).click();
    await dialog.getByRole('button', { name: /^Mon, Jan 19/ }).click({ modifiers: ['Shift'] });
    await expect(dialog.getByRole('status')).toHaveText('Fills 3 days, Jan 16 – Jan 19 · keeps 1 already planned');
    const copied = waitForApi(page, COPY_PAIRS);
    await dialog.getByRole('button', { name: 'Copy to 3 days' }).click();
    await copied;
    await expect(page.getByText('Copied to 3 days', { exact: true })).toBeVisible();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Oats bowl', 'Banana']);
    expect(await api.plannedMeals(-4)).toEqual(['Oats bowl', 'Banana']);
    expect(await api.plannedMeals(OFFSET.sat)).toEqual(['Banana']);

    const undone = waitForApi(page, 'POST /diet/meals/planned/copy/undo');
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    expect(await api.plannedMeals(OFFSET.fri)).toEqual([]);
  });
});

test.describe('diet plan: meal rail', { tag: ['@diet'] }, () => {
  test('Most planned puts the most used first; search filters; Fits says what is left', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    const { chicken, banana } = await createSavedMeals(api);
    for (const off of [OFFSET.mon, OFFSET.tue, OFFSET.wed]) await api.addPlannedFromSaved(chicken, off);
    await api.addPlannedFromSaved(banana, OFFSET.mon);
    await openPlan(page);

    const rows = () => rail(page).getByRole('listitem').allInnerTexts();
    await expect.poll(async () => (await rows()).map((t) => t.split('\n')[0])).toEqual(['Chicken and rice', 'Banana', 'Oats bowl']);
    await expect(railMeal(page, 'Chicken and rice')).toContainText('×3');

    await rail(page).getByRole('searchbox', { name: 'Search meals' }).fill('ban');
    await expect.poll(async () => (await rows()).map((t) => t.split('\n')[0])).toEqual(['Banana']);
    await rail(page).getByRole('searchbox', { name: 'Search meals' }).fill('');

    await openPlan(page, '?offset=-1&view=day');
    await rail(page).getByText('Fits', { exact: true }).click();
    await expect(rail(page).getByText('2,500 kcal left on Fri 16')).toBeVisible();
  });

  test('peek shows what is in a meal in a popover', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    await createSavedMeals(api);
    await openPlan(page);
    await rail(page).getByRole('button', { name: "Show what's in Chicken and rice" }).click();
    const peek = page.getByRole('dialog');
    await expect(peek.getByText(/Chicken Breast/)).toBeVisible();
    await expect(peek.getByRole('link', { name: 'Edit meal' })).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(peek).toHaveCount(0);
  });

  test('Frequent lists the often-planned meals first, then Others by name', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    const { chicken } = await createSavedMeals(api);
    for (const off of [OFFSET.mon, OFFSET.tue]) await api.addPlannedFromSaved(chicken, off);
    await openPlan(page);
    await expect(rail(page).getByRole('heading', { name: 'Others' })).toBeVisible();
    const lists = rail(page).getByRole('list');
    await expect(lists.first().getByRole('listitem')).toHaveCount(1);
    await expect(lists.first()).toContainText('Chicken and rice');
    await expect.poll(async () => (await lists.nth(1).getByRole('listitem').allInnerTexts()).map((t) => t.split('\n')[0])).toEqual([
      'Banana',
      'Oats bowl',
    ]);
  });

  test('the peek moves between meals without closing', async ({ page, api, isMobile }) => {
    test.skip(isMobile, 'the rail is desktop only (lg breakpoint)');
    await createSavedMeals(api);
    await openPlan(page);
    await rail(page).getByRole('button', { name: "Show what's in Chicken and rice" }).click();
    await expect(page.getByRole('dialog', { name: 'Chicken and rice' })).toBeVisible();
    await rail(page).getByRole('button', { name: "Show what's in Banana" }).click();
    await expect(page.getByRole('dialog', { name: 'Banana' })).toBeVisible();
    await expect(page.getByRole('dialog')).toHaveCount(1);
    await rail(page).getByRole('button', { name: "Show what's in Banana" }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);
  });

  test('no saved meals: an empty state that offers to create one', async ({ page, isMobile }) => {
    await openPlan(page);
    const scope = isMobile ? page.getByRole('dialog', { name: `Add to ${FRI}` }) : page;
    if (isMobile) await dayCard(page, FRI).getByRole('button', { name: `Add meals to ${FRI}` }).click();
    await expect(rail(scope).getByText('No meals yet')).toBeVisible();
    await rail(scope).getByRole('button', { name: 'Create meal' }).first().click();
    await expect(page.getByRole('dialog', { name: 'Create meal' })).toBeVisible();
  });

  test('Create meal from a day: search foods, set amounts, save and add it to the day', async ({ page, api, isMobile }) => {
    await openPlan(page, '?offset=-1&view=day');
    if (isMobile) {
      await page.getByRole('button', { name: 'Add meals' }).click();
      await rail(page.getByRole('dialog', { name: `Add to ${FRI}` })).getByRole('button', { name: 'Create meal' }).first().click();
    } else {
      await rail(page).getByRole('button', { name: 'Create meal' }).first().click();
    }
    const dialog = page.getByRole('dialog', { name: 'Create meal' });
    await dialog.getByRole('button', { name: 'Save and add to Fri 16' }).click();
    await expect(dialog.getByText('Give it a name')).toBeVisible();

    await dialog.getByLabel('Name').fill('Egg toast');
    await dialog.getByRole('combobox', { name: 'Search' }).fill('Egg');
    await dialog.getByRole('button', { name: /^Egg\b/ }).first().click();
    const amount = dialog.getByRole('spinbutton', { name: 'Egg servings' });
    await amount.fill('3');
    await amount.blur();
    await expect(dialog.getByRole('region', { name: 'In this meal' })).toContainText('216 kcal');

    const saved = waitForApi(page, 'POST /diet/meals/saved-meal/new');
    const added = waitForApi(page, ADD);
    await dialog.getByRole('button', { name: 'Save and add to Fri 16' }).click();
    await saved;
    await added;
    await expect(dialog).toBeHidden();
    expect(await api.plannedMeals(OFFSET.fri)).toEqual(['Egg toast']);
    const meals = (await api.savedMeals()).saved_meals;
    expect(meals.find((m) => m.name === 'Egg toast')?.items.map((i) => i.amount)).toEqual([3]);
  });
});

test.describe('diet plan: copy weeks forward', { tag: ['@diet'] }, () => {
  const COPY_WEEKS = 'POST /diet/meals/planned/copy';
  // This week is Sun 11 .. Sat 17; the next two are Jan 18-24 (offsets -3..-9) and Jan 25-31 (-10..-16).
  const NEXT = { thu: -7, fri: -8 };
  const AFTER = { thu: -14, fri: -15 };

  async function openCopy(page: Page) {
    await openPlan(page);
    await page.getByRole('button', { name: 'Copy weeks', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Copy weeks forward' });
    await dialog.getByRole('button', { name: 'Clear' }).click();
    return dialog;
  }

  test('keep: fills empty days two weeks ahead, keeps a planned one; Undo takes it back', async ({ page, api }) => {
    const { oats, banana, chicken } = await createSavedMeals(api);
    await api.addPlannedFromSaved(oats, OFFSET.thu);
    await api.addPlannedFromSaved(banana, OFFSET.thu);
    await api.addPlannedFromSaved(chicken, OFFSET.fri);
    await api.addPlannedFromSaved(banana, NEXT.fri); // already planned: kept

    const dialog = await openCopy(page);
    await dialog.getByRole('button', { name: 'Week of Jan 18' }).click();
    await dialog.getByRole('button', { name: 'Week of Jan 25' }).click();
    await expect(dialog.getByRole('status')).toHaveText('Fills 3 days, Jan 22 – Jan 30 · keeps 1 already planned');
    const copied = waitForApi(page, COPY_WEEKS);
    await dialog.getByRole('button', { name: 'Copy to 3 days' }).click();
    await copied;
    await expect(dialog).toBeHidden();
    await expect(page.getByText('Copied to 3 days', { exact: true })).toBeVisible();

    expect(await api.plannedMeals(NEXT.thu)).toEqual(['Oats bowl', 'Banana']);
    expect(await api.plannedMeals(NEXT.fri)).toEqual(['Banana']);
    expect(await api.plannedMeals(AFTER.thu)).toEqual(['Oats bowl', 'Banana']);
    expect(await api.plannedMeals(AFTER.fri)).toEqual(['Chicken and rice']);
    expect(await api.plannedMeals(-4)).toEqual([]); // next Sun: this Sun had nothing

    const undone = waitForApi(page, UNDO);
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    expect(await api.plannedMeals(NEXT.thu)).toEqual([]);
    expect(await api.plannedMeals(AFTER.fri)).toEqual([]);
    expect(await api.plannedMeals(NEXT.fri)).toEqual(['Banana']);
    expect(await api.plannedMeals(OFFSET.thu)).toEqual(['Oats bowl', 'Banana']); // the source is untouched
  });

  test('replace: two picked Fridays, the planned one is replaced, and Undo restores it', async ({ page, api }) => {
    const { oats, banana, chicken } = await createSavedMeals(api);
    await api.addPlannedFromSaved(oats, OFFSET.thu);
    await api.addPlannedFromSaved(chicken, OFFSET.fri);
    await api.addPlannedFromSaved(banana, NEXT.fri);

    const dialog = await openCopy(page);
    await dialog.getByText('Replace them', { exact: true }).click();
    await dialog.getByRole('button', { name: /^Fri, Jan 23/ }).click();
    await dialog.getByRole('button', { name: /^Fri, Jan 30/ }).click();
    await expect(dialog.getByRole('status')).toHaveText('Changes 2 days, Jan 23 – Jan 30 · replaces 1');
    const copied = waitForApi(page, COPY_WEEKS);
    await dialog.getByRole('button', { name: 'Copy to 2 days' }).click();
    await copied;
    expect(await api.plannedMeals(NEXT.fri)).toEqual(['Chicken and rice']);
    expect(await api.plannedMeals(AFTER.fri)).toEqual(['Chicken and rice']);
    expect(await api.plannedMeals(NEXT.thu)).toEqual([]);

    const undone = waitForApi(page, UNDO);
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    expect(await api.plannedMeals(NEXT.fri)).toEqual(['Banana']);
    expect(await api.plannedMeals(AFTER.fri)).toEqual([]);
  });
});
