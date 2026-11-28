# bbux-actions: shared GitHub Actions for bbux app repos. The Makefile is the
# only interface (same rule as every bbux repo): never run docker/actionlint
# or the sample-app's tools directly; add a target instead.

.DEFAULT_GOAL := help
SHELL := /bin/bash
ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12
SAMPLE := sample-app
EXAMPLE := examples/sample-app
EXAMPLE_IMAGE := bbux-actions-example-sample-app:local
EXAMPLE_CONTAINER := bbux-actions-example
EXAMPLE_PORT := 8167

##@ Help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Quality
lint: ## actionlint (+ shellcheck) over every workflow and the example caller, via a pinned docker image
	docker run --rm -v "$(CURDIR):/repo" -w /repo $(ACTIONLINT_IMAGE) -color
	docker run --rm -v "$(CURDIR):/repo" -w /repo $(ACTIONLINT_IMAGE) -color $(EXAMPLE)/.github/workflows/release.yml

test: ## Run sample-app's checks locally, the same make targets checks.yml calls
	$(MAKE) -C $(SAMPLE) install-web
	$(MAKE) -C $(SAMPLE) lint typecheck test-api test-web test-api-integration
	$(MAKE) -C $(SAMPLE) e2e-install
	$(MAKE) -C $(SAMPLE) e2e SHARD=1/2
	$(MAKE) -C $(SAMPLE) e2e SHARD=2/2
	$(MAKE) -C $(SAMPLE) down

example-run: ## Build examples/sample-app's image (linux/amd64, as release.yml does), run it, check /health
	docker build --platform linux/amd64 --provenance=false -t $(EXAMPLE_IMAGE) $(EXAMPLE)
	-@docker stop $(EXAMPLE_CONTAINER) >/dev/null 2>&1
	docker run -d --rm --name $(EXAMPLE_CONTAINER) --platform linux/amd64 -e PORT=8080 -p 127.0.0.1:$(EXAMPLE_PORT):8080 $(EXAMPLE_IMAGE) >/dev/null
	@ok=0; for i in $$(seq 1 30); do \
		if curl -fsS http://127.0.0.1:$(EXAMPLE_PORT)/health; then ok=1; echo; break; fi; sleep 1; \
	done; docker stop $(EXAMPLE_CONTAINER) >/dev/null; \
	if [ $$ok = 1 ]; then echo "examples/sample-app: /health OK"; else echo "examples/sample-app: /health never answered"; exit 1; fi

##@ Release
tag-v1: ## Move the v1 major tag to HEAD and push it (after self-test is green)
	git tag -f v1
	git push -f origin v1

.PHONY: help lint test example-run tag-v1
