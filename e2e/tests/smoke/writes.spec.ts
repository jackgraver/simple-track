import type { Page } from '@playwright/test';
import { expect, test } from '../../fixtures';

// B1: one minimal write per module, verified after a reload. The other modules' smoke writes are
// the @smoke tests in tests/<module>/. Phone only: these pages work the same on desktop.
// Each write waits for its own successful response (by URL suffix) before reloading, because
// optimistic rows show before the request is sent.
const saved = (page: Page, method: string, pathRe: RegExp) =>
  page.waitForResponse(
    (r) => r.request().method() === method && pathRe.test(new URL(r.url()).pathname) && r.ok(),
  );

test('gym: log steps', { tag: ['@phone-only', '@smoke', '@gym'] }, async ({ page, api }) => {
  await page.goto('/gym/steps');
  await page.getByLabel('Steps', { exact: true }).fill('8420');
  const done = saved(page, 'POST', /\/steps$/);
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await done;
  await page.reload(); // the form isn't prefilled, so check persistence through the API
  expect(JSON.stringify(await api.get('/tracking/steps'))).toContain('8420');
});

test('diet: log a custom water amount', { tag: ['@phone-only', '@smoke', '@diet'] }, async ({ page }) => {
  await page.goto('/diet');
  await page.getByRole('button', { name: 'Other' }).or(page.getByRole('button', { name: 'Log water' })).click();
  await page.getByLabel(/^Custom amount/).fill('12');
  const done = saved(page, 'POST', /\/water$/);
  await page.getByRole('button', { name: 'Log custom amount' }).click();
  await done;
  await page.reload();
  await page.getByRole('button', { name: /^Water entries for/ }).click();
  await expect(page.getByRole('dialog')).toContainText('12');
});
