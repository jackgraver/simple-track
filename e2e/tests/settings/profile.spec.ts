import { expect, expectAnnounced, test, waitForApi } from '../../fixtures';

// The page works the same on desktop.
test.describe('settings: body profile', { tag: ['@phone-only', '@settings'] }, () => {
  test('save age, height and sex: persists after reload, the activity level set on targets stays', { tag: ['@smoke'] }, async ({ page, api }) => {
    await api.saveProfile({ height_in: 70, age: 30, sex: 'male', activity_level: 'very_active' });
    await page.goto('/settings/profile');
    await expect(page.getByLabel('Age')).toHaveValue('30');

    await page.getByLabel('Age').fill('41');
    await page.getByLabel('Height (ft)').fill('5');
    await page.getByLabel('Height (in)').fill('6');
    await page.getByRole('group', { name: 'Sex' }).getByRole('button', { name: 'Female' }).click();
    const saved = waitForApi(page, 'PUT /tracking/profile');
    await page.getByRole('button', { name: 'Save profile' }).click();
    await saved;
    await expect(page.getByRole('button', { name: 'Profile saved' })).toBeVisible();
    await expectAnnounced(page, 'Profile saved');

    await page.reload();
    await expect(page.getByLabel('Age')).toHaveValue('41');
    await expect(page.getByLabel('Height (ft)')).toHaveValue('5');
    await expect(page.getByLabel('Height (in)')).toHaveValue('6');
    await expect(page.getByRole('group', { name: 'Sex' }).getByRole('button', { name: 'Female' })).toHaveAttribute('aria-pressed', 'true');
    expect(await api.profile()).toMatchObject({ height_in: 66, age: 41, sex: 'female', activity_level: 'very_active' });
  });
});
