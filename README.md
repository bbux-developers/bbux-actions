# bbux-actions

Shared GitHub Actions for every bbux app repo (bbux, tcms-codes, tcms-website,
tcms-sop, bbux-portfolio). Each repo's own workflows are a few lines that call
these. Every job runs **make targets only**, so CI and a laptop can't disagree.

The standard these implement is `cms-design/21-gold-standard.md` in bbux
(§ Must: CI, § Must: Makefile).

| Workflow | Status | Does |
|---|---|---|
| `.github/workflows/checks.yml` | ready (`v1`) | lint, typecheck, unit tests, API integration tests, sharded Playwright e2e |
| `release.yml`, `build-image`, `release-static`, `teardown` | not yet (phase S3) | build + push the image, release to staging |
| `.github/workflows/self-test.yml` | this repo's CI | actionlint, then `checks.yml` run for real against `sample-app/` (full, and once with `database: false, integration: run`) |

## Use it

```yaml
# .github/workflows/ci.yml
name: ci
on: { pull_request: {}, push: { branches: [main] } }
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: true
jobs:
  checks:
    uses: bbux-developers/bbux-actions/.github/workflows/checks.yml@v1
    # with:            # only what differs from the defaults
    #   e2e-shards: 4
```

Static site (no API, no database):

```yaml
    with: { api: false, database: false }
```

API with integration tests but no database (they still run):

```yaml
    with: { database: false, integration: run }
```

`integration` is a word (`auto` / `run` / `skip`), not a boolean, because a
boolean input can't default to another input. Any other value fails the job
rather than silently skipping the tests.

Require the **`checks / All checks`** status in branch protection: it is one
stable job that passes only when every applicable check passed (skipped jobs
count as passed).

## `checks.yml`

| Job | Runs | When |
|---|---|---|
| Lint | `make install-web` (if web), `make lint` | `api` or `web` |
| Typecheck | `make install-web`, `make typecheck` | `web` |
| Test (api) | `make test-api` | `api` |
| Test (web) | `make install-web`, `make test-web` | `web` |
| Test (api integration) | `make test-api-integration` | `api` and `integration` (`auto` = `database`) |
| E2E (shard i/n) | `make install-web`, `make e2e-install`, `make e2e SHARD=i/n` | `e2e`; after Lint + Typecheck pass |
| All checks | aggregates the above | always |

`make test` is `test-api` + `test-web`; CI runs the two halves as parallel jobs.

### Inputs

| Input | Type | Default | Meaning |
|---|---|---|---|
| `api` | bool | `true` | Repo has a Go API |
| `web` | bool | `true` | Repo has a pnpm web app |
| `database` | bool | `true` | Repo has a database; the default for `integration` |
| `integration` | string | `auto` | Run `make test-api-integration`: `auto` follows `database` (so existing callers are unchanged), `run` always runs it (integration tests that need no database), `skip` never does |
| `e2e` | bool | `true` | Run `make e2e` |
| `e2e-shards` | number | `1` | Parallel e2e shards |
| `working-directory` | string | `.` | Where the root Makefile is |
| `go-version-file` | string | `go.mod` | Go version source (relative to `working-directory`) |
| `web-dir` | string | `apps/web` | Web app dir, holds the `packageManager` pin |
| `node-version` | string | `22` | Node.js version |
| `playwright-report-paths` | string (lines) | `playwright-report`, `test-results` | Uploaded (relative to `web-dir`) when a shard fails |

### Toolchain setup

- **Go** from `go-version-file` (`actions/setup-go`, module + build cache keyed on `go.sum`).
- **Node** `node-version`, then **pnpm through corepack** at the exact version in
  `<web-dir>/package.json` `packageManager`. The Lint job fails if that field is
  missing, is not pnpm, or is `pnpm@latest`. pnpm store cached on `pnpm-lock.yaml`.
- Playwright browsers cached on `pnpm-lock.yaml`.
- Runners are `ubuntu-24.04` with docker, so targets may use `docker` / `docker compose`.

## The make-target contract

A calling repo's root Makefile (in `working-directory`) must provide these, with
this behaviour. All are standard gold-standard targets.

| Target | Needed when | Must |
|---|---|---|
| `install-web` | `web` | Install web deps with pnpm. `pnpm install` is enough: pnpm uses the frozen lockfile when `CI=true`. |
| `lint` | always | Lint everything (`lint-api` + `lint-web`), non-zero on any finding. Lint needs only Go and/or Node + installed web deps. |
| `typecheck` | `web` | Typecheck the web app (and the e2e specs if they have their own tsconfig). |
| `test-api` | `api` | Go unit tests; no database. Integration tests must **skip** here (e.g. when `TEST_DATABASE_URL` is unset). |
| `test-web` | `web` | Web unit tests (vitest). |
| `test-api-integration` | `api` + `integration` (`auto` = `database`) | Start its **own** throwaway Postgres (docker, `postgres:16-alpine`), run the full Go suite against it, remove it. Use a random or repo-unique host port so it never clashes with the dev stack. |
| `e2e-install` | `e2e` | Install the Playwright browser **with OS deps**: `pnpm exec playwright install --with-deps chromium`. |
| `e2e` | `e2e` | From nothing: bring up a **fresh** stack (e.g. `docker compose down -v` then `up --build -d --wait`), wait until it serves, then run Playwright. **Must honour `SHARD`** (see below). |

### e2e sharding

Each shard job runs:

```
make e2e SHARD=<index>/<total>     # e.g. SHARD=2/4; SHARD is also in the env
```

The target passes it straight to Playwright, and runs everything when it is unset:

```make
e2e: ## Fresh stack + all specs. SHARD=i/n runs one shard
	docker compose down -v
	$(MAKE) e2e-up
	cd apps/web && pnpm exec playwright test $(if $(SHARD),--shard=$(SHARD))
```

Every shard gets its own runner and its own stack, so specs need no cross-shard
coordination. Under `CI=true` the Playwright config should use the `html`
reporter (`open: 'never'`) so a failed shard uploads a readable report; set
`playwright-report-paths` if yours writes elsewhere.

## Versioning

- `v1` is a **moving major tag**: it always points at the latest compatible
  commit on `main`. Callers pin `@v1` and get fixes automatically.
- Anything that breaks callers (a renamed input, a new required make target,
  a changed default that fails existing repos) goes out as `v2`; `v1` stays where it was.
- Move `v1` only after `self-test` is green on that commit: `make tag-v1`.

## Working on this repo

| Command | Does |
|---|---|
| `make help` | List targets |
| `make lint` | actionlint (with shellcheck) over all workflows, pinned docker image |
| `make test` | Run `sample-app`'s checks locally, the same targets CI calls (needs Go, pnpm, docker) |
| `make tag-v1` | Move + push the `v1` tag |

`sample-app/` is a tiny gold-standard repo (Go `/health` API, Vite + TS web,
Postgres, Playwright) that exists only to exercise `checks.yml`. Its local
stack uses host ports web 3060, api 8160, db 5472.
