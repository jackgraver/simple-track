import { expect, test, waitForApi } from '../../fixtures';

// The status control on /media/:id saves each change at once, one after another. Phone only: a
// select there and buttons on desktop, on the same model.

const UPDATE = 'PATCH /media/:id';

test('two quick status changes: a failed one goes back to what was saved', { tag: ['@phone-only', '@media'] }, async ({ page, api, e2e }) => {
  const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title: 'Dune', status: 'planned' });
  await page.goto(`/media/${item.ID}`);
  const select = page.getByLabel('Status', { exact: true }).and(page.locator('select'));
  const expectStatus = (label: string) => expect(select.locator('option:checked')).toHaveText(label);
  await expectStatus('Want to');

  for (const [name, saved, end] of [
    ['both fail: back to the saved status', false, 'Want to'],
    ['only the second fails: back to the first', true, 'In progress'],
  ] as const) {
    await test.step(name, async () => {
      const first = await e2e.hold(UPDATE);
      const second = await e2e.hold(UPDATE);
      await select.selectOption({ label: 'In progress' });
      await select.selectOption({ label: 'Completed' });
      await first.arrived();
      await expectStatus('Completed');
      const refetched = waitForApi(page, 'GET /media/:id');
      await (saved ? first.release() : first.fail({ table: 'user_media', op: 'update' }));
      await second.arrived();
      await second.fail({ table: 'user_media', op: 'update' });
      await expectStatus(end);
      await refetched;

      await page.reload();
      await expectStatus(end);
    });
  }
});
