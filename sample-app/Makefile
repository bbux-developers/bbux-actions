# sample-app: the fixture bbux-actions' checks.yml runs against. It follows the
# gold standard (cms-design/21) closely enough to exercise every check, and no
# further. This Makefile is the only interface, here as in every app repo.
# Omitted (no meaning for a fixture): deploy, status, logs-prod, release,
# generate-types, db-ui, docker-build/run.

.DEFAULT_GOAL := help
SHELL := /bin/bash
WEB := apps/web
TEST_DB := sample-app-test-db

##@ Help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Stack
.env:
	cp .env.example .env

up: .env ## Build + start db, api, web and wait until they serve (web :3060, api :8160, db :5472)
	docker compose up --build -d --wait

start: up ## Alias for up

down: ## Stop the stack
	docker compose down

stop: down ## Alias for down

reset: ## Drop volumes and rebuild
	docker compose down -v
	$(MAKE) up

logs: ## Tail all logs
	docker compose logs -f

##@ Host dev
install-web: ## Install web deps (pnpm; frozen lockfile under CI)
	cd $(WEB) && pnpm install

dev-api: ## Run the API on the host (:8160)
	PORT=8160 go run ./apps/api

dev-web: ## Run the Vite dev server on the host (:3060)
	cd $(WEB) && pnpm dev --port 3060

##@ Quality
test: test-api test-web ## Unit tests (api + web)

test-api: ## Go unit tests (integration tests skip without TEST_DATABASE_URL)
	go test ./...

test-api-integration: ## Full Go suite against a throwaway Postgres (PKG=..., RUN=... narrow it)
	@docker rm -f $(TEST_DB) >/dev/null 2>&1 || true
	@docker run -d --name $(TEST_DB) -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=sample_test \
		-p 127.0.0.1::5432 postgres:16-alpine >/dev/null
	@echo "waiting for test db..."
	@ok=0; for i in $$(seq 1 60); do \
		if docker exec $(TEST_DB) psql -U postgres -d sample_test -c 'SELECT 1' >/dev/null 2>&1; then \
			ok=$$((ok+1)); [ $$ok -ge 3 ] && break; else ok=0; fi; sleep 1; \
	done
	@port=$$(docker port $(TEST_DB) 5432/tcp | head -1 | sed 's/.*://'); \
		TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:$$port/sample_test?sslmode=disable" \
		go test -count=1 $(if $(RUN),-run '$(RUN)') $(or $(PKG),./...); \
		status=$$?; docker rm -f $(TEST_DB) >/dev/null; exit $$status

test-web: ## Web unit tests (vitest)
	cd $(WEB) && pnpm test

lint: lint-api lint-web ## Lint api + web

lint-api: ## go vet + gofmt check
	go vet ./...
	@out=$$(gofmt -l ./apps); [ -z "$$out" ] || { echo "gofmt needed:"; echo "$$out"; exit 1; }

lint-web: ## Biome
	cd $(WEB) && pnpm lint

typecheck: ## tsc
	cd $(WEB) && pnpm typecheck

format: ## Fix formatting (biome + gofmt)
	cd $(WEB) && pnpm exec biome check --write .
	gofmt -w ./apps

tidy: ## go mod tidy
	go mod tidy

##@ E2E
e2e-install: ## Install Playwright's Chromium (+ OS deps on Linux)
	cd $(WEB) && pnpm exec playwright install --with-deps chromium

e2e: ## Fresh stack + all specs. SHARD=i/n runs one shard (CI contract)
	docker compose down -v
	$(MAKE) e2e-up
	cd $(WEB) && pnpm exec playwright test $(if $(SHARD),--shard=$(SHARD))

e2e-up: ## Rebuild + start the stack without wiping it, wait until it serves
	docker compose up --build -d --wait

e2e-quick: ## Specs against the running stack (SPEC=<filter>)
	cd $(WEB) && pnpm exec playwright test $(SPEC)

##@ Housekeeping
clean: ## Stop the stack, drop volumes, remove build output
	docker compose down -v --remove-orphans
	cd $(WEB) && rm -rf node_modules dist playwright-report test-results

.PHONY: help up start down stop reset logs install-web dev-api dev-web test test-api \
	test-api-integration test-web lint lint-api lint-web typecheck format tidy e2e-install \
	e2e e2e-up e2e-quick clean
