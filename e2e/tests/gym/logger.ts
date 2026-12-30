import type { Locator, Page } from '@playwright/test';
import { expect } from '../../fixtures';

// Shared helpers for the per-exercise logger (/gym/logging/:id). Not a spec: Playwright only runs
// *.spec.ts. Seed: "Legs" is today's plan (the epoch is a Thursday), plan 3, exercises 9-12.

export const TODAY = '2026-01-15';
export const LAST_WEEK = '2026-01-08';
export const PUSH_PLAN = 1;
export const LEGS_PLAN = 3;
export const LEGS = {
  squat: { id: 9, name: 'Back Squat' },
  rdl: { id: 10, name: 'Romanian Deadlift' },
  legPress: { id: 11, name: 'Leg Press' },
  legCurl: { id: 12, name: 'Leg Curl' },
} as const;
export const SETS = 'POST /workout/sets';

export const setsList = (page: Page) => page.getByRole('region', { name: 'Sets' });
export const setRow = (page: Page, n: number) => setsList(page).getByText(new RegExp(`^Set ${n} ·`));
/** The primary action: "Log Set N" while logging, "Save Set N" while editing a set. */
export const logButton = (page: Page, n: number) => page.getByRole('button', { name: `Log Set ${n}`, exact: true });
export const saveButton = (page: Page, n: number) => page.getByRole('button', { name: `Save Set ${n}`, exact: true });

export async function openExercise(page: Page, ex: { id: number; name: string }) {
  await page.goto(`/gym/logging/${ex.id}`);
  await expect(page.getByRole('heading', { name: ex.name })).toBeVisible();
}

/** Resolves once nothing on the page has scrolled for ~300ms. */
export function scrollSettled(page: Page) {
  return page.evaluate(
    () =>
      new Promise<void>((done) => {
        let timer = setTimeout(done, 300);
        document.addEventListener(
          'scroll',
          () => {
            clearTimeout(timer);
            timer = setTimeout(done, 300);
          },
          { capture: true },
        );
      }),
  );
}

/**
 * Set a NumberSlider (reps, cardio minutes, weight) inside `scope` through its range input. The ruler
 * smooth-scrolls to the value; wait for it to settle and check again, since a late scroll event could
 * still move the value (simple-track-42: reps slider race).
 */
export async function pickSliderValue(page: Page, scope: Locator, value: number | string) {
  const slider = scope.getByRole('slider');
  await slider.fill(String(value));
  await expect(slider).toHaveValue(String(value));
  await scrollSettled(page);
  await expect(slider).toHaveValue(String(value));
}

const sliderBox = async (scope: Locator) => {
  const box = await scope.locator('[data-no-drawer-swipe]').boundingBox();
  if (!box) throw new Error('slider not visible');
  return box;
};

/**
 * Tap the slider `ticks` ticks right of the centre line (left if negative), as a finger would. `ruler`
 * taps the tick numbers along its bottom edge, clear of the marker pills at the top corners; `top`
 * taps the value row, which moves the ruler on a swipe but must not pick a tick on a tap.
 */
export async function tapSlider(scope: Locator, ticks: number, at: 'ruler' | 'top' = 'ruler') {
  const box = await sliderBox(scope);
  const y = at === 'ruler' ? box.y + box.height - 8 : box.y + 8;
  await scope.page().mouse.click(box.x + box.width / 2 + ticks * 32, y);
}

/** Scroll the ruler `ticks` ticks with a horizontal wheel, the native scroll path a swipe takes. */
export async function wheelRuler(scope: Locator, ticks: number) {
  const box = await sliderBox(scope);
  const mouse = scope.page().mouse;
  await mouse.move(box.x + box.width / 2, box.y + box.height - 8);
  await mouse.wheel(ticks * 32, 0);
}

export const repsSlider = (page: Page) => page.getByRole('region', { name: 'Reps' });

/** Set the logger's reps slider. */
export const setReps = (page: Page, reps: number) => pickSliderValue(page, repsSlider(page), reps);

/** Assert the reps slider's current value without touching it. */
export async function expectReps(page: Page, reps: number) {
  await expect(repsSlider(page).getByRole('slider')).toHaveValue(String(reps));
}
