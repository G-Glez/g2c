# Common infrastructure (planned)

Shared AWS infrastructure for every G2C app. **Not implemented yet** — this
folder only records the agreed design so the stack can be scaffolded later
without re-deciding it.

## Cognito user pool (shared)

- One user pool per environment (`common-dev`, `common-prod`), shared by all
  apps. Separate issuers per environment; only the audience separates apps.
- One Cognito domain per pool.
- One resource server with an API scope (e.g. `https://api.g2c.es/read`).
- One app client per app and environment (`stocker-dev`, `stocker-prod`, …).
  The audience is per client, so a token issued for one app cannot open
  another app's API.
- Groups (e.g. `admins`) are defined here and shared by all apps.
- Users/passwords are **never** managed in Terraform (they would land in
  state). Create the user with
  `admin-create-user --message-action SUPPRESS` and assign it to a group.

## Contract with the apps

The stack publishes free SSM Parameter Store (Standard) parameters:

```
/common/{env}/cognito/user_pool_id
/common/{env}/cognito/domain
/common/{env}/cognito/clients/stocker/client_id
/common/{env}/cognito/resource_server/scope
```

Each app consumes them independently:

- **BE (Terraform):** `data "aws_ssm_parameter"` to configure the API Gateway
  native JWT authorizer (`issuer` = pool, `audience`/`authorization_scopes`
  = its client/scope). The app's scoped GitHub role needs
  `ssm:GetParameter` on `/common/*`.
- **FE (build-time):** `PUBLIC_COGNITO_*` variables from the GitHub
  Environment (public values, baked into the static build). Authorization
  code + PKCE against the hosted UI; each app registers its own
  `https://<domain>/callback` and logout URLs on its app client.

## Deployment sketch (when implemented)

- Own Terraform stack and state key (`g2c/common/{env}/terraform.tfstate`
  proposed; confirm before first apply).
- Own GitHub OIDC role `g2c-common-github-{env}` trusting
  `repo:G-Glez/g2c:environment:{env}` (plus the immutable-ID `sub` pattern),
  bootstrapped once with local SSO credentials.
- Own workflow (e.g. `deploy-common-infra.yml`), manual `workflow_dispatch`
  like the app BE workflows. Changes here do **not** redeploy the apps:
  they only change the contract values the apps already read.
