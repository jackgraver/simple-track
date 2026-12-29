import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import type { Api } from '../../fixtures/api';

// The fixtures' clock: Thursday 2026-01-15, in the week of the 11th to the 17th.
const HOUR = 48;

test.describe('time: the week', { tag: ['@time'] }, () => {
  let work: number;
  test.beforeEach(async ({ api }) => {
    work = (await api.post<{ category: { id: number } }>('/time/categories', { name: 'Work', color: 1 })).category.id;
  });

  const plan = (api: Api, from: string, to: string) =>
    api.post('/time/blocks', { kind: 'planned', category_id: work, starts_at: `2026-01-${from}`, ends_at: `2026-01-${to}` });

  const planned = async (api: Api) =>
    (await api.get<{ blocks: { starts_at: string; ends_at: string }[] }>('/time/blocks?from=2026-01-04&to=2026-01-31')).blocks.map(
      (b) => `${b.starts_at.slice(8)}-${b.ends_at.slice(11)}`,
    );

  const day = (page: Page, name: string) => page.getByRole('group', { name });

  test.describe('on the grid', () => {
    test.skip(({ isMobile }) => isMobile, 'the grid is desktop only');

    /** Drags the first block of one day by `hours` onto another, still holding. */
    async function dragTo(page: Page, from: string, to: string, hours: number) {
      const block = day(page, from).getByRole('button').first();
      await block.scrollIntoViewIfNeeded();
      const box = (await block.boundingBox())!;
      const target = (await day(page, to).boundingBox())!;
      await page.mouse.move(box.x + box.width / 2, box.y + 20);
      await page.mouse.down();
      await page.mouse.move(target.x + target.width / 2, box.y + 20 + hours * HOUR, { steps: 10 });
    }

    test('a block moves to another day, around what is there, and Undo puts it back', async ({ page, api }) => {
      await plan(api, '15T09:00', '15T10:00');
      await plan(api, '16T10:00', '16T11:00');
      await page.goto('/time/week');
      await dragTo(page, 'Thursday', 'Friday', 1.25);
      await expect(day(page, 'Friday').getByRole('button')).toHaveCount(2);
      const saved = waitForApi(page, 'PUT /time/blocks/:id');
      await page.mouse.up();
      await saved;
      expect(await planned(api)).toEqual(['16T10:00-11:00', '16T11:00-12:00']);

      const undone = waitForApi(page, 'PUT /time/blocks/:id');
      await page.getByRole('button', { name: 'Undo' }).click();
      await undone;
      expect(await planned(api)).toEqual(['15T09:00-10:00', '16T10:00-11:00']);
    });

    test('dragging a side edge repeats a block across days, filling around what is there', async ({ page, api }) => {
      await plan(api, '12T09:00', '12T17:00');
      await plan(api, '13T12:00', '13T13:00');
      const before = await planned(api);
      await page.goto('/time/week');
      const block = day(page, 'Monday').getByRole('button').first();
      const box = (await block.boundingBox())!;
      const target = (await day(page, 'Wednesday').boundingBox())!;
      const grabEdge = async () => {
        await page.mouse.move(box.x + box.width - 3, box.y + 100);
        await page.mouse.down();
        await page.mouse.move(target.x + 30, box.y + 100, { steps: 10 });
        await expect(page.locator('[data-ghost]')).toHaveCount(3);
      };
      await grabEdge();
      await page.keyboard.press('Escape');
      await page.mouse.up();
      await expect(page.locator('[data-ghost]')).toHaveCount(0);
      expect(await planned(api)).toEqual(before);

      await grabEdge();
      const saved = waitForApi(page, 'POST /time/blocks/:id/repeat');
      await page.mouse.up();
      await saved;
      await expect(page.getByText('Repeated on 2 days', { exact: true })).toBeVisible();
      await expect(page.locator('[data-ghost]')).toHaveCount(0);
      expect(await planned(api)).toEqual(['12T09:00-17:00', '13T09:00-12:00', '13T12:00-13:00', '13T13:00-17:00', '14T09:00-17:00']);

      const undone = waitForApi(page, 'POST /time/plan/copy/undo');
      await page.getByRole('button', { name: 'Undo' }).click();
      await undone;
      expect(await planned(api)).toEqual(before);
    });

    test('the margin beside a block belongs to it, and only the edge under the pointer shows its grip', async ({ page, api }) => {
      await plan(api, '15T09:00', '15T11:00');
      await page.goto('/time/week');
      const block = day(page, 'Thursday').getByRole('button').first();
      const lane = (await day(page, 'Thursday').boundingBox())!;
      const box = (await block.boundingBox())!;
      expect([box.x, box.width]).toEqual([lane.x, lane.width]);

      const shownGrips = () =>
        block.locator('[data-edge] > span').evaluateAll((els) => els.map((el) => getComputedStyle(el).opacity === '1'));
      const [w, h] = [box.width, box.height];
      // left, right, top, bottom
      for (const [i, [x, y]] of [[2, h / 2], [w - 2, h / 2], [w / 2, 3], [w / 2, h - 3]].entries()) {
        await page.mouse.move(box.x + x!, box.y + y!);
        await expect.poll(shownGrips).toEqual([0, 1, 2, 3].map((n) => n === i));
      }
      await page.mouse.move(box.x + w / 2, box.y + h / 2);
      await expect.poll(shownGrips).toEqual([false, false, false, false]);
    });

    test("a night's sleep moves whole, by the part in the next morning", async ({ page, api }) => {
      await plan(api, '12T23:00', '13T07:00');
      await page.goto('/time/week');
      await dragTo(page, 'Tuesday', 'Friday', 0);
      const saved = waitForApi(page, 'PUT /time/blocks/:id');
      await page.mouse.up();
      await saved;
      expect(await planned(api)).toEqual(['15T23:00-07:00']);
      await expect(day(page, 'Thursday').getByRole('button')).toHaveCount(1);
      await expect(day(page, 'Friday').getByRole('button')).toHaveCount(1);
    });
  });

  test('a day is copied to others, keeping what is planned there', async ({ page, api }) => {
    await plan(api, '15T09:00', '15T10:00');
    await plan(api, '15T14:00', '15T15:00');
    await plan(api, '16T09:30', '16T10:30');
    await page.goto('/time/week');
    await page.getByRole('button', { name: 'Options for Thursday' }).click();
    await page.getByRole('menuitem', { name: 'Copy plan to…' }).click();
    const form = page.getByRole('dialog', { name: 'Copy Thursday' });
    await form.getByRole('button', { name: 'Weekdays' }).click();
    await form.getByRole('checkbox', { name: 'Mon, Jan 19' }).click();
    await form.getByRole('button', { name: 'Copy', exact: true }).click();
    await expect(form).toHaveCount(0);
    await expect(page.getByText('Copied 3 blocks, left out 1 that overlapped your plan', { exact: true })).toBeVisible();
    const before = ['15T09:00-10:00', '15T14:00-15:00', '16T09:30-10:30'];
    expect(await planned(api)).toEqual([...before, '16T14:00-15:00', '19T09:00-10:00', '19T14:00-15:00']);

    const undone = waitForApi(page, 'POST /time/plan/copy/undo');
    await page.getByRole('button', { name: 'Undo' }).click();
    await undone;
    expect(await planned(api)).toEqual(before);
  });

  test('last week is copied onto the days left, and this week to the next', async ({ page, api }, { project }) => {
    test.skip(project.name === 'mobile', 'same actions, in a menu there');
    await plan(api, '06T09:00', '06T10:00'); // Tuesday, already over this week
    await plan(api, '09T09:00', '09T10:00');
    await page.goto('/time/week');
    const copied = waitForApi(page, 'POST /time/plan/copy');
    await page.getByRole('button', { name: 'Copy last week here' }).click();
    await copied;
    expect((await planned(api)).slice(2)).toEqual(['16T09:00-10:00']);

    await page.getByRole('button', { name: 'Copy to next week' }).click();
    await expect(page.getByRole('heading', { name: 'Jan 18 – Jan 24' })).toBeVisible();
    await expect(day(page, 'Friday, Jan 23').getByRole('button')).toHaveCount(1);
  });

  test('a block changes day in its form', async ({ page, api }) => {
    await plan(api, '15T09:00', '15T10:00');
    await page.goto('/time/week');
    await page.getByRole('button', { name: /^Work.*9:00/ }).click();
    const form = page.getByRole('dialog', { name: 'Edit planned time' });
    await form.getByLabel('Day').selectOption({ label: 'Saturday, Jan 17' });
    const saved = waitForApi(page, 'PUT /time/blocks/:id');
    await form.getByRole('button', { name: 'Save' }).click();
    await saved;
    expect(await planned(api)).toEqual(['17T09:00-10:00']);
  });

  test('the view switch keeps the day', async ({ page }) => {
    await page.goto('/time?offset=-7');
    await page.getByRole('group', { name: 'View' }).getByText('Week').click();
    await expect(page.getByRole('heading', { name: 'Jan 18 – Jan 24' })).toBeVisible();
    await page.getByRole('group', { name: 'View' }).getByText('Day').click();
    await expect(page.getByRole('heading', { name: 'Thu, Jan 22' })).toBeVisible();
  });
});
