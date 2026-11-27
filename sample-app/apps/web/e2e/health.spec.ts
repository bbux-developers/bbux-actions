import { expect, test } from '@playwright/test';

test('/health answers through the web proxy', async ({ request }) => {
  const res = await request.get('/health');
  expect(res.status()).toBe(200);
  expect(await res.json()).toEqual({ status: 'ok', database: 'up' });
});
