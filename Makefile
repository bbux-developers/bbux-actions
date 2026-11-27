# bbux-actions: shared GitHub Actions for bbux app repos. The Makefile is the
# only interface (same rule as every bbux repo): never run docker/actionlint
# or the sample-app's tools directly; add a target instead.

.DEFAULT_GOAL := help
SHELL := /bin/bash
ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12
SAMPLE := sample-app

##@ Help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Quality
lint: ## actionlint (+ shellcheck) over every workflow, via a pinned docker image
	docker run --rm -v "$(CURDIR):/repo" -w /repo $(ACTIONLINT_IMAGE) -color

test: ## Run sample-app's checks locally, the same make targets checks.yml calls
	$(MAKE) -C $(SAMPLE) install-web
	$(MAKE) -C $(SAMPLE) lint typecheck test-api test-web test-api-integration
	$(MAKE) -C $(SAMPLE) e2e-install
	$(MAKE) -C $(SAMPLE) e2e SHARD=1/2
	$(MAKE) -C $(SAMPLE) e2e SHARD=2/2
	$(MAKE) -C $(SAMPLE) down

##@ Release
tag-v1: ## Move the v1 major tag to HEAD and push it (after self-test is green)
	git tag -f v1
	git push -f origin v1

.PHONY: help lint test tag-v1
