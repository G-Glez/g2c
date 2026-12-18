# G2C

Personal monorepo. Each sub-project ("app") is independently deployable and
lives under `apps/<name>/` with its own `fe/` (Astro) and/or `be/` (Go)
plus its Terraform infra. Code shared by several apps lives in `packages/`;
account-wide shared infrastructure (the shared Cognito user pool) lives in
`infra/common/`. Apps only share the G2C brand, the packages, and that infra
contract — never a deploy or a runtime.

This repo was migrated from the former standalone `stocker` repo:
`apps/stocker/` is that project, moved with `git mv` (history preserved).

## Technologies

- **BE per app** (currently `apps/stocker/be`): Go 1.27.4, Gin (Lambda via `aws-lambda-go-api-proxy`, payload 2.0), Terraform (S3 backend, in `be/infra/`), GitHub Actions with OIDC to AWS.
- **FE per app** (currently `apps/stocker/fe`): Astro (static output), npm, Node 24 (pinned in `.nvmrc`), Wrangler (`wrangler.jsonc`), GitHub Actions → Cloudflare API token.

## Structure

```
apps/
  stocker/                    # Stock app → stocker.g2c.es
    be/                       # REST API: single AWS Lambda behind HTTP API v2
      cmd/lambda/             # Entrypoint, handler and composition (DI)
      internal/presentation/api/  # HTTP router and controllers
      internal/domain/core/   # Domain (ready to grow)
      internal/infra/         # Infrastructure adapters
      pkg/apidef/             # Reusable endpoint definitions
      infra/                  # Terraform AWS (envs/dev.tfvars, envs/prod.tfvars)
      go.mod / go.sum         # Module name stays «stocker» (imports unchanged)
    fe/                       # Static Astro site → Cloudflare Workers (static assets, no SSR, no adapter)
      src/pages/              # Astro pages (index, 404)
      public/                 # _headers, favicons
      astro.config.mjs        # Static output, no Cloudflare adapter
      wrangler.jsonc          # Prod: Worker stocker-fe on stocker.g2c.es, assets.directory = ./dist
      wrangler.dev.jsonc      # Dev: Worker stocker-fe-dev on dev-stocker.g2c.es
packages/                     # Shared code (planned, see packages/README.md): @g2c/ui, @g2c/auth-fe, go-common
infra/
  common/                     # Shared Cognito pool stack (planned, see infra/common/README.md)
.github/workflows/
  deploy-stocker-be.yml       # stocker BE: manual workflow_dispatch (dev/prod), OIDC + Terraform apply
  deploy-stocker-fe.yml       # stocker FE: manual dispatch only (dev/prod), PRs build only
```

## Commands

Root `Makefile` delegates to `apps/stocker/be/Makefile`; FE commands are npm scripts in `apps/stocker/fe/`. Targets named `fe-*` refer to the stocker FE for now; prefix per app as new apps appear (e.g. `blog-fe-build`).

| Command | Description |
|---|---|
| `make build-lambda` | Builds `apps/stocker/be/build/lambda/bootstrap` (linux amd64) |
| `make test` | Runs stocker BE tests |
| `make tf-plan-dev` / `make tf-plan-prod` | Terraform plan via Docker |
| `make tf-apply-dev` / `make tf-apply-prod` | Terraform apply via Docker |
| `make clean` | Removes stocker BE build artifacts |
| `make fe-build` | Builds the stocker static FE (`apps/stocker/fe/dist/`) |
| `make fe-dev` | Runs the stocker FE dev server |
| `make fe-deploy` | Builds and deploys the stocker FE to Cloudflare Workers (needs Cloudflare login/token) |

Local (Windows/PowerShell): run `go test ./...` inside `apps/stocker/be/` and `npm run build` / `npm run dev` inside `apps/stocker/fe/` directly; equivalent to the make targets.

## Infrastructure (BE / AWS)

- Region: `eu-west-1`. The AWS account ID is provided through the `AWS_ACCOUNT_ID` GitHub secret.
- State: S3 bucket `terraform-infra-<account-id>`, key `g2c/stocker/{env}/terraform.tfstate`. Both environments were destroyed in Dec 2026 specifically to rename: treat the new keys as stable from now on (renaming again means destroying or migrating state).
- Names: every resource is `<project>-<subproject>-…` from `local.name_prefix` in `apps/stocker/be/infra/main.tf`, fed by the `Project` (`g2c`) and `SubProject` (`stocker`) tags in each `envs/*.tfvars`. Resources: one Lambda `g2c-stocker-api-{env}` (`provided.al2023`), an HTTP API API Gateway, a log group and IAM roles.
- The GitHub OIDC provider is reused from the `trama` project (same AWS account).
- Terraform roles: `g2c-stocker-github-{env}`; Lambda role: `g2c-stocker-lambda-{env}`.
- `github_repo` in `apps/stocker/be/infra/envs/*.tfvars` is `G-Glez/g2c`. The old `stocker-*` roles no longer exist (destroyed), so the **first** `terraform apply` must run locally with SSO credentials to create the roles trusting `G-Glez/g2c`; after that, the GitHub workflow can assume them.
- CORS origins are controlled with the `cors_origins` variable (currently `*` in both environments; close it with the real FE origin once the FE URL exists).

## CI/CD

- `.github/workflows/deploy-stocker-be.yml`: manual `workflow_dispatch` (dev/prod), OIDC, Lambda build and `terraform apply`. Required secret: `AWS_ACCOUNT_ID`. State key: `g2c/stocker/{env}/terraform.tfstate`.
- `.github/workflows/deploy-stocker-fe.yml`: manual `workflow_dispatch` only (dev → `wrangler.dev.jsonc` / `dev-stocker.g2c.es`, prod → `wrangler.jsonc` / `stocker.g2c.es`); PRs touching `apps/stocker/fe/**` or `packages/ui/**` only validate the build. No push-to-main deploy. Required secrets: `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`. Required environment variable: `PUBLIC_API_URL` (per dev/prod environment; value of the BE `api_url` output, not a secret).
- New apps get their own `deploy-<app>-{be,fe}.yml` with `paths:` filters scoped to `apps/<app>/**` (plus `packages/**` for shared-code consumers). A change in one app must never redeploy another.

## Conventions

- Documentation comments for exported symbols; see `apps/stocker/be/internal/presentation/api/router.go`.
- Errors: return early and wrap them with `fmt.Errorf("context: %w", err)`.
- Tests `*_test.go` alongside the code; HTTP handlers tested with `httptest`.
- No commented-out code or secrets in the repository: configuration via environment variables (`caarlos0/env` for the BE; `PUBLIC_`-prefixed vars only in the FE, since they are baked into the static build).
- Shared code goes in `packages/` only when a second app needs it; shared AWS resources go in `infra/common/` (see its README for the Cognito/SSM contract).
- Do not commit, push or create branches/PRs unless explicitly requested.
