# Shared packages (planned)

Code shared by more than one app lives here instead of being copied between
apps. **Nothing here is implemented yet** — create a package only when a
second consumer actually needs it.

| Package | Purpose |
|---|---|
| `ui/` (`@g2c/ui`) | G2C branding: design tokens/CSS variables, global styles, shared Astro layout/header/footer. Consumed via npm workspaces by every `apps/*/fe`. |
| `auth-fe/` (`@g2c/auth-fe`) | Browser auth against the shared Cognito pool (authorization code + PKCE). Each app still owns its `src/pages/callback.astro` page; only the logic is shared. |
| `go-common/` | Shared Go helpers (only if a second BE appears): JWT claims extraction from the API Gateway authorizer payload, logging, error envelope. |

Rules:

- A change under `packages/<x>/` must trigger the deploy workflow of **every**
  consuming app (path filters in `.github/workflows/deploy-*-fe.yml`).
- Publishing/versioning internal packages is unnecessary while they live in
  this repo: consume them by workspace path (`"@g2c/ui": "*"`), not from a
  registry.
- One app's private components stay in that app (`apps/*/fe/src/components/`).
