import { describe, type Health } from './health';

const el = document.querySelector<HTMLSpanElement>('[data-testid="api-status"]');

fetch('/health')
  .then((r) => r.json() as Promise<Health>)
  .then((h) => {
    if (el) el.textContent = describe(h);
  })
  .catch(() => {
    if (el) el.textContent = 'unreachable';
  });
