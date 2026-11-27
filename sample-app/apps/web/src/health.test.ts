import { expect, it, describe as suite } from 'vitest';
import { describe } from './health';

suite('describe', () => {
  it('reports a healthy API with its database', () => {
    expect(describe({ status: 'ok', database: 'up' })).toBe('ok (database up)');
  });
  it('reports an unhealthy API', () => {
    expect(describe({ status: 'degraded', database: 'down' })).toBe('unhealthy (degraded)');
  });
});
