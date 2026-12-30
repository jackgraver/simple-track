import type { Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import type { Api } from '../../fixtures/api';

// The fixtures' clock: Thursday 2026-01-15, 12:00.
const DAY = '2026-01-15';

type Kind = 'planned' | 'actual';

async function category(api: Api, name: string) {
  const r = await api.post<{ category: { id: number } }>('/time/categories', { name, color: 1 });
  return r.category.id;
}

const block = (api: Api, kind: Kind, categoryId: number, from: string, to: string) =>
  api.post('/time/blocks', { kind, category_id: categoryId, starts_at: `${DAY}T${from}`, ends_at: `${DAY}T${to}` });

type Block = { kind: Kind; category_id: number; starts_at: string; ends_at: string; planned_block_id: number | null };
const logged = async (api: Api) =>
  (await api.get<{ blocks: Block[] }>(`/time/blocks?from=${DAY}&to=${DAY}`)).blocks
    .filter((b) => b.kind === 'actual')
    .map((b) => [b.category_id, b.starts_at.slice(11), b.ends_at.slice(11), b.planned_block_id !== null]);

const dialog = (page: Page, name: string) => page.getByRole('dialog', { name });

// The desktop timeline has its own tests (drag.spec.ts).
test.describe('time: the day', { tag: ['@phone-only', '@time'] }, () => {
  test('a first visit offers starter categories, then logs time', { tag: ['@smoke'] }, async ({ page, api }) => {
    await page.goto('/time');
    await page.getByRole('button', { name: 'Use these' }).click();
    await page.getByRole('main').getByRole('button', { name: 'Log time' }).first().click();

    const form = dialog(page, 'Add logged time');
    await form.getByRole('button', { name: 'Save' }).click();
    await expect(form.getByText('Pick a category')).toBeVisible();
    await form.getByText('Work', { exact: true }).click();
    const saved = waitForApi(page, 'POST /time/blocks');
    await form.getByRole('button', { name: 'Save' }).click();
    await saved;
    await expect(form).toBeHidden();
    await expect(page.getByText('Your log is up to date')).toBeVisible();
    expect((await logged(api)).map((b) => b.slice(1))).toEqual([['11:00', '12:00', false]]);
  });

  test('log the day: confirm the plan, do something else, delete and undo', async ({ page, api }) => {
    const work = await category(api, 'Work');
    const chores = await category(api, 'Chores');
    const gym = await category(api, 'Gym');
    await block(api, 'planned', work, '08:00', '09:00');
    await block(api, 'planned', work, '09:00', '11:00');
    await block(api, 'planned', gym, '11:00', '13:00');
    await page.goto('/time');
    const main = page.getByRole('main');

    await expect(main.getByText('You planned Work')).toBeVisible();
    let saved = waitForApi(page, 'POST /time/blocks');
    await main.getByRole('button', { name: 'Did it' }).click();
    await saved;

    // An overlap with what's logged is refused in the form.
    await expect(main.getByText(/You planned Work, 9:00/)).toBeVisible();
    await main.getByRole('button', { name: 'Something else' }).click();
    const form = dialog(page, 'Add logged time');
    await form.getByText('Chores', { exact: true }).click();
    await form.getByLabel('From').selectOption({ value: String(8 * 60) });
    await expect(form.getByText(/^Overlaps Work/)).toBeVisible();
    await form.getByLabel('From').selectOption({ value: String(9 * 60) });
    await expect(form.getByText(/^Overlaps/)).toBeHidden();
    saved = waitForApi(page, 'POST /time/blocks');
    await form.getByRole('button', { name: 'Save' }).click();
    await saved;

    // It is 12:00, so only the first hour of the gym is logged.
    await expect(main.getByText('You planned Gym')).toBeVisible();
    await main.getByRole('button', { name: 'Did it' }).click();
    await expect(main.getByText('Your log is up to date')).toBeVisible();
    const log = [
      [work, '08:00', '09:00', true],
      [chores, '09:00', '11:00', false],
      [gym, '11:00', '12:00', true],
    ];
    expect(await logged(api)).toEqual(log);
    // The plan stays as it was.
    const all = await api.get<{ blocks: Block[] }>(`/time/blocks?from=${DAY}&to=${DAY}`);
    expect(all.blocks.filter((b) => b.kind === 'planned').map((b) => b.category_id)).toEqual([work, work, gym]);

    await page.reload();
    const row = main.getByRole('button', { name: /^Chores.*9:00/ });
    await row.click();
    const gone = waitForApi(page, 'DELETE /time/blocks/:id');
    await dialog(page, 'Edit logged time').getByRole('button', { name: 'Delete' }).click();
    await gone;
    await expect(row).toBeHidden();
    const restored = waitForApi(page, 'POST /time/blocks');
    await page.getByRole('button', { name: 'Undo' }).click();
    await restored;
    await expect(row).toBeVisible();
    expect(await logged(api)).toEqual(log);
  });
});
