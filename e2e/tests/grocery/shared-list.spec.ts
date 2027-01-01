import type { Page } from '@playwright/test';
import { expect, test, waitForApi, type User } from '../../fixtures';
import type { Api } from '../../fixtures/api';

// A grocery list shared between accounts: the dev user (`page`, `api`) and people from `users`.
// Who sees, moves, deletes and keeps what (cancelling and leaving included) is tested in Go:
// core/diet/grocery/grocery_pg_test.go and core/share/share_pg_test.go. The pages work the same on
// desktop, so these run on a phone only.

const row = (page: Page, name: string) =>
  page.getByRole('listitem').filter({ has: page.getByRole('checkbox', { name: `Complete ${name}` }) });
const addedBy = (page: Page, name: string, by: string) => expect(row(page, name)).toContainText(new RegExp(`Added by\\s*${by}$`));
const ownItem = (page: Page, name: string) => expect(row(page, name)).not.toContainText('Added by');
const items = (page: Page) => page.getByRole('checkbox', { name: /^Complete / });
const sharedWith = (page: Page) => page.getByRole('link', { name: /^Shared with / });
const invite = (page: Page, from: string) => page.getByRole('region', { name: `Grocery list invite from ${from}` });

/** `first` invites `second`, who accepts. */
async function shareList(first: Api, second: Api) {
  await second.acceptGroceryInvite(await first.inviteToGrocery(await second.myId()));
}

async function openGrocery(page: Page, ...names: string[]) {
  await page.goto('/grocery');
  for (const name of names) await expect(row(page, name)).toBeVisible();
}

test.describe('shared grocery list', { tag: ['@phone-only', '@grocery', '@sharing'] }, () => {
  let bob: User;

  test.beforeEach(async ({ users }) => {
    bob = await users.create('bob');
  });

  test('a member invites a third person, who joins from the banner: one list for all, with who added what', async ({ page, api, users }) => {
    const carol = await users.create('carol');
    await api.createGroceryItem('Milk');
    await bob.api.createGroceryItem('Bread');
    await carol.api.createGroceryItem('Apples');
    await shareList(api, bob.api);

    await bob.page.goto('/settings/sharing');
    await bob.page.getByLabel('Person to invite').selectOption({ label: 'carol' });
    const invited = waitForApi(bob.page, 'POST /sharing/grocery/invites');
    await bob.page.getByRole('button', { name: 'Invite', exact: true }).click();
    await invited;
    await expect(bob.page.getByRole('listitem').filter({ hasText: 'carol' }).getByText('Invited', { exact: true })).toBeVisible();

    await openGrocery(carol.page, 'Apples');
    const banner = invite(carol.page, 'bob');
    await expect(banner).toContainText('bob invited you to share a grocery list');
    await expect(banner).toContainText('With dev, bob.');
    await expect(items(carol.page)).toHaveCount(1); // nothing of theirs shows before joining

    const joined = waitForApi(carol.page, 'POST /sharing/grocery/invites/:list_id/accept');
    await banner.getByRole('button', { name: 'Join' }).click();
    await joined;
    await expect(banner).toBeHidden();
    await addedBy(carol.page, 'Milk', 'dev');

    await carol.page.reload();
    await addedBy(carol.page, 'Milk', 'dev');
    await addedBy(carol.page, 'Bread', 'bob');
    await ownItem(carol.page, 'Apples');
    await expect(sharedWith(carol.page)).toHaveText('Shared with dev, bob');

    await openGrocery(page, 'Milk', 'Bread', 'Apples');
    await ownItem(page, 'Milk');
    await addedBy(page, 'Apples', 'carol');
    await expect(sharedWith(page)).toHaveText('Shared with bob, carol');
  });

  test("two members edit one list: no duplicates, and a ticked item is gone for both", async ({ page, api, db }) => {
    await shareList(api, bob.api);
    await api.createGroceryItem('Milk');
    const eggs = await api.createGroceryItem('Eggs');

    // Adding a name dev already listed moves dev's item instead of adding a second.
    await openGrocery(bob.page, 'Milk', 'Eggs');
    const moved = waitForApi(bob.page, 'PATCH /tracking/grocery/items/:id/move-to-bottom');
    const input = bob.page.getByRole('textbox', { name: 'Add grocery item' });
    await input.fill('milk');
    await input.press('Enter');
    await moved;
    await expect(bob.page.getByRole('listitem').filter({ has: bob.page.getByRole('checkbox') })).toHaveText([/Eggs/, /Milk/]);

    await bob.page.getByRole('button', { name: 'Paste list' }).click();
    const dialog = bob.page.getByRole('dialog', { name: 'Add from List' });
    await dialog.getByRole('textbox', { name: 'List to add' }).fill('- milk\n- Bread\n- Apples');
    await dialog.getByRole('button', { name: 'Review' }).click();
    await expect(dialog.getByText('Already on your list')).toBeVisible();
    await expect(dialog.getByRole('checkbox', { name: /^Include milk$/i })).not.toBeChecked();
    await expect(dialog.getByRole('checkbox', { name: 'Include Bread' })).toBeChecked();
    const saved = waitForApi(bob.page, 'POST /tracking/grocery/items/bulk');
    await dialog.getByRole('button', { name: 'Add 2 items' }).click();
    await saved;
    await expect(dialog).toBeHidden();

    const done = waitForApi(bob.page, 'PATCH /tracking/grocery/items/:id/complete');
    await bob.page.getByRole('checkbox', { name: 'Complete Eggs' }).check();
    await expect(bob.page.getByRole('checkbox', { name: 'Complete Eggs' })).toBeChecked();
    await bob.page.clock.runFor(2_000); // ticks are saved together, after a short delay
    await done;
    await expect(row(bob.page, 'Eggs')).toHaveCount(0);

    await openGrocery(page, 'Milk', 'Bread', 'Apples');
    await expect(items(page)).toHaveCount(3);
    await ownItem(page, 'Milk');
    await addedBy(page, 'Bread', 'bob');
    // Still dev's item: ticking it off doesn't move it to the one who ticked.
    const { rows } = await db.query('SELECT user_id::int, completed_at FROM grocery_items WHERE id = $1', [eggs.ID]);
    expect(rows[0].user_id).toBe(await api.myId());
    expect(rows[0].completed_at).not.toBeNull();
  });

  test("a member's changes show on another's open list by themselves", async ({ page, api }) => {
    await shareList(api, bob.api);
    await api.createGroceryItem('Milk');
    const connected = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/events');
    await openGrocery(page, 'Milk');
    await connected;

    const eggs = await bob.api.createGroceryItem('Eggs');
    await addedBy(page, 'Eggs', 'bob');
    await bob.api.deleteGroceryItem(eggs.ID);
    await expect(row(page, 'Eggs')).toHaveCount(0);
    await expect(row(page, 'Milk')).toBeVisible();
  });

  test('decline from the banner: the invite is gone and the lists stay apart', async ({ api }) => {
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
    await expect(items(bob.page)).toHaveCount(1);
    // dev's list had only bob's invite keeping it alive.
    expect((await api.groceryMembership()).list).toBeNull();
  });
});
