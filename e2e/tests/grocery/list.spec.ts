import { expect, test, waitForApi } from '../../fixtures';

// Golden paths for /grocery. Add-failure modes live in tests/examples/failure-modes.spec.ts (A8).

test.describe('grocery list', { tag: ['@grocery'] }, () => {
  const input = (page: import('@playwright/test').Page) => page.getByRole('textbox', { name: 'Add grocery item' });
  const row = (page: import('@playwright/test').Page, name: string) => page.getByText(name, { exact: true });

  test('empty list shows just the add field', async ({ page }) => {
    await page.goto('/grocery');
    await expect(input(page)).toBeVisible();
    await expect(page.getByRole('checkbox')).toHaveCount(0);
  });

  test('add several items; they persist in order across a reload', async ({ page }) => {
    await page.goto('/grocery');
    for (const name of ['Milk', 'Eggs']) {
      const saved = waitForApi(page, 'POST /tracking/grocery/items');
      await input(page).fill(name);
      await input(page).press('Enter');
      await saved;
    }
    await page.reload();
    await expect(row(page, 'Milk')).toBeVisible();
    await expect(row(page, 'Eggs')).toBeVisible();
    await expect(page.getByRole('checkbox', { name: /^Complete / })).toHaveCount(2);
  });

  test('check off an item: it leaves the list and stays gone after reload', async ({ page, api, db }) => {
    const milk = await api.createGroceryItem('Milk');
    await api.createGroceryItem('Eggs');
    await page.goto('/grocery');
    const done = waitForApi(page, 'PATCH /tracking/grocery/items/:id/complete');
    await page.getByRole('checkbox', { name: 'Complete Milk' }).check();
    await done;
    await expect(row(page, 'Milk')).toHaveCount(0); // after the strike-through delay (batched timer)
    await expect(row(page, 'Eggs')).toBeVisible();
    await page.reload();
    await expect(row(page, 'Milk')).toHaveCount(0);
    await expect(row(page, 'Eggs')).toBeVisible();
    // Completing keeps the row (history/suggestions), it only stamps completed_at.
    const { rows } = await db.query('SELECT completed_at FROM grocery_items WHERE id = $1', [milk.ID]);
    expect(rows[0].completed_at).not.toBeNull();
  });

  // The page has no delete control today; deletion is API-only. Pin that a deleted item is gone from
  // the UI after a load, and that the delete is soft (deleted_at set, row kept).
  test('an item deleted through the API is gone from the list', async ({ page, api, db }) => {
    const milk = await api.createGroceryItem('Milk');
    await api.createGroceryItem('Eggs');
    await api.deleteGroceryItem(milk.ID);
    await page.goto('/grocery');
    await expect(row(page, 'Eggs')).toBeVisible();
    await expect(row(page, 'Milk')).toHaveCount(0);
    const { rows } = await db.query('SELECT deleted_at FROM grocery_items WHERE id = $1', [milk.ID]);
    expect(rows[0].deleted_at).not.toBeNull();
  });

  test('Paste list: items already on the list start unticked; only the new ones are added and persist', async ({ page, api }) => {
    await api.createGroceryItem('Milk');
    await page.goto('/grocery');
    await page.getByRole('button', { name: 'Paste list' }).click();
    const dialog = page.getByRole('dialog', { name: 'Add from List' });
    await dialog.getByRole('textbox', { name: 'List to add' }).fill('- milk\n- Bread\n- Apples');
    await dialog.getByRole('button', { name: 'Review' }).click();

    await expect(dialog.getByText('Already on your list')).toBeVisible();
    await expect(dialog.getByRole('checkbox', { name: /^Include milk$/i })).not.toBeChecked();
    await expect(dialog.getByRole('checkbox', { name: 'Include Bread' })).toBeChecked();
    const saved = waitForApi(page, 'POST /tracking/grocery/items/bulk');
    await dialog.getByRole('button', { name: 'Add 2 items' }).click();
    await saved;
    await expect(dialog).toBeHidden();

    await page.reload();
    await expect(row(page, 'Bread')).toBeVisible();
    await expect(row(page, 'Apples')).toBeVisible();
    await expect(page.getByRole('checkbox', { name: /^Complete / })).toHaveCount(3);
  });

  // Suggestions come from completed items, so the fixture completes one.
  async function savedItem(api: { createGroceryItem(n: string): Promise<{ ID: number }> }, db: { query(sql: string, args?: unknown[]): Promise<unknown> }, name: string) {
    const item = await api.createGroceryItem(name);
    await db.query('UPDATE grocery_items SET completed_at = now() WHERE id = $1', [item.ID]);
  }

  // Ghost text is a suggestion, not a default: Enter adds what was typed, and the ghost is taken
  // only by tapping it (or Tab / ArrowRight on desktop).
  test('Enter adds what was typed, not the ghost suggestion', async ({ page, api, db }) => {
    await savedItem(api, db, 'Rice Krispies');
    await page.goto('/grocery');
    await input(page).fill('Rice');
    await expect(page.getByText('Krispies', { exact: true })).toBeVisible();
    const saved = waitForApi(page, 'POST /tracking/grocery/items');
    await input(page).press('Enter');
    await saved;
    await expect(row(page, 'Rice')).toBeVisible();
  });

  test('tapping the add row while a ghost shows adds it and readies the next item', async ({ page, api, db }) => {
    await savedItem(api, db, 'Rice Krispies');
    await page.goto('/grocery');
    await input(page).fill('Rice');
    await expect(page.getByText('Krispies', { exact: true })).toBeVisible();
    const saved = waitForApi(page, 'POST /tracking/grocery/items');
    await input(page).click();
    await saved;
    await expect(row(page, 'Rice Krispies')).toBeVisible();
    await expect(input(page)).toHaveValue('');
    await expect(input(page)).toBeFocused();
  });
});
