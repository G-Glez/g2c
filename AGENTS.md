# STOCKER

Monorepo with two independently deployable parts:

- **BE** (`be/`): REST API in Go deployed as a single AWS Lambda behind an HTTP API v2 API Gateway. Its Terraform infra (AWS) lives in `be/infra/`.
- **FE** (`fe/`): static Astro site deployed to Cloudflare Workers as static assets (`dist/`), no SSR, no adapter.

See `plan.md` for the separation plan and pending data/decisions.

## Technologies

- **BE**: Go 1.27.4, Gin (Lambda via `aws-lambda-go-api-proxy`, payload 2.0), Terraform (S3 backend, in `be/infra/`), GitHub Actions with OIDC to AWS.
- **FE**: Astro (static output), npm, Node 24 (pinned in `fe/.nvmrc`), Wrangler (`fe/wrangler.jsonc`), GitHub Actions → Cloudflare API token.

## Structure

```
be/
  cmd/lambda/                 # Entrypoint, handler and composition (DI)
  internal/presentation/api/  # HTTP router and controllers
  internal/domain/core/       # Domain (ready to grow)
  internal/infra/             # Infrastructure adapters
  pkg/apidef/                 # Reusable endpoint definitions
  infra/                      # Terraform AWS (envs/dev.tfvars, envs/prod.tfvars)
  go.mod / go.sum             # Module name stays «stocker» (imports unchanged)
fe/
  src/pages/                  # Astro pages (index, 404)
  public/                     # _headers, favicons
  astro.config.mjs            # Static output, no Cloudflare adapter
  wrangler.jsonc              # Prod: Worker stocker-fe on stocker.g2c.es, assets.directory = ./dist
  wrangler.dev.jsonc          # Dev: Worker stocker-fe-dev on dev-stocker.g2c.es
.github/workflows/
  deploy-be.yml               # BE: manual workflow_dispatch (dev/prod), OIDC + Terraform apply
  deploy-fe.yml               # FE: manual dispatch only (dev/prod), PRs build only
```

## Commands

Root `Makefile` delegates to `be/Makefile`; FE commands are npm scripts in `fe/`.

| Command | Description |
|---|---|
| `make build-lambda` | Builds `be/build/lambda/bootstrap` (linux amd64) |
| `make test` | Runs BE tests |
| `make tf-plan-dev` / `make tf-plan-prod` | Terraform plan via Docker |
| `make tf-apply-dev` / `make tf-apply-prod` | Terraform apply via Docker |
| `make clean` | Removes BE build artifacts |
| `make fe-build` | Builds the static FE (`fe/dist/`) |
| `make fe-dev` | Runs the FE dev server |
| `make fe-deploy` | Builds and deploys the FE to Cloudflare Workers (needs Cloudflare login/token) |

Local (Windows/PowerShell): run `go test ./...` inside `be/` and `npm run build` / `npm run dev` inside `fe/` directly; equivalent to the make targets.

## Infrastructure (BE / AWS)

- Region: `eu-west-1`. The AWS account ID is provided through the `AWS_ACCOUNT_ID` GitHub secret.
- State: S3 bucket `terraform-infra-<account-id>`, key `stocker/{env}/terraform.tfstate` (unchanged by the move to `be/infra/`).
- Resources: one Lambda `stocker-api-{env}` (`provided.al2023`), an HTTP API API Gateway, a log group and IAM roles.
- The GitHub OIDC provider is reused from the `trama` project (same AWS account).
- Terraform roles: `stocker-github-{env}`; Lambda role: `stocker-lambda-{env}`.
- CORS origins are controlled with the `cors_origins` variable (currently `*` in both environments; close it with the real FE origin once the FE URL exists — see `plan.md` §8).

## CI/CD

- `.github/workflows/deploy-be.yml`: manual `workflow_dispatch` (dev/prod), OIDC, Lambda build and `terraform apply`. Required secret: `AWS_ACCOUNT_ID`.
- `.github/workflows/deploy-fe.yml`: manual `workflow_dispatch` only (dev → `wrangler.dev.jsonc` / `dev-stocker.g2c.es`, prod → `wrangler.jsonc` / `stocker.g2c.es`); PRs touching `fe/**` only validate the build. No push-to-main deploy. Required secrets: `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`. Required environment variable: `PUBLIC_API_URL` (per dev/prod environment; value of the BE `api_url` output, not a secret).

## Conventions

- Documentation comments for exported symbols; see `be/internal/presentation/api/router.go`.
- Errors: return early and wrap them with `fmt.Errorf("context: %w", err)`.
- Tests `*_test.go` alongside the code; HTTP handlers tested with `httptest`.
- No commented-out code or secrets in the repository: configuration via environment variables (`caarlos0/env` for the BE; `PUBLIC_`-prefixed vars only in the FE, since they are baked into the static build).
- Do not commit, push or create branches/PRs unless explicitly requested.
