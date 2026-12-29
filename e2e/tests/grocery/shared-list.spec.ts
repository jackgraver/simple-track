import type { Page } from '@playwright/test';
import { expect, test, waitForApi, type User } from '../../fixtures';
import type { Api } from '../../fixtures/api';

// A grocery list shared between accounts: the dev user (`page`, `api`) and people from `users`.
// Inviting, cancelling and leaving have their UI on the sharing settings page, so they're arranged
// through the API here; joining and declining go through the banner on /grocery.

const row = (page: Page, name: string) =>
  page.getByRole('listitem').filter({ has: page.getByRole('checkbox', { name: `Complete ${name}` }) });
const addedBy = (page: Page, name: string, by: string) => expect(row(page, name)).toContainText(new RegExp(`Added by\\s*${by}$`));
const ownItem = (page: Page, name: string) => expect(row(page, name)).not.toContainText('Added by');
const sharedWith = (page: Page) => page.getByRole('link', { name: /^Shared with / });
const invite = (page: Page, from: string) => page.getByRole('region', { name: `Grocery list invite from ${from}` });

/** `members[0]` invites each of the others, who accept: one list for all of them. */
async function shareList(...members: Api[]) {
  const [first, ...rest] = members;
  for (const m of rest) {
    const listId = await first.inviteToGrocery(await m.myId());
    await m.acceptGroceryInvite(listId);
  }
}

async function openGrocery(page: Page, ...items: string[]) {
  await page.goto('/grocery');
  for (const name of items) await expect(row(page, name)).toBeVisible();
}

test.describe('shared grocery list', { tag: ['@grocery', '@sharing'] }, () => {
  let bob: User;

  test.beforeEach(async ({ users }) => {
    bob = await users.create('bob');
  });

  test('join from the banner: both see one list, with who added each item', async ({ page, api }) => {
    await api.createGroceryItem('Milk');
    await bob.api.createGroceryItem('Bread');
    await api.inviteToGrocery(bob.id);

    await openGrocery(bob.page, 'Bread');
    const banner = invite(bob.page, 'dev');
    await expect(banner).toContainText('dev invited you to share a grocery list');
    await expect(banner).toContainText('With dev.');
    // A pending invite shows nothing of the inviter's list.
    await expect(row(bob.page, 'Milk')).toHaveCount(0);

    const joined = waitForApi(bob.page, 'POST /sharing/grocery/invites/:list_id/accept');
    await banner.getByRole('button', { name: 'Join' }).click();
    await joined;
    await expect(banner).toBeHidden();
    await addedBy(bob.page, 'Milk', 'dev');
    await ownItem(bob.page, 'Bread');
    await expect(sharedWith(bob.page)).toHaveText('Shared with dev');

    await bob.page.reload();
    await addedBy(bob.page, 'Milk', 'dev');
    await ownItem(bob.page, 'Bread');

    await openGrocery(page, 'Milk', 'Bread');
    await ownItem(page, 'Milk');
    await addedBy(page, 'Bread', 'bob');
    await expect(sharedWith(page)).toHaveText('Shared with bob');
    await expect(page.getByRole('checkbox', { name: /^Complete / })).toHaveCount(2);
  });

  test('a member can invite on: A invites B, B invites C, and all three share one list', async ({ page, api, users }) => {
    const carol = await users.create('carol');
    await api.createGroceryItem('Milk');
    await bob.api.createGroceryItem('Bread');
    await carol.api.createGroceryItem('Apples');
    await shareList(api, bob.api);
    await bob.api.inviteToGrocery(carol.id);

    await openGrocery(carol.page, 'Apples');
    const banner = invite(carol.page, 'bob');
    await expect(banner).toContainText('With dev, bob.');
    const joined = waitForApi(carol.page, 'POST /sharing/grocery/invites/:list_id/accept');
    await banner.getByRole('button', { name: 'Join' }).click();
    await joined;
    await addedBy(carol.page, 'Milk', 'dev');
    await addedBy(carol.page, 'Bread', 'bob');
    await ownItem(carol.page, 'Apples');
    await expect(sharedWith(carol.page)).toHaveText('Shared with dev, bob');

    await openGrocery(page, 'Milk', 'Bread', 'Apples');
    await addedBy(page, 'Apples', 'carol');
    await expect(sharedWith(page)).toHaveText('Shared with bob, carol');

    await openGrocery(bob.page, 'Milk', 'Bread', 'Apples');
    await addedBy(bob.page, 'Apples', 'carol');
  });

  test("a member ticks off another's item; it is gone for both", async ({ page, api, db }) => {
    await shareList(api, bob.api);
    const eggs = await bob.api.createGroceryItem('Eggs');
    await api.createGroceryItem('Milk');

    await openGrocery(page, 'Eggs', 'Milk');
    const done = waitForApi(page, 'PATCH /tracking/grocery/items/:id/complete');
    await page.getByRole('checkbox', { name: 'Complete Eggs' }).check();
    await done;
    await expect(row(page, 'Eggs')).toHaveCount(0);

    await openGrocery(bob.page, 'Milk');
    await expect(row(bob.page, 'Eggs')).toHaveCount(0);
    // Still bob's item: ticking it off doesn't move it to the one who ticked.
    const { rows } = await db.query('SELECT user_id, completed_at FROM grocery_items WHERE id = $1', [eggs.ID]);
    expect(Number(rows[0].user_id)).toBe(bob.id);
    expect(rows[0].completed_at).not.toBeNull();
  });

  test("adding a name another member already listed moves their item instead of adding a second", async ({ page, api }) => {
    await shareList(api, bob.api);
    await api.createGroceryItem('Milk');
    await api.createGroceryItem('Eggs');

    await openGrocery(bob.page, 'Milk', 'Eggs');
    const moved = waitForApi(bob.page, 'PATCH /tracking/grocery/items/:id/move-to-bottom');
    const input = bob.page.getByRole('textbox', { name: 'Add grocery item' });
    await input.fill('milk');
    await input.press('Enter');
    await moved;

    await page.goto('/grocery');
    await expect(page.getByRole('checkbox', { name: /^Complete / })).toHaveCount(2);
    await expect(page.getByRole('listitem').filter({ has: page.getByRole('checkbox') })).toHaveText([/Eggs/, /Milk/]);
    await ownItem(page, 'Milk');
  });

  test("a member deletes another's item; it is gone for its adder", async ({ page, api, db }) => {
    await shareList(api, bob.api);
    const milk = await api.createGroceryItem('Milk');
    await api.createGroceryItem('Eggs');

    // The page has no delete control (tests/grocery/list.spec.ts), so bob deletes through the API.
    await bob.api.deleteGroceryItem(milk.ID);
    await openGrocery(page, 'Eggs');
    await expect(row(page, 'Milk')).toHaveCount(0);
    const { rows } = await db.query('SELECT deleted_at FROM grocery_items WHERE id = $1', [milk.ID]);
    expect(rows[0].deleted_at).not.toBeNull();
  });

  test('Paste list: names on the list from another member count as already on it', async ({ page, api }) => {
    await shareList(api, bob.api);
    await api.createGroceryItem('Milk');

    await openGrocery(bob.page, 'Milk');
    await bob.page.getByRole('button', { name: 'Paste list' }).click();
    const dialog = bob.page.getByRole('dialog', { name: 'Add from List' });
    await dialog.getByRole('textbox', { name: 'List to add' }).fill('- milk\n- Bread');
    await dialog.getByRole('button', { name: 'Review' }).click();
    await expect(dialog.getByText('Already on your list')).toBeVisible();
    await expect(dialog.getByRole('checkbox', { name: /^Include milk$/i })).not.toBeChecked();
    const saved = waitForApi(bob.page, 'POST /tracking/grocery/items/bulk');
    await dialog.getByRole('button', { name: 'Add 1 item' }).click();
    await saved;

    await openGrocery(page, 'Milk', 'Bread');
    await addedBy(page, 'Bread', 'bob');
    await expect(page.getByRole('checkbox', { name: /^Complete / })).toHaveCount(2);
  });

  test('decline from the banner: the invite is gone and the lists stay apart', async ({ page, api }) => {
    await api.createGroceryItem('Milk');
    await bob.api.createGroceryItem('Bread');
    await api.inviteToGrocery(bob.id);

    await openGrocery(bob.page, 'Bread');
    const declined = waitForApi(bob.page, 'DELETE /sharing/grocery/invites/:list_id');
    await invite(bob.page, 'dev').getByRole('button', { name: 'Decline' }).click();
    await declined;
    await expect(invite(bob.page, 'dev')).toBeHidden();

    await bob.page.reload();
    await expect(row(bob.page, 'Bread')).toBeVisible();
    await expect(invite(bob.page, 'dev')).toHaveCount(0);
    await expect(row(bob.page, 'Milk')).toHaveCount(0);
    // dev's list had only bob's invite keeping it alive.
    expect((await api.groceryMembership()).list).toBeNull();

    await openGrocery(page, 'Milk');
    await expect(row(page, 'Bread')).toHaveCount(0);
    await expect(sharedWith(page)).toHaveCount(0);
  });

  test('a cancelled invite disappears from the invitee\'s page', async ({ api }) => {
    await api.inviteToGrocery(bob.id);
    await bob.page.goto('/grocery');
    await expect(invite(bob.page, 'dev')).toBeVisible();

    await api.delete(`/sharing/grocery/members/${bob.id}`);
    await bob.page.reload();
    await expect(bob.page.getByRole('textbox', { name: 'Add grocery item' })).toBeVisible();
    await expect(invite(bob.page, 'dev')).toHaveCount(0);
  });

  test('leaving takes the leaver\'s items; the last one left has their own list again', async ({ page, api, users }) => {
    const carol = await users.create('carol');
    await shareList(api, bob.api, carol.api);
    await api.createGroceryItem('Milk');
    await bob.api.createGroceryItem('Bread');
    await carol.api.createGroceryItem('Apples');

    await openGrocery(page, 'Milk', 'Bread', 'Apples');
    await bob.api.post('/sharing/grocery/leave');
    await page.reload();
    await expect(row(page, 'Apples')).toBeVisible();
    await expect(row(page, 'Bread')).toHaveCount(0);
    await expect(sharedWith(page)).toHaveText('Shared with carol');

    await openGrocery(bob.page, 'Bread');
    await expect(row(bob.page, 'Milk')).toHaveCount(0);
    await expect(row(bob.page, 'Apples')).toHaveCount(0);
    await expect(sharedWith(bob.page)).toHaveCount(0);

    await carol.api.post('/sharing/grocery/leave');
    await page.reload();
    await expect(row(page, 'Milk')).toBeVisible();
    await expect(row(page, 'Apples')).toHaveCount(0);
    await expect(sharedWith(page)).toHaveCount(0);
    expect((await api.groceryMembership()).list).toBeNull();
  });
});
