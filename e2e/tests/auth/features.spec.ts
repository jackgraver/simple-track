import { expect, test } from '../../fixtures';

// Feature toggles: the admin switches a feature off for one user, and that user can neither see
// nor use it (the API refuses it too). The seeded dev user is the admin.
test('admin switches finances off for a user -> hidden and refused for them', { tag: ['@auth'] }, async ({ page, context, api, db, isMobile }) => {
  const created = await api.post<{ link: { path: string } }>('/admin/users', { username: 'ava' });
  const token = created.link.path.split('/setup/')[1];
  await api.post('/auth/setup', { token, password: 'ava-password-1' });

  await page.goto('/settings/users');
  const row = page.getByRole('listitem').filter({ has: page.getByRole('button', { name: 'Actions for ava' }) });
  await row.getByRole('button', { name: 'Actions for ava' }).click();
  await page.getByRole('menuitem', { name: 'Features' }).click();
  const dialog = page.getByRole('dialog', { name: 'Features for ava' });
  const saved = page.waitForResponse((r) => r.url().includes('/features/finances') && r.ok());
  await dialog.getByRole('group', { name: 'Finances for ava' }).getByText('Off', { exact: true }).click();
  await saved;
  await expect(dialog.getByText('Off for this user (default is on)')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(row).toContainText('Off: Finances');

  // Only the difference from the default is stored.
  const { rows } = await db.query(`SELECT feature_overrides FROM users WHERE username = 'ava'`);
  expect(rows[0].feature_overrides).toEqual({ finances: false });

  // Ava signs in.
  await context.clearCookies({ name: 'auth_token' });
  const login = await page.request.post('/api/auth/login', { data: { username: 'ava', password: 'ava-password-1' } });
  expect(login.ok()).toBe(true);
  expect((await login.json()).features).not.toContain('finances');

  await page.goto('/finances');
  await expect(page).toHaveURL(/\/gym/);
  if (isMobile) await page.getByRole('button', { name: 'Open menu' }).click();
  const nav = page.getByRole('navigation', { name: 'Main' }).first();
  await expect(nav).toContainText('Grocery List');
  await expect(nav).not.toContainText('Contribution Room');

  const refused = await page.request.get('/api/money/accounts');
  expect(refused.status()).toBe(403);
  expect((await refused.json()).code).toBe('feature_disabled');
});
