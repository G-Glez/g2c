.PHONY: help build-lambda test lint tf-plan-dev tf-plan-prod tf-apply-dev tf-apply-prod tf-destroy-dev tf-destroy-prod clean fe-install fe-dev fe-build fe-preview fe-deploy

default: help

help:                           ## Show this help
	@grep -Eh '^[a-z].+:.*##' $(MAKEFILE_LIST) | sort | \
	  awk 'BEGIN {FS = ":.*##"}; {printf "  \033[1;34m%-20s\033[0m %s\n", $$1, $$2}'

## ──────────────────────────────
## stocker BE (Go + Terraform AWS) — see apps/stocker/be/Makefile
## ──────────────────────────────

build-lambda:                   ## Build Lambda bootstrap binary (linux amd64)
	$(MAKE) -C apps/stocker/be build-lambda

test:                           ## Run BE tests
	$(MAKE) -C apps/stocker/be test

lint:                           ## Run BE linter
	$(MAKE) -C apps/stocker/be lint

tf-plan-dev:                    ## Plan dev (via Docker)
	$(MAKE) -C apps/stocker/be tf-plan-dev

tf-plan-prod:                   ## Plan prod (via Docker)
	$(MAKE) -C apps/stocker/be tf-plan-prod

tf-apply-dev:                   ## Apply dev (via Docker)
	$(MAKE) -C apps/stocker/be tf-apply-dev

tf-apply-prod:                  ## Apply prod (via Docker)
	$(MAKE) -C apps/stocker/be tf-apply-prod

tf-destroy-dev:                 ## Destroy dev (via Docker)
	$(MAKE) -C apps/stocker/be tf-destroy-dev

tf-destroy-prod:                ## Destroy prod (via Docker)
	$(MAKE) -C apps/stocker/be tf-destroy-prod

## ──────────────────────────────
## FE (Astro static → Cloudflare Workers)
## ──────────────────────────────

fe-install:                     ## Install FE dependencies
	cd apps/stocker/fe && npm ci

fe-dev:                         ## Run FE dev server
	cd apps/stocker/fe && npm run dev

fe-build:                       ## Build FE (static dist/)
	cd apps/stocker/fe && npm run build

fe-preview:                     ## Preview FE with Wrangler (as Cloudflare serves it)
	cd apps/stocker/fe && npm run preview

fe-deploy:                      ## Build and deploy FE to Cloudflare Workers
	cd apps/stocker/fe && npm run deploy

## ──────────────────────────────
## Cleanup
## ──────────────────────────────

clean:                          ## Remove BE build artifacts
	$(MAKE) -C apps/stocker/be clean
