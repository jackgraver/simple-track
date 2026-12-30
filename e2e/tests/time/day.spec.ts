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

test.describe('time: the day', { tag: ['@time'] }, () => {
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

  test('confirming the plan logs it block by block, up to now', async ({ page, api }) => {
    const work = await category(api, 'Work');
    const gym = await category(api, 'Gym');
    await block(api, 'planned', work, '08:00', '10:00');
    await block(api, 'planned', gym, '11:00', '13:00');
    await page.goto('/time');

    const main = page.getByRole('main');
    await expect(main.getByText('You planned Work')).toBeVisible();
    await main.getByRole('button', { name: 'Did it' }).click();
    await expect(main.getByText('You planned Gym')).toBeVisible();
    await main.getByRole('button', { name: 'Did it' }).click();
    await expect(main.getByText('Your log is up to date')).toBeVisible();
    expect(await logged(api)).toEqual([
      [work, '08:00', '10:00', true],
      [gym, '11:00', '12:00', true],
    ]);
  });

  test('doing something else leaves the plan alone, and an overlap is refused in the form', async ({ page, api }) => {
    const work = await category(api, 'Work');
    const chores = await category(api, 'Chores');
    await block(api, 'planned', work, '09:00', '12:00');
    await block(api, 'actual', work, '07:00', '09:00');
    await page.goto('/time');

    await page.getByRole('button', { name: 'Something else' }).click();
    const form = dialog(page, 'Add logged time');
    await form.getByText('Chores', { exact: true }).click();
    await form.getByLabel('From').selectOption({ value: String(8 * 60) });
    await expect(form.getByText(/^Overlaps Work/)).toBeVisible();
    await form.getByLabel('From').selectOption({ value: String(9 * 60) });
    await expect(form.getByText(/^Overlaps/)).toBeHidden();
    const saved = waitForApi(page, 'POST /time/blocks');
    await form.getByRole('button', { name: 'Save' }).click();
    await saved;
    expect(await logged(api)).toEqual([
      [work, '07:00', '09:00', false],
      [chores, '09:00', '12:00', false],
    ]);
    const all = await api.get<{ blocks: Block[] }>(`/time/blocks?from=${DAY}&to=${DAY}`);
    expect(all.blocks.filter((b) => b.kind === 'planned')).toMatchObject([{ category_id: work, starts_at: `${DAY}T09:00`, ends_at: `${DAY}T12:00` }]);
  });

  test('a logged block can be deleted and put back', async ({ page, api }) => {
    const work = await category(api, 'Work');
    await block(api, 'actual', work, '09:00', '11:00');
    await page.goto('/time');

    const row = page.getByRole('main').getByRole('button', { name: /^Work.*9:00/ });
    await row.click();
    await dialog(page, 'Edit logged time').getByRole('button', { name: 'Delete' }).click();
    await expect(row).toBeHidden();
    await page.getByRole('button', { name: 'Undo' }).click();
    await expect(row).toBeVisible();
    expect(await logged(api)).toEqual([[work, '09:00', '11:00', false]]);
  });
});
