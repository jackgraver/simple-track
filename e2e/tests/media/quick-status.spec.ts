import { expect, test, waitForApi } from '../../fixtures';

// The status control on /media/:id saves each change at once, one after another.

const UPDATE = 'PATCH /media/:id';

test.describe('media: quick status', { tag: ['@media'] }, () => {
  for (const [name, saved, end] of [
    ['both fail: back to the saved status', false, 'Want to'],
    ['only the second fails: back to the first', true, 'In progress'],
  ] as const) {
    test(`two quick changes, ${name}`, async ({ page, api, e2e, isMobile }) => {
      const { item } = await api.post<{ item: { ID: number } }>('/media', { type: 'book', title: 'Dune', status: 'planned' });
      await page.goto(`/media/${item.ID}`);
      const select = page.getByLabel('Status', { exact: true }).and(page.locator('select'));
      const option = (label: string) => page.getByRole('button', { name: label, exact: true });
      const pick = (label: string) => (isMobile ? select.selectOption({ label }) : option(label).click());
      const expectStatus = (label: string) =>
        isMobile ? expect(select.locator('option:checked')).toHaveText(label) : expect(option(label)).toHaveAttribute('data-state', 'on');
      await expectStatus('Want to');

      const first = await e2e.hold(UPDATE);
      const second = await e2e.hold(UPDATE);
      await pick('In progress');
      await pick('Completed');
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
