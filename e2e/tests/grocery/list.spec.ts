import { expect, test, waitForApi } from '../../fixtures';

// /grocery works the same on desktop, so these run on a phone only. Add-failure modes live in
// tests/examples/failure-modes.spec.ts (A8), ticking off in tests/optimistic, Paste list in
// shared-list.spec.ts.

test.describe('grocery list', { tag: ['@phone-only', '@grocery'] }, () => {
  // Ghost text is a suggestion, not a default: Enter adds what was typed, and the ghost is taken
  // only by tapping it (or Tab / ArrowRight on desktop).
  test('from an empty list: Enter adds what was typed, a tap adds the suggestion; both persist', { tag: ['@smoke'] }, async ({ page, api, db }) => {
    // Suggestions come from completed items.
    const saved = await api.createGroceryItem('Rice Krispies');
    await db.query('UPDATE grocery_items SET completed_at = now() WHERE id = $1', [saved.ID]);
    await page.goto('/grocery');
    const input = page.getByRole('textbox', { name: 'Add grocery item' });
    const row = (name: string) => page.getByRole('checkbox', { name: `Complete ${name}`, exact: true });
    await expect(input).toBeVisible();
    await expect(page.getByRole('checkbox')).toHaveCount(0);

    await input.fill('Rice');
    await expect(page.getByText('Krispies', { exact: true })).toBeVisible();
    let added = waitForApi(page, 'POST /tracking/grocery/items');
    await input.press('Enter');
    await added;
    await expect(row('Rice')).toBeVisible();

    await input.fill('Rice K');
    await expect(page.getByText('rispies', { exact: true })).toBeVisible();
    added = waitForApi(page, 'POST /tracking/grocery/items');
    await input.click();
    await added;
    await expect(row('Rice Krispies')).toBeVisible();
    await expect(input).toHaveValue('');
    await expect(input).toBeFocused(); // ready for the next item, keyboard still up

    await page.reload();
    await expect(row('Rice')).toBeVisible();
    await expect(row('Rice Krispies')).toBeVisible();
    await expect(page.getByRole('checkbox')).toHaveCount(2);
  });
});
