import { defineConfig, devices } from '@playwright/test';

// Runs against the docker stack `make e2e` brings up (web on :3060).
// Sharding comes from the CLI (`make e2e SHARD=1/2` → --shard=1/2).
export default defineConfig({
  testDir: './e2e',
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['html', { open: 'never' }], ['github']] : 'list',
  use: { baseURL: 'http://localhost:3060', trace: 'retain-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
});
