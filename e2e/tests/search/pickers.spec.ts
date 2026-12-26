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
  await scope.getByRole('textbox', { name: 'Search' }).fill(text);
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

  test('log meal: saved meals match a typo too', { tag: ['@diet'] }, async ({ page, api }) => {
    await api.createSavedMeal('Breakfast Burrito', [{ food_id: FOODS.egg.id, amount: 2 }]);
    await api.createSavedMeal('Chicken Rice Bowl', [{ food_id: FOODS.chicken.id, amount: 1 }]);
    await openLog(page);
    await searchIn(savedPicker(page), 'burito');
    await expect(rows(savedPicker(page)).first()).toContainText('Breakfast Burrito');
    await expect(rows(savedPicker(page)).filter({ hasText: 'Chicken Rice Bowl' })).toHaveCount(0);
  });
});
