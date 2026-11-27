import { defineConfig } from 'vitest/config';

// The dev server proxies /health to the API (the compose `api` service in the
// stack, or the host API on :8160 when run with `make dev-web`).
export default defineConfig({
  server: {
    host: '0.0.0.0',
    proxy: { '/health': process.env.API_URL ?? 'http://localhost:8160' },
  },
  // Unit tests only; e2e/ belongs to Playwright.
  test: { include: ['src/**/*.test.ts'] },
});
