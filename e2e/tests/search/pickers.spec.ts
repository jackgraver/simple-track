import type { Locator, Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { FOODS, foodPicker, openLog, savedPicker } from '../diet/logmeal-helpers';

// Server-side picker search (simple-track-16): each picker sends what's typed to the server and shows
// its fuzzy matches; one typo per picker here. Matching and ranking are tested in Go
// (backend/internal/search/search_pg_test.go), recently logged exercises first in workout_pg_test.go.
// The pickers debounce and keep the previous results on screen while the next query loads, so a
// SearchList is read only once its list stops being aria-busy (the results are then for what's
// typed). Seed: Legs (plan 3, today's routine) has Back Squat, Romanian Deadlift, Leg Press, Leg
// Curl; the other seeded exercises include Dumbbell Curl and Face Pull.

/** The Legs routine's "Add to Lifts" dialog (AddExerciseDialog, a SearchList). */
async function openAddExercise(page: Page) {
  await page.goto('/gym/plans/1/days/3');
  await expect(page.getByRole('heading', { level: 1, name: 'Legs' })).toBeVisible();
  await page.getByRole('button', { name: 'Add exercise' }).click();
  return page.getByRole('dialog', { name: 'Add to Lifts' });
}

/** Type into a SearchList and wait until its rows are for that query. */
async function searchIn(scope: Locator, text: string) {
  await scope.getByLabel('Search', { exact: true }).fill(text);
  await expect(scope.getByRole('list')).toHaveAttribute('aria-busy', 'false');
}

/** A SearchList's rows (their buttons), in display order. */
const rows = (scope: Locator) => scope.getByRole('list').getByRole('listitem').getByRole('button');

test.describe('picker search', { tag: ['@search'] }, () => {
  test('add exercise: a typo finds the exercise, and picking it adds it', { tag: ['@smoke', '@gym'] }, async ({ page }) => {
    const dialog = await openAddExercise(page);
    await searchIn(dialog, 'dumbell curl');
    await expect(rows(dialog).first()).toHaveText('Dumbbell Curl');
    const added = waitForApi(page, 'POST /workout/plans/:id/blocks/:blockId/exercises');
    await rows(dialog).first().click();
    await added;
    await expect(dialog).toHaveCount(0);
    await page.reload();
    await expect(
      page.getByRole('region', { name: /^Lifts/ }).getByRole('listitem').filter({ hasNotText: 'Add exercise' }).last(),
    ).toContainText('Dumbbell Curl');
  });

  test('add exercise: exercises already in the routine show muted and cannot be picked', { tag: ['@gym'] }, async ({ page }) => {
    const dialog = await openAddExercise(page);
    await expect(dialog.getByRole('list')).toHaveAttribute('aria-busy', 'false');
    await expect(rows(dialog).filter({ hasText: 'Face Pull' })).toBeEnabled();
    await searchIn(dialog, 'back squat');
    const squat = rows(dialog).filter({ hasText: /^Back Squat/ });
    await expect(squat).toContainText('Already in list');
    await expect(squat).toBeDisabled();
  });

  test('workout logging: "Add an exercise…" matches a typo and mutes exercises in the workout', { tag: ['@gym'] }, async ({ page }) => {
    await page.goto('/gym/logging');
    const box = page.getByRole('combobox', { name: 'Add an exercise…' });
    await box.fill('dumbell');
    await expect(page.getByRole('option', { name: 'Dumbbell Curl' })).toBeVisible();
    // Back Squat is in today's workout (Legs): the picker shows it muted.
    const searched = page.waitForResponse((r) => r.url().includes('/api/workout/exercises/all') && r.url().includes('q=squat'));
    await box.fill('squat');
    await searched;
    await expect(page.getByRole('option', { name: /Back Squat/ })).toHaveAttribute('data-disabled');
    await expect(page.getByRole('option', { name: /Back Squat/ })).toContainText('Already in list');
  });

  test('log meal: a typo finds the food', { tag: ['@diet'] }, async ({ page }) => {
    await openLog(page);
    await searchIn(foodPicker(page), 'chiken');
    await expect(rows(foodPicker(page)).first()).toContainText(FOODS.chicken.name);
  });

  test('log meal: typed filters narrow the foods, strongest match first', { tag: ['@diet'] }, async ({ page }) => {
    await openLog(page);
    const picker = foodPicker(page);
    const search = picker.getByRole('combobox', { name: 'Search' });
    await expect(search).toBeEnabled(); // pressSequentially doesn't wait for it

    await search.pressSequentially('hi');
    await page.getByRole('option', { name: 'High in' }).click();
    await page.getByRole('option', { name: 'protein' }).click();
    await expect(search).toHaveValue('high:protein ');
    await expect(rows(picker).nth(0)).toContainText(FOODS.chicken.name);

    await search.pressSequentially('low:');
    await search.press('Enter');
    await expect(search).toHaveValue('high:protein low:carbs ');
    await expect(rows(picker).filter({ hasText: FOODS.yogurt.name })).toHaveCount(0);

    const chicken = rows(picker).filter({ hasText: FOODS.chicken.name }).first();
    const glows = (text: string) => chicken.getByText(text, { exact: true }).evaluate((el) => getComputedStyle(el).textShadow !== 'none');
    await expect.poll(async () => [await glows('31P'), await glows('0C'), await glows('3.6F')]).toEqual([true, true, false]);

    await chicken.click();
    await expect(search).toHaveValue('high:protein low:carbs ');
  });

  test('log meal: a word that could become a filter is only searched after a pause', { tag: ['@diet'] }, async ({ page }) => {
    await openLog(page);
    const picker = foodPicker(page);
    const search = picker.getByRole('combobox', { name: 'Search' });
    await expect(search).toBeEnabled(); // pressSequentially doesn't wait for it
    const searched: (string | null)[] = [];
    page.on('request', (r) => {
      const url = new URL(r.url());
      if (url.pathname.endsWith('/food/all')) searched.push(url.searchParams.get('q'));
    });

    await search.pressSequentially('high:', { delay: 150 });
    await expect(page.getByRole('option', { name: 'protein' })).toBeVisible();
    expect(searched).toEqual([]);

    await search.fill('');
    await search.pressSequentially('lo');
    await expect.poll(() => searched).toContain('lo');
  });

  test('log meal: Enter on the search box buttons presses them, not a row', { tag: ['@diet'] }, async ({ page }) => {
    await openLog(page);
    const picker = foodPicker(page);
    const search = picker.getByRole('combobox', { name: 'Search' });
    await searchIn(picker, 'zzqq');
    await expect(picker.getByRole('button', { name: 'Create "zzqq"' })).toBeVisible();
    await picker.getByRole('button', { name: 'Clear search' }).press('Enter');
    await expect(search).toHaveValue('');
    await expect(page.getByRole('dialog')).toHaveCount(0);

    await picker.getByRole('button', { name: 'Show filters' }).press('Enter');
    await expect(page.getByRole('option', { name: 'High in' })).toBeVisible();
  });

  test('log meal: the filter menu shows three tags, and stays open while clicking and searching in it', { tag: ['@diet'] }, async ({ page, api }) => {
    await api.put(`/diet/foods/${FOODS.oats.id}/tags`, { tags: ['breakfast', 'cereal', 'dinner', 'snack'] });
    await openLog(page);
    const picker = foodPicker(page);
    const search = picker.getByRole('combobox', { name: 'Search' });
    const values = page.getByRole('listbox', { name: 'Suggestions' }).getByRole('option');
    await picker.getByRole('button', { name: 'Show filters' }).click();
    await page.getByRole('option', { name: 'Low in' }).click();
    await expect(values).toHaveText(['carbs', 'fat']);
    const fat = (await values.last().boundingBox())!;
    await page.mouse.click(fat.x + 20, fat.y + fat.height * 1.5); // the empty space under the values
    await page.getByRole('option', { name: 'Tag' }).click();
    await expect(values).toHaveText(['breakfast', 'cereal', 'dinner']);
    await expect(search).toHaveValue('tag:');
    await expect(search).toBeFocused();

    const input = (await search.boundingBox())!;
    await page.mouse.click(input.x + 20, input.y - 5); // the field's own padding
    await search.click();
    await expect(search).toBeFocused();
    await expect(values).toHaveText(['breakfast', 'cereal', 'dinner']);

    await page.keyboard.type('sna');
    await expect(values).toHaveText(['snack']);
    await values.click();
    await expect(search).toHaveValue('tag:snack ');
    await expect(search).toBeFocused();

    await search.fill('rice low:');
    await expect(values).toHaveText(['carbs', 'fat']);
    await page.mouse.click(input.x + 8, input.y + input.height / 2); // on "rice"
    await expect(values).toHaveText(['carbs', 'fat']);
  });

  test('create meal: Escape clears the search before it closes the dialog', { tag: ['@diet'] }, async ({ page, isMobile }) => {
    await page.goto('/diet/edit-planned?view=day');
    if (isMobile) await page.getByRole('button', { name: 'Add meals' }).click();
    await page.getByRole('button', { name: 'Create meal' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Create meal' });
    const search = dialog.getByRole('combobox', { name: 'Search' });
    for (const text of ['oats', 'oats low:']) {
      await search.fill(text);
      await search.press('Escape');
      await expect(search).toHaveValue('');
      await expect(dialog).toBeVisible();
    }
    await search.press('Escape');
    await expect(dialog).toHaveCount(0);
  });

  test('create meal: tag a food, then find it by its tag on log meal', { tag: ['@diet'] }, async ({ page, isMobile }) => {
    await page.goto('/diet/edit-planned?view=day');
    if (isMobile) await page.getByRole('button', { name: 'Add meals' }).click();
    await page.getByRole('button', { name: 'Create meal' }).first().click();
    await page.getByRole('dialog', { name: 'Create meal' }).getByRole('button', { name: `Edit tags for ${FOODS.oats.name}` }).click();
    const dialog = page.getByRole('dialog', { name: `Tags for ${FOODS.oats.name}` });
    const newTag = dialog.getByRole('combobox', { name: 'Add a tag' });
    await newTag.fill('Cereal');
    await newTag.press('Enter');
    await newTag.fill('meal prep');
    const saved = waitForApi(page, 'PUT /diet/foods/:id/tags');
    await dialog.getByRole('button', { name: 'Save tags' }).click();
    await saved;
    await expect(dialog).toHaveCount(0);

    await openLog(page);
    const picker = foodPicker(page);
    await expect(picker.getByRole('button', { name: /^Edit tags for / })).toHaveCount(0);
    const foodRows = rows(picker).filter({ hasText: FOODS.oats.name });
    await searchIn(picker, 'tag:"meal prep" ');
    await expect(foodRows.first()).toContainText('cereal');
    await expect(rows(picker).filter({ hasText: FOODS.rice.name })).toHaveCount(0);
    await searchIn(picker, 'cereal');
    await expect(foodRows.first()).toBeVisible();
  });

  test('log meal: saved meals match a typo too', { tag: ['@diet'] }, async ({ page, api }) => {
    await api.createSavedMeal('Breakfast Burrito', [{ food_id: FOODS.egg.id, amount: 2 }]);
    await api.createSavedMeal('Chicken Rice Bowl', [{ food_id: FOODS.chicken.id, amount: 1 }]);
    await openLog(page);
    await searchIn(savedPicker(page), 'burito');
    await expect(rows(savedPicker(page)).first()).toContainText('Breakfast Burrito');
    await expect(rows(savedPicker(page)).filter({ hasText: 'Chicken Rice Bowl' })).toHaveCount(0);
  });
});
