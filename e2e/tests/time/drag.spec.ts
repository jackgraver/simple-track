import type { Locator, Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import type { Api } from '../../fixtures/api';

const DAY = '2026-01-15';
/** The timeline's scale. */
const HOUR = 60;

test.describe('time: dragging on the timeline', { tag: ['@time'] }, () => {
  test.skip(({ isMobile }) => isMobile, 'the timeline is desktop only');

  let work: number;
  test.beforeEach(async ({ api }) => {
    work = (await api.post<{ category: { id: number } }>('/time/categories', { name: 'Work', color: 1 })).category.id;
    await plan(api, '09:00', '10:00');
    await plan(api, '12:00', '13:00');
  });

  const plan = (api: Api, from: string, to: string) =>
    api.post('/time/blocks', { kind: 'planned', category_id: work, starts_at: `${DAY}T${from}`, ends_at: `${DAY}T${to}` });

  const planned = async (api: Api) =>
    (await api.get<{ blocks: { starts_at: string; ends_at: string }[] }>(`/time/blocks?from=${DAY}&to=${DAY}`)).blocks.map(
      (b) => `${b.starts_at.slice(11)}-${b.ends_at.slice(11)}`,
    );

  const lane = (page: Page) => page.getByRole('group', { name: 'Plan' });
  const first = (page: Page) => lane(page).getByRole('button').first();

  /** Presses `y` px from the top of `el` (negative: from its bottom) and moves by `dy`, still holding. */
  async function press(page: Page, el: Locator, y: number, dy: number) {
    await el.scrollIntoViewIfNeeded();
    const box = (await el.boundingBox())!;
    const [x, top] = [box.x + box.width / 2, y < 0 ? box.y + box.height + y : box.y + y];
    await page.mouse.move(x, top);
    await page.mouse.down();
    await page.mouse.move(x, top + dy, { steps: 8 });
  }

  async function drop(page: Page) {
    const saved = waitForApi(page, 'PUT /time/blocks/:id');
    await page.mouse.up();
    await saved;
  }

  test('a block moves, stops at its neighbour, and Undo puts it back', async ({ page, api }) => {
    await page.goto('/time');
    await press(page, first(page), 30, HOUR);
    await drop(page);
    expect(await planned(api)).toEqual(['10:00-11:00', '12:00-13:00']);
    await expect(page.getByRole('dialog')).toHaveCount(0);

    const undone = waitForApi(page, 'PUT /time/blocks/:id');
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    expect(await planned(api)).toEqual(['09:00-10:00', '12:00-13:00']);

    await press(page, first(page), 30, 2.4 * HOUR);
    await drop(page);
    expect(await planned(api)).toEqual(['11:00-12:00', '12:00-13:00']);
  });

  test('an edge resizes the block', async ({ page, api }) => {
    await page.goto('/time');
    await press(page, first(page), -3, 0.75 * HOUR);
    await drop(page);
    expect(await planned(api)).toEqual(['09:00-10:45', '12:00-13:00']);
    await press(page, first(page), 3, -HOUR);
    await drop(page);
    expect(await planned(api)).toEqual(['08:00-10:45', '12:00-13:00']);
  });

  test('dragging over free time adds a block with those times', async ({ page, api }) => {
    await page.goto('/time');
    await press(page, lane(page), 3 * HOUR + 2, 1.5 * HOUR); // the timeline starts at 7:00
    await page.mouse.up();
    const form = page.getByRole('dialog', { name: 'Add planned time' });
    await form.getByText('Work', { exact: true }).click();
    const saved = waitForApi(page, 'POST /time/blocks');
    await form.getByRole('button', { name: 'Save' }).click();
    await saved;
    expect(await planned(api)).toEqual(['09:00-10:00', '10:00-11:30', '12:00-13:00']);
  });

  test('Esc cancels a drag, and a click still opens the block', async ({ page, api }) => {
    await page.goto('/time');
    await press(page, first(page), 30, HOUR);
    await page.keyboard.press('Escape');
    await page.mouse.up();
    await expect(first(page)).toHaveAccessibleName(/9:00/);
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(await planned(api)).toEqual(['09:00-10:00', '12:00-13:00']);

    await first(page).click();
    await expect(page.getByRole('dialog', { name: 'Edit planned time' })).toBeVisible();
  });

  test.describe('refused by the server', () => {
    test.use({ allowedErrors: [/409/] });

    test('a move the server refuses goes back', async ({ page, api }) => {
      await page.goto('/time');
      await expect(first(page)).toBeVisible();
      await plan(api, '10:00', '11:00'); // from another device; this page doesn't know
      await press(page, first(page), 30, HOUR);
      const refused = page.waitForResponse((r) => r.request().method() === 'PUT' && r.status() === 409);
      await page.mouse.up();
      await refused;
      await expect(page.getByText('that overlaps another block')).toBeVisible();
      await expect(first(page)).toHaveAccessibleName(/9:00/);
    });
  });
});
