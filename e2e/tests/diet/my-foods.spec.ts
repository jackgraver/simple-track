import type { APIRequestContext, Page } from '@playwright/test';
import { expect, test, waitForApi } from '../../fixtures';
import { FOODS, foodPicker, openLog } from './logmeal-helpers';

// Personal foods (simple-track-1): a user's foods are private to them, the admin keeps the global
// ones. The seeded dev user is the admin and the creator of every seed food.

const PASSWORD = 'zoe-password-1';

/** A second, non-admin account with a password. */
async function createZoe(api: { post: <T>(path: string, data?: unknown) => Promise<T> }) {
  const created = await api.post<{ link: { path: string } }>('/admin/users', { username: 'zoe' });
  const token = created.link.path.split('/setup/')[1];
  await api.post('/auth/setup', { token, password: PASSWORD });
}

/** `base` is '/api' through the front door (a page's request), or the worker's backend URL. */
async function signIn(request: APIRequestContext, base = '/api') {
  const login = await request.post(`${base}/auth/login`, { data: { username: 'zoe', password: PASSWORD } });
  expect(login.ok()).toBe(true);
}

const row = (page: Page, name: string) => page.getByRole('listitem').filter({ hasText: name });

async function openMyFoods(page: Page) {
  await page.goto('/diet/foods');
  await expect(page.getByRole('heading', { name: 'My foods' })).toBeVisible();
}

test.describe('the admin', () => {
  // The refused switch answers 409, which the browser logs as a failed resource.
  test.use({ allowedErrors: [/status of 409/] });

  test('a global food another user has saved stays global; one nobody else used goes private', { tag: ['@diet'] }, async ({ page, api, playwright }) => {
    await createZoe(api);
    const zoe = await playwright.request.newContext();
    await signIn(zoe, api.baseUrl);
    const saved = await zoe.post(`${api.baseUrl}/diet/meals/saved-meal/new`, {
      data: { name: 'Porridge', items: [{ food_id: FOODS.oats.id, amount: 1, group_id: '', group_label: '', composite_food_id: null }] },
    });
    expect(saved.ok()).toBe(true);
    await zoe.dispose();

    await openMyFoods(page);
    await expect(row(page, FOODS.oats.name)).toContainText('Global');

    await row(page, FOODS.oats.name).getByRole('button').first().click();
    const dialog = page.getByRole('dialog', { name: `Edit ${FOODS.oats.name}` });
    await dialog.getByRole('switch', { name: /Global/ }).click();
    const refused = page.waitForResponse((r) => r.url().includes(`/api/diet/foods/${FOODS.oats.id}`) && r.status() === 409);
    await dialog.getByRole('button', { name: 'Save' }).click();
    await refused;
    await expect(page.getByText('other people use this food, so it stays global').first()).toBeVisible();
    await expect(dialog).toBeVisible();
    await page.keyboard.press('Escape');

    await page.reload();
    await expect(row(page, FOODS.oats.name)).toContainText('Global');

    // Olive oil only ever had the admin's meals, so it can go private.
    await row(page, FOODS.oil.name).getByRole('button').first().click();
    const oil = page.getByRole('dialog', { name: `Edit ${FOODS.oil.name}` });
    await oil.getByRole('switch', { name: /Global/ }).click();
    const saveOil = page.waitForResponse((r) => r.url().includes(`/api/diet/foods/${FOODS.oil.id}`) && r.ok());
    await oil.getByRole('button', { name: 'Save' }).click();
    await saveOil;
    await expect(oil).toBeHidden();
    await page.reload();
    await expect(row(page, FOODS.oil.name)).toContainText('Private');
  });
});

test('tags set while editing a food are kept, and find it on log meal', { tag: ['@diet'] }, async ({ page }) => {
  await openMyFoods(page);
  await row(page, FOODS.oats.name).getByRole('button').first().click();
  const dialog = page.getByRole('dialog', { name: `Edit ${FOODS.oats.name}` });
  const newTag = dialog.getByRole('combobox', { name: 'Add a tag' });
  await newTag.fill('Cereal');
  await newTag.press('Enter');
  await expect(dialog.getByRole('button', { name: 'Remove cereal' })).toBeVisible();
  await newTag.fill('meal prep'); // left in the input: Save adds it
  const saved = waitForApi(page, 'PUT /diet/foods/:id/tags');
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  await saved;
  await expect(dialog).toHaveCount(0);

  await page.reload();
  await row(page, FOODS.oats.name).getByRole('button').first().click();
  await expect(dialog.getByRole('button', { name: 'Remove meal prep' })).toBeVisible();
  await dialog.getByRole('button', { name: 'Remove cereal' }).click();
  const removed = waitForApi(page, 'PUT /diet/foods/:id/tags');
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  await removed;

  // The tag is now offered on another food, by searching for it.
  await expect(dialog).toHaveCount(0);
  await row(page, FOODS.rice.name).getByRole('button').first().click();
  const rice = page.getByRole('dialog', { name: `Edit ${FOODS.rice.name}` });
  await rice.getByRole('combobox', { name: 'Add a tag' }).fill('prep');
  await page.getByRole('option', { name: 'meal prep' }).click();
  await expect(rice.getByRole('button', { name: 'Remove meal prep' })).toBeVisible();
  await expect(rice.getByRole('combobox', { name: 'Add a tag' })).toHaveValue('');
  await page.keyboard.press('Escape');

  await openLog(page);
  await foodPicker(page).getByRole('combobox', { name: 'Search' }).fill('tag:"meal prep" ');
  await expect(foodPicker(page).getByRole('button', { name: new RegExp(`^${FOODS.oats.name}`) })).toContainText('meal prep');
  await expect(foodPicker(page).getByRole('button', { name: new RegExp(`^${FOODS.rice.name}`) })).toHaveCount(0);
});

test('a user sees only their own foods, marked Mine in the picker, and the admin never sees them', { tag: ['@diet'] }, async ({ page, context, api }) => {
  await createZoe(api);
  await context.clearCookies({ name: 'auth_token' });
  await signIn(page.request);

  await openMyFoods(page);
  await expect(page.getByText('No foods of your own yet')).toBeVisible();

  await page.getByRole('button', { name: 'New food' }).first().click();
  const dialog = page.getByRole('dialog', { name: 'New food' });
  await dialog.getByLabel('Food name').fill('Local Market Orange Juice');
  await dialog.getByLabel('Calories').fill('110');
  const created = page.waitForResponse((r) => r.url().endsWith('/api/diet/foods') && r.request().method() === 'POST' && r.ok());
  await dialog.getByRole('button', { name: 'Create' }).click();
  await created;

  await page.reload();
  const list = page.getByRole('main').getByRole('list');
  await expect(list.getByRole('listitem')).toHaveCount(1);
  await expect(row(page, 'Local Market Orange Juice')).toContainText('110 kcal');
  await expect(row(page, 'Local Market Orange Juice')).not.toContainText('Global');

  await openLog(page);
  await foodPicker(page).getByRole('combobox', { name: 'Search' }).fill('orange juice');
  await expect(foodPicker(page).getByRole('button', { name: /^Local Market Orange Juice/ })).toContainText('Mine');
  await foodPicker(page).getByRole('combobox', { name: 'Search' }).fill(FOODS.oats.name);
  await expect(foodPicker(page).getByRole('button', { name: new RegExp(`^${FOODS.oats.name}`) })).not.toContainText('Mine');

  const adminFoods = await api.get<{ foods: { name: string }[] }>('/diet/foods?q=orange');
  expect(adminFoods.foods.map((f) => f.name)).not.toContain('Local Market Orange Juice');
});
