import type { Locator, Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';

// /diet/restaurants. The website lookup is the real backend reading the fake upstream's /bistro.

interface Row {
  ID: number;
  name: string;
  website: string;
  status: string;
  cover: { version: string; fit: string } | null;
}
const list = async (api: { get: <T>(p: string) => Promise<T> }) => (await api.get<{ restaurants: Row[] }>('/diet/restaurants')).restaurants;
const card = (page: Page, name: string) => page.getByRole('link', { name: new RegExp(name) });
const loaded = (img: Locator) => expect.poll(() => img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0);

test.describe('restaurants', { tag: ['@diet'] }, () => {
  test('add from a website: fills the name, keeps a copy of the picked cover', async ({ page, api, upstream }) => {
    await page.goto('/diet/restaurants?tab=want_to_try');
    await page.getByRole('button', { name: 'Add restaurant' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Add restaurant' });
    await dialog.getByLabel('Website').fill(`${upstream.url}/bistro`);
    await expect(dialog.getByLabel('Name')).toHaveValue('Test Bistro');
    await expect(dialog.getByRole('button', { name: 'Image 1' })).toHaveAttribute('aria-pressed', 'true');
    const preview = dialog.getByRole('group', { name: 'Card preview' });
    await expect(preview).toContainText('Test Bistro');
    const first = await preview.locator('img').getAttribute('src');
    await dialog.getByRole('button', { name: 'Image 2' }).click();
    await expect(preview.locator('img')).not.toHaveAttribute('src', first ?? '');
    const saved = waitForApi(page, 'PUT /diet/restaurants/:id/cover');
    await dialog.getByRole('button', { name: 'Add', exact: true }).click();
    await saved;
    await expect(dialog).toBeHidden();

    await loaded(card(page, 'Test Bistro').locator('img'));
    expect(await list(api)).toMatchObject([{ name: 'Test Bistro', website: `${upstream.url}/bistro`, cover: { fit: 'cover' } }]);
  });

  test('edit: a picked cover replaces the old one, "No image" removes it', async ({ page, api, upstream }) => {
    const { restaurant } = await api.post<{ restaurant: Row }>('/diet/restaurants', { name: 'Bistro', website: `${upstream.url}/bistro` });
    await page.goto(`/diet/restaurants/${restaurant.ID}`);
    const pick = async (name: string, call: string) => {
      await page.getByRole('button', { name: 'Restaurant options' }).click();
      await page.getByRole('menuitem', { name: 'Edit details' }).click();
      await page.getByRole('button', { name, exact: true }).click();
      const saved = waitForApi(page, call);
      await page.getByRole('button', { name: 'Save', exact: true }).click();
      await saved;
      await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeHidden();
    };
    await pick('Image 2', 'PUT /diet/restaurants/:id/cover');
    expect((await list(api))[0]?.cover).not.toBeNull();
    await pick('No image', 'DELETE /diet/restaurants/:id/cover');
    expect((await list(api))[0]?.cover).toBeNull();

    // Editing something else must not bring a cover back.
    await page.getByRole('button', { name: 'Restaurant options' }).click();
    await page.getByRole('menuitem', { name: 'Edit details' }).click();
    await expect(page.getByRole('button', { name: 'Image 1', exact: true })).toHaveAttribute('aria-pressed', 'false');
    await page.getByLabel('Notes').fill('Cash only');
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeHidden();
    expect((await list(api))[0]?.cover).toBeNull();
  });

  test('add a tried restaurant with dishes: the dishes dialog returns to the form', async ({ page, api }) => {
    await page.goto('/diet/restaurants?tab=want_to_try');
    await page.getByRole('button', { name: 'Add restaurant' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Add restaurant' });
    await dialog.getByLabel('Name').fill('Bistro');
    const row = dialog.getByRole('button', { name: /Dishes you had/ });
    await expect(row).toBeHidden();
    const preview = dialog.getByRole('group', { name: 'Card preview' });
    await expect(preview).toContainText('#1');
    await dialog.getByText('Tried', { exact: true }).click();
    await expect(preview).toContainText('Not rated');
    await row.click();

    const dishes = page.getByRole('dialog', { name: 'What did you have at Bistro?' });
    await dishes.getByLabel('Dish name').fill('Soup');
    await dishes.getByLabel('Dish price').fill('9.5');
    await dishes.getByLabel('Dish price').press('Enter');
    await expect(dishes.getByRole('button', { name: 'Remove Soup' })).toBeVisible();
    await dishes.getByLabel('Dish name').fill('soup');
    await expect(dishes.getByText('That dish is already on the list')).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(dishes).toBeHidden();
    await expect(dialog.getByLabel('Name')).toHaveValue('Bistro');

    // Done also keeps a dish that was typed but not added.
    await row.click();
    await dishes.getByLabel('Dish name').fill('Salad');
    await dishes.getByRole('button', { name: 'Done' }).click();
    await expect(dishes).toBeHidden();
    await expect(row).toContainText('Soup, Salad');
    await expect(preview).toContainText('Rated 2.5');

    await dialog.getByRole('button', { name: 'Add', exact: true }).click();
    await expect(page).toHaveURL(/\/diet\/restaurants\/\d+$/);
    const [saved] = await list(api);
    expect(saved).toMatchObject({ name: 'Bistro', status: 'tried' });
    const detail = await api.get<{ restaurant: { dishes: { name: string; price: number | null }[] } }>(`/diet/restaurants/${saved?.ID}`);
    expect(detail.restaurant.dishes.map((d) => [d.name, d.price]).sort()).toEqual([['Salad', null], ['Soup', 9.5]]);
  });

  test.describe('unreadable site', () => {
    test.use({ allowedErrors: [/422/] });
    test('a site that cannot be read still saves the restaurant', async ({ page, api, upstream }) => {
      await page.goto('/diet/restaurants');
      await page.getByRole('button', { name: 'Add restaurant' }).first().click();
      const dialog = page.getByRole('dialog', { name: 'Add restaurant' });
      await dialog.getByLabel('Website').fill(`${upstream.url}/nothing-here`);
      await expect(dialog.getByText("Couldn't read that website.")).toBeVisible();
      await dialog.getByLabel('Name').fill('Quiet Place');
      await dialog.getByRole('button', { name: 'Add', exact: true }).click();
      await expect(dialog).toBeHidden();
      expect(await list(api)).toMatchObject([{ name: 'Quiet Place', cover: null }]);
    });
  });

  test('delete a dish, then Undo: it comes back in its place with its rating, price and notes', async ({ page, api }) => {
    const { restaurant } = await api.post<{ restaurant: Row }>('/diet/restaurants', { name: 'Bistro' });
    for (const dish of [
      { name: 'Soup', rating: 4.5, price: 9.5, notes: 'Extra hot' },
      { name: 'Salad', rating: 3, price: null, notes: '' },
    ]) {
      await api.post(`/diet/restaurants/${restaurant.ID}/dishes`, dish);
    }
    const dishes = async () =>
      (await api.get<{ restaurant: { dishes: Record<string, unknown>[] } }>(`/diet/restaurants/${restaurant.ID}`)).restaurant.dishes.map((d) => [
        d.name,
        d.rating,
        d.price,
        d.notes,
      ]);
    const before = await dishes();
    await page.goto(`/diet/restaurants/${restaurant.ID}`);
    await page.getByRole('button', { name: /^Soup/ }).click();
    const deleted = waitForApi(page, 'DELETE /diet/restaurants/:id/dishes/:dishId');
    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await deleted;
    await expect(page.getByRole('button', { name: /^Soup/ })).toHaveCount(0);

    const restored = waitForApi(page, 'POST /diet/restaurants/:id/dishes');
    await page.getByRole('button', { name: 'Undo', exact: true }).click();
    await restored;
    await expect(page.getByRole('button', { name: /^Soup/ })).toBeVisible();
    expect(await dishes()).toEqual(before);
  });

  test('a new dish starts at 2.5 stars and keeps its price; Back returns to the list', async ({ page, api }) => {
    const { restaurant } = await api.post<{ restaurant: Row }>('/diet/restaurants', { name: 'Bistro' });
    await page.goto(`/diet/restaurants/${restaurant.ID}`);
    await page.getByLabel('Dish name').fill('Soup');
    await page.getByLabel('Dish price').fill('9.5');
    const saved = waitForApi(page, 'POST /diet/restaurants/:id/dishes');
    await page.getByRole('button', { name: 'Add', exact: true }).click();
    await saved;
    await expect(page.getByLabel('Dish name')).toHaveValue('');
    const detail = await api.get<{ restaurant: { dishes: { name: string; rating: number; price: number }[] } }>(`/diet/restaurants/${restaurant.ID}`);
    expect(detail.restaurant.dishes).toMatchObject([{ name: 'Soup', rating: 2.5, price: 9.5 }]);
    await expect(page.getByText('$9.50')).toBeVisible();

    await page.getByRole('button', { name: /^Back/ }).click();
    await expect(page).toHaveURL(/\/diet\/restaurants$/);
    await expect(card(page, 'Bistro')).toBeVisible();
  });

  test('your own rating replaces the dish score and marks it tried; the menu moves it back', async ({ page, api }) => {
    const { restaurant } = await api.post<{ restaurant: Row }>('/diet/restaurants', { name: 'Bistro' });
    await page.goto(`/diet/restaurants/${restaurant.ID}`);
    const PATCH = 'PATCH /diet/restaurants/:id';
    const read = async () => (await api.get<{ restaurant: Row & { rating: number | null } }>(`/diet/restaurants/${restaurant.ID}`)).restaurant;

    const rated = waitForApi(page, PATCH);
    await page.getByRole('group', { name: 'Your rating' }).getByRole('radio', { name: /^4 / }).check({ force: true });
    await rated;
    expect(await read()).toMatchObject({ rating: 4, status: 'tried' });

    const cleared = waitForApi(page, PATCH);
    await page.getByRole('button', { name: 'Clear', exact: true }).click();
    await cleared;
    expect((await read()).rating).toBeNull();

    await page.getByRole('button', { name: 'Restaurant options' }).click();
    const moved = waitForApi(page, PATCH);
    await page.getByRole('menuitem', { name: 'Move to Want to try' }).click();
    await moved;
    expect((await read()).status).toBe('want_to_try');
  });

  test('Back returns to the tab you left', async ({ page, api }) => {
    await api.post('/diet/restaurants', { name: 'Bistro' });
    await page.goto('/diet/restaurants');
    const tab = (name: RegExp) => page.getByRole('button', { name });
    await expect(tab(/^Tried/)).toHaveAttribute('aria-pressed', 'true');
    await tab(/^Want to try/).click();
    await card(page, 'Bistro').click();
    await expect(page).toHaveURL(/\/restaurants\/\d+$/);
    await page.getByRole('button', { name: /^Back/ }).click();
    await expect(tab(/^Want to try/)).toHaveAttribute('aria-pressed', 'true');
    await expect(card(page, 'Bistro')).toBeVisible();

    await tab(/^Tried/).click();
    await expect(tab(/^Tried/)).toHaveAttribute('aria-pressed', 'true');
    await expect(card(page, 'Bistro')).toBeHidden();
  });

  test('want to try: reorder and mark tried from the card menu', async ({ page, api }) => {
    for (const name of ['Alpha', 'Beta']) await api.post('/diet/restaurants', { name });
    await page.goto('/diet/restaurants?tab=want_to_try');
    const choose = async (name: string, item: string, call: string) => {
      await page.getByRole('button', { name: `Options for ${name}` }).click();
      const saved = waitForApi(page, call);
      await page.getByRole('menuitem', { name: item }).click();
      await saved;
    };
    await choose('Beta', 'Move to top', 'PUT /diet/restaurants/want-to-try/order');
    await expect(card(page, 'Beta')).toContainText('#1');
    await choose('Beta', 'Mark tried', 'PATCH /diet/restaurants/:id');
    await expect(card(page, 'Beta')).toHaveCount(0);
    expect((await list(api)).map((r) => [r.name, r.status])).toEqual([['Alpha', 'want_to_try'], ['Beta', 'tried']]);
  });
});
