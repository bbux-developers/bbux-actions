# bbux-actions

Shared GitHub Actions for every bbux app repo (bbux, tcms-codes, tcms-website,
tcms-sop, bbux-portfolio). Each repo's own workflows are a few lines that call
these. Every job runs **make targets only**, so CI and a laptop can't disagree.

The standard these implement is `cms-design/21-gold-standard.md` in bbux
(§ Must: CI, § Must: Makefile).

| Workflow | Status | Does |
|---|---|---|
| `.github/workflows/checks.yml` | ready (`v1`) | lint, typecheck, unit tests, API integration tests, sharded Playwright e2e |
| `.github/workflows/release.yml` | ready (`v1`) | build per `bbux.toml` (image → `registry.fly.io/bbux-apps`, or a static site) and release it to bbux staging, authenticated by GitHub OIDC |
| `teardown` (stop a branch's deployments on branch delete) | not yet | |
| `.github/workflows/deploy-fly.yml` | ready (`v1`) | prod deploy for repos whose prod is its own Fly app: checks (or `passed-ci: ci.yml`: require the CI run that already passed on the tagged commit, no re-test; caller grants `actions: read`), refuse a tag that isn't on `main`, `flyctl deploy` (secret `FLY_API_TOKEN`), then report the release (tag, commit, image digest, Fly app) to bbux with the run's OIDC token (best effort; `report-to-bbux: false` turns it off) |
| `.github/workflows/self-test.yml` | this repo's CI | actionlint, then `checks.yml` run for real against `sample-app/` (full, and once with `database: false, integration: run`), and `release.yml` as a dry run against `examples/sample-app/` |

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
| `e2e-shards` | number | `1` | Parallel e2e shards (ignored with `self-hosted`) |
| `self-hosted` | bool | `false` | Run every check in **one** job on the bbux CI server (`runs-on: [self-hosted, bbux-ci]`) instead of parallel GitHub-hosted jobs. **Private repos only** (the job refuses a public one, and bbux never wakes the server for one). Caches live on the server's volume. See bbux cms-design/20 § CI runner |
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
  With `self-hosted: true` the one job runs on the bbux CI server (Ubuntu 24.04,
  docker + compose); Go and Node still come from setup-go / setup-node (tool
  cache on the server's volume) and nothing uses `actions/cache`.

## Branches

Every app repo has `dev` (dev: every push releases) and `main` (prod: only a
release tag `v0.YYYYMMDD.N` on main releases). `release.yml` handles both: a branch
run releases the deployments tracking that branch, a tag run (only when the
tagged commit is on `main`) releases the deployments that release on tags.
Repos whose prod is its own Fly app add a `prod` job calling
`deploy-fly.yml` on tags (see its header). bbux cms-design/20 § Branches: dev
and main has the whole picture.

## `release.yml`

The whole release setup of an app repo is this file (bbux's App page shows it
under "CI setup"; `examples/sample-app/.github/workflows/release.yml` is the
same):

```yaml
# .github/workflows/release.yml
name: release
on:
  push:
    branches: [dev]
    tags: ['v*']
  workflow_dispatch:          # bbux's Release button runs it
permissions:
  id-token: write             # the OIDC token bbux authenticates the release with
  contents: read
jobs:
  release:
    uses: bbux-developers/bbux-actions/.github/workflows/release.yml@v1
    secrets:
      FLY_REGISTRY_TOKEN: ${{ secrets.FLY_REGISTRY_TOKEN }}
```

What it does, by the repo's `bbux.toml` `kind`:

| kind | Build | Sends |
|---|---|---|
| `container` | `docker buildx` of the `Dockerfile`, `linux/amd64`, pushed as `registry.fly.io/bbux-apps:<repo>-<sha>` (no attestations: Fly's registry refuses them) | `POST <bbux-url>/api/deploy/release` JSON `{branch, image: registry.fly.io/bbux-apps@sha256:…, commit_sha, commit_message, manifest}` |
| `static` | `make install-web`, `make build`, tar of `[static] output` | `POST <bbux-url>/api/deploy/release-static` multipart (`branch`, `commit_sha`, `commit_message`, `manifest`, file `artifact`) |

**Authentication is the run's GitHub OIDC token** (audience = `bbux-url`).
bbux verifies it against GitHub's keys and takes the **app** from the
`repository` claim (the app whose Repository is that GitHub repo) and the
**branch** from the `ref` claim. There is no bbux token to store; a workflow in
another repository, or for another branch, can't release here.

**Result:** 200 is green (released, or "no deployment tracks branch x"). Before
the POST the step waits (up to ~3 min) for bbux's `/health` to answer 200, which
wakes a sleeping bbux and its database; no answer or a 5xx is then retried 5
times over ~3 min. A 4xx, or a 5xx that outlasts the retries, fails the run with
bbux's sentence, e.g. `deployment tcms needs a
secret that is not set: EH_ATS_TOKEN`, an unknown `bbux.toml` key, or
`no bbux app has the repository github.com/acme/x`.

### Inputs

| Input | Type | Default | Meaning |
|---|---|---|---|
| `bbux-url` | string | `https://app.bbux.dev` | Where releases go |
| `audience` | string | `bbux-url` | OIDC audience bbux expects (`RELEASE_OIDC_AUDIENCE` on bbux) |
| `working-directory` | string | `.` | Holds `bbux.toml`, the Dockerfile and the root Makefile |
| `dockerfile` | string | `Dockerfile` | relative to `working-directory` |
| `registry-repository` | string | `registry.fly.io/bbux-apps` | Fly has one registry repository per app; every repo shares it |
| `node-version`, `web-dir` | string | `22`, `apps/web` | static builds (pnpm via corepack, pinned by `packageManager`) |
| `checks` | bool | `false` | run `checks.yml` first; release only if it passes (`checks-api`, `checks-web`, `checks-database`, `checks-e2e`, `checks-e2e-shards`, `checks-self-hosted` pass through) |
| `dry-run` | bool | `false` | build, but push and send nothing (this repo's self-test) |

Secret: `FLY_REGISTRY_TOKEN` (**containers only**; a static site needs no
secret): a Fly token that can push to the `bbux-apps` registry
(`fly tokens create deploy -a bbux-apps`, one per repository so each can be
revoked alone). Set it as a **repository** secret: on GitHub Free, organisation
secrets don't reach private repositories (an org secret works only for public
repositories or on a paid plan).

Build arg: every container build gets `BBUX_BUILD_ID` (the run id). A site whose
Dockerfile prerenders pages from bbux content declares `ARG BBUX_BUILD_ID` just before
the prerender step, so a re-run on the same commit (a site-editor publish) re-renders
instead of reusing the cached layer.

### Releasing (first time, for a new repository)

1. In bbux (app.bbux.dev → Apps): create the App with **Repository** =
   `https://github.com/<owner>/<repo>`, then a **Deployment** for the branch.
2. In the repository: add `bbux.toml` and the caller file above.
3. In the GitHub organisation (once): secret `FLY_REGISTRY_TOKEN`.
4. Push. The deployment shows the release; its Release button can rerun it.

`make example-run` builds `examples/sample-app` exactly as `release.yml` would
(linux/amd64) and checks its `/health` locally.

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

### No real email

CI never sends real email (cms-design/21 § Must: no real email outside Fly).
`checks.yml` sets `MAGIC_LINK_LOG=true` and `EMAIL_LOG=true` in every job's
environment and passes no email-provider secret. Your repo must honour them:
sign-in codes (an installed SuperTokens `EmailDelivery` override, since
SuperTokens otherwise mails through its own hosted service) and any other mail
are logged, not sent, when the switch is `true`, and your `docker-compose.yml`
defaults each switch to `true` as well.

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
| `make example-run` | Build `examples/sample-app` (linux/amd64), run it, check `/health` |
| `make tag-v1` | Move + push the `v1` tag |

`examples/sample-app/` is the smallest releasable app (Go `/health`,
Dockerfile, `bbux.toml`, the caller `release.yml`): copy it to a new
repository to try a real release end to end.

`sample-app/` is a tiny gold-standard repo (Go `/health` API, Vite + TS web,
Postgres, Playwright) that exists only to exercise `checks.yml`. Its local
stack uses host ports web 3060, api 8160, db 5472.
