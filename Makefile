.PHONY: help build-lambda test lint tf-plan-dev tf-plan-prod tf-apply-dev tf-apply-prod tf-destroy-dev tf-destroy-prod clean fe-install fe-dev fe-build fe-preview fe-deploy

default: help

help:                           ## Show this help
	@grep -Eh '^[a-z].+:.*##' $(MAKEFILE_LIST) | sort | \
	  awk 'BEGIN {FS = ":.*##"}; {printf "  \033[1;34m%-20s\033[0m %s\n", $$1, $$2}'

## ──────────────────────────────
## BE (Go + Terraform AWS) — see be/Makefile
## ──────────────────────────────

build-lambda:                   ## Build Lambda bootstrap binary (linux amd64)
	$(MAKE) -C be build-lambda

test:                           ## Run BE tests
	$(MAKE) -C be test

lint:                           ## Run BE linter
	$(MAKE) -C be lint

tf-plan-dev:                    ## Plan dev (via Docker)
	$(MAKE) -C be tf-plan-dev

tf-plan-prod:                   ## Plan prod (via Docker)
	$(MAKE) -C be tf-plan-prod

tf-apply-dev:                   ## Apply dev (via Docker)
	$(MAKE) -C be tf-apply-dev

tf-apply-prod:                  ## Apply prod (via Docker)
	$(MAKE) -C be tf-apply-prod

tf-destroy-dev:                 ## Destroy dev (via Docker)
	$(MAKE) -C be tf-destroy-dev

tf-destroy-prod:                ## Destroy prod (via Docker)
	$(MAKE) -C be tf-destroy-prod

## ──────────────────────────────
## FE (Astro static → Cloudflare Workers)
## ──────────────────────────────

fe-install:                     ## Install FE dependencies
	cd fe && npm ci

fe-dev:                         ## Run FE dev server
	cd fe && npm run dev

fe-build:                       ## Build FE (static dist/)
	cd fe && npm run build

fe-preview:                     ## Preview FE with Wrangler (as Cloudflare serves it)
	cd fe && npm run preview

fe-deploy:                      ## Build and deploy FE to Cloudflare Workers
	cd fe && npm run deploy

## ──────────────────────────────
## Cleanup
## ──────────────────────────────

clean:                          ## Remove BE build artifacts
	$(MAKE) -C be clean
