import { expect, feedbackGone, test, waitForApi } from '../../fixtures';

// B4 Finances. There is no "edit transaction" in the product (only add and delete), so the
// edit-shaped paths are: record a balance over an existing day, and edit the account.

test.describe('finances', { tag: ['@finances'] }, () => {
  test('add an account, then rename it: both persist', { tag: ['@smoke'] }, async ({ page }) => {
    await page.goto('/finances');
    await page.getByRole('button', { name: 'Add your first account' }).click();
    const dialog = page.getByRole('dialog');
    await dialog.getByLabel('Name').fill('Rainy day');
    await dialog.getByRole('textbox', { name: /balance/i }).fill('250');
    let saved = waitForApi(page, 'POST /money/accounts');
    await dialog.getByRole('button', { name: 'Add account' }).click();
    await saved;
    await expect(page).toHaveURL(/\/finances\/accounts\/\d+$/); // the app opens the new account
    await page.reload();
    await expect(page.getByText('$250.00').first()).toBeVisible();

    await page.getByRole('navigation', { name: 'Page actions' }).getByRole('button', { name: 'Edit' }).click();
    await dialog.getByLabel('Name').fill('New name');
    saved = waitForApi(page, 'PUT /money/accounts/:id');
    await dialog.getByRole('button', { name: 'Save' }).click();
    await saved;
    await page.goto('/finances');
    await expect(page.getByRole('link', { name: /New name/ })).toContainText('$250.00');
    await expect(page.getByRole('link', { name: /Rainy day/ })).toHaveCount(0);
  });

  // The deposit and the new balance are written in one request, so if the balance write fails the
  // deposit is rolled back too and a retry cannot double-count it.
  test('deposit that updates the balance: a failure saves nothing, trying again saves it once; deleting it keeps the balance', async ({ page, api, e2e, db }) => {
    const acct = await api.createAccount({ name: 'Savings', opening_balance: 100 });
    const deposits = async () =>
      (await db.query(`SELECT count(*)::int AS n FROM investment_deposits WHERE account_id = $1 AND deleted_at IS NULL`, [acct.ID])).rows[0].n;
    await e2e.fault({ table: 'account_balances', op: 'create', times: 1 });
    await page.goto(`/finances/accounts/${acct.ID}`);
    await expect(page.getByText('$100.00').first()).toBeVisible();

    await page.getByRole('textbox', { name: 'Amount' }).fill('40');
    await page.getByRole('textbox', { name: 'Note' }).fill('Birthday');
    await page.getByRole('button', { name: 'Add deposit' }).click();
    await expect(page.getByText('Failed to add transaction', { exact: true })).toBeVisible();
    expect(await deposits()).toBe(0);
    await feedbackGone(page);

    const saved = waitForApi(page, 'POST /money/accounts/:id/transactions');
    await page.getByRole('button', { name: 'Add deposit' }).click(); // the form kept what was typed
    await saved;
    await expect(page.getByText('$140.00').first()).toBeVisible();
    await page.reload();
    const row = page.getByRole('listitem').filter({ hasText: 'Birthday' });
    await expect(row).toBeVisible();
    await expect(page.getByText('$140.00').first()).toBeVisible();
    expect(await deposits()).toBe(1);

    const gone = waitForApi(page, 'DELETE /money/accounts/:id/transactions/:tid');
    await page.getByRole('button', { name: 'Delete transaction' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click();
    await gone;
    await page.reload();
    await expect(page.getByText('No deposits or withdrawals recorded')).toBeVisible();
    await expect(page.getByText('$140.00').first()).toBeVisible();
  });
});
