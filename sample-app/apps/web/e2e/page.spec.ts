import { expect, test } from '@playwright/test';

test('page shows the API is healthy with its database', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'sample-app' })).toBeVisible();
  await expect(page.getByTestId('api-status')).toHaveText('ok (database up)');
});
