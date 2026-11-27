export type Health = { status: string; database: string };

/** One line for the page: what the API's /health said. */
export function describe(h: Health): string {
  return h.status === 'ok' ? `ok (database ${h.database})` : `unhealthy (${h.status})`;
}
