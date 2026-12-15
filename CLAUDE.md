# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`eds` (Evolution DevServices CLI, repo: `git@github.com:cloud-ru/evolution-devservices-cli.git`)
is a Go CLI client for cloud.ru "developer tools" — a platform CLI
that currently drives two independent products:

- the **Repo product** (git repositories in the cloud, at `devtools.api.cloud.ru/repo`) — `eds repo *`.
- **Workflow Studio** (wires a repository + branch to a deploy pipeline and
  publishes it) — `eds wf app|run|job *`.

Both products share one credential, selected by `auth_type` in the config
(`--auth-type` on `eds login`):

- **`key` (default)** — a static API key (`--api-key`/`EDS_API_KEY`), sent as
  `X-API-KEY`.
- **`token`** — a browser OAuth 2.0 authorization-code + PKCE sign-in
  (`eds login --auth-type token`), sent as `Authorization: Bearer`. The saved
  refresh token is used to renew an expired access token automatically, and
  the renewed token is written back to the config file.

`--project`/`EDS_PROJECT_ID` is the only other platform-level (shared,
unprefixed) setting; `EDS_IAM_URL`/`--issuer` configures the IAM issuer for
token login/refresh (default `https://id.cloud.ru/auth/system`).

The CLI is explicitly designed to be **agent-friendly**: every command outputs
stable JSON by default, config comes from env vars, and `skills/eds/SKILL.md`
documents the CLI's contract for AI agents driving it. The primary
agent-facing scenario is *ship a vibe-coded app*: `eds repo create` +
`git push` gets code hosted, `eds wf app create` publishes it (auto-deploy
on create), and `eds wf app show` (or the lower-level `eds wf run`/
`eds wf job`) tracks the rollout.

## Commands

```bash
make build         # build for current platform -> ./bin/eds
make build-all      # cross-compile darwin/linux x amd64/arm64 -> ./dist/
make test           # go test ./...
make lint           
make tidy           # go mod tidy
make clean          # remove ./bin and ./dist
```

`internal/config/config_test.go` covers token expiry, issuer normalization,
`SaveTokens`'s narrow write-back, and invalid `auth_type` rejection. `make all`
runs `lint test build` in sequence.

Building directly without make:

```bash
go build -o bin/eds ./cmd/eds
go run ./cmd/eds <command>
```

Version is injected at build time via `-ldflags "-X main.version=..."` (see
`Makefile`'s `LDFLAGS`); running via `go run` yields version `dev`. The Go
module path is `github.com/cloud-ru/evolution-devservices-cli`, matching the
repo's actual GitHub location — unlike the earlier `evo` rebrand (which kept
the pre-rename module path as a cosmetic-only, minimal-diff change), this
rename moved the repo itself to a new GitHub org/name, so `go install
github.com/cloud-ru/evolution-devservices-cli/cmd/eds@latest` needs the module path
to match. The internal `Config` struct field names and JSON keys still keep
their older spelling (see the `internal/config/config.go` entry below) —
that part of the prior minimal-diff choice still applies, since those are
genuinely internal and not tied to where the repo lives.

## Architecture

Cobra-based CLI, one command per file under `cmd/`, thin API client under
`internal/repoapi/` (Repo product) and generated OpenAPI client under
`internal/workflow_client/` (Workflow Studio).

- `cmd/eds/main.go` — entry point, wires `main.version` (ldflags) into `cmd.SetVersion`.
- `cmd/root.go` — builds the root `eds` command, registers global persistent
  flags. Product-scoped: `--repo-api-url`, `--repo-git-host`
  (Repo product); `--wf-api-url` (Workflow Studio). Platform-level (shared,
  unprefixed): `--project`, `--api-key`. Plus `--yaml`, `--quiet`
  (`--json` is a backward-compatible no-op, since JSON is the default).
  Registers `eds credential` (hidden git credential helper) alongside the
  visible commands.
- `cmd/helpers.go` — `resolveContext(cmd)` is the entry point every API
  subcommand calls first. It delegates to `resolveNoAuthContext(cmd)` (loads
  config, layers flag overrides on top: flags > env > file > defaults, and
  builds a `runtimeContext{Cfg, Printer, ProjectID}`), then
  `ensureCredentials(cmd)` validates the active credential, refreshing an
  expired bearer token and persisting it via `config.SaveTokens`, and finally
  constructs the API clients: in key mode both products get `X-API-KEY`; in
  token mode both get `Authorization: Bearer <token>`. Auth is therefore
  enforced centrally — commands do not call `requireAPIKey`/
  `ensureWorkflowAuth` themselves. `eds config` deliberately uses
  `resolveNoAuthContext` so it works without credentials.
- `cmd/login.go`, `cmd/config.go`, `cmd/version.go`, `cmd/repo.go`,
  `cmd/credential.go` — one subcommand tree each. `repo.go` holds
  `eds repo list|create|show|delete|clone` plus `resolveRepoID`, which lets
  users pass either a UUID or a repo name (falls back to listing +
  case-insensitive name match when the arg doesn't look like a UUID).
  `login.go` accepts `--api-key` or `--auth-type key|token` (plus `--issuer`
  for token mode) and optional product URLs; it clears the other auth type's
  secrets when switching, so only one credential sits on disk. `repo clone`/
  `remote-add` embed the API key in the remote URL in key mode; in token mode
  they instead write a local `credential.helper` (`eds credential get`) into
  the checkout so git fetches a fresh token per operation.
  `credential.go` implements the git credential-helper protocol (hidden
  command): on `get` it prints `username=oauth2` / `password=<token>`,
  refreshing an expired token first, and refuses to hand the token to a host
  that is not the configured `git_host`.
- `cmd/wf.go` — the `eds wf` parent command; just groups `newAppCmd()`,
  `newRunCmd()`, `newJobCmd()`, `newSpaceCmd()`, `newVariableCmd()` and
  `newPipelineCmd()` as children. Doesn't hold any logic itself. `newDBCmd()`
  (managed DBaaS: `list|create|show|bind|reset-password|dsn|delete`) is
  implemented in `cmd/db.go` but currently **commented out** with a "coming
  soon" note — the commands exist in code but are not reachable from the CLI.
- `cmd/app.go`, `cmd/run.go`, `cmd/job.go` — Workflow Studio subcommand
  trees, nested under `eds wf`. `app.go` holds `eds wf app create|list|show|
  update|delete|deploy|deployments` (an **application** wires a
  repo+branch to a deploy pipeline; a **deployment** runs that pipeline and
  publishes it). `app create --repository` reuses `resolveRepoID` from
  `repo.go` to accept either a Repo-product UUID or name. `run.go`/`job.go`
  are the lower-level primitives behind it. `space.go`, `variable.go` and
  `pipeline.go` are the remaining Workflow Studio subcommand trees.
  Note (observed empirically, not documented in the spec): `application.status`
  and `application.run.status` are separate lifecycles. Creating an
  application auto-triggers its first run; even after `run.status` reaches
  `done`, `application.status` can sit at `publishing` for a while longer
  (the underlying container/route is starting async) before settling on
  `running` (live) or `error`. Poll `application.status`, not just
  `run.status`, to know when a deployment is actually live. `eds wf app
  delete` has also been observed returning a 500 while still mutating
  server-side state (`status` flips through `error`/`deleted` across
  repeated calls) -- treat it as unreliable/best-effort for now, not a
  guaranteed synchronous delete.
- `internal/config/config.go` — `Config` struct + `Load()`/`Save()`. Precedence
  is defaults -> `~/.config/eds/config.json` (or `$EDS_CONFIG` /
  `$XDG_CONFIG_HOME/eds/config.json`) -> `EDS_*` env vars -> CLI flags
  (flags applied later, in `cmd/helpers.go`). Config file is written with
  `0600` permissions and is a single platform-level file shared by both
  products (not split per-product), since project id is shared. Besides the
  URLs, it holds the credential: `auth_type` (`key`/`token`), `api_key`,
  `access_token`, `refresh_token`, `expires_at` and `issuer`. Old configs
  without `auth_type` are treated as `key`; an unknown value is rejected at
  load time. `TokenExpired` treats a token as expired 30 s early (skew), and
  `SaveTokens` rewrites only the token fields, preserving everything else on
  disk — important because env vars/flags must not be persisted just because a
  refresh happened. `DefaultIssuer`/`NormalizeIssuer` handle the IAM URL.
  Note: the internal `Config` struct field names and JSON keys (`api_url`, etc.)
  keep their pre-rename spelling — only the user-facing CLI flags/env vars/command
  names follow the `eds`/`repo`/`wf` product split; this is a deliberate
  minimal-diff choice, not an oversight.
- `internal/auth/auth.go` — OAuth 2.0 authorization-code + PKCE flow behind
  `eds login --auth-type token`: starts a loopback callback server, opens the
  browser, validates `state` and the ID-token `nonce`, and exchanges the code
  at `<issuer>/openid/token`. `Refresh` implements the refresh-token grant and
  is shared by `ensureCredentials` and the git credential helper. Client id
  `evolution-devservices-cli`, scope `openid`, 3-minute interactive timeout.
- `internal/output/output.go` — `Printer` outputs JSON by default or YAML
  when `--yaml` is passed. `--quiet` suppresses all printer output. All
  commands render through `Printer.Print(v)` so output stays consistent.
  YAML output round-trips through JSON first so keys match the JSON contract
  (structs only carry `json` tags) and stay in field order, then clears the
  inherited flow style so collections print as block YAML. The `--json` flag
  is retained as a backward-compatible no-op.
- `internal/repoapi/client.go` — generic authenticated HTTP client (`Do`),
  authenticates with an `Auth{Header, Value}` pair (`KeyAuth` -> `X-API-KEY`,
  `BearerAuth` -> `Authorization: Bearer`), decodes JSON, maps non-2xx
  responses to `*APIError` (tries `error`, `message`, and per-field `errors`
  response shapes; also captures a server-assigned request id from common
  headers like `X-Request-Id` via `requestIDFromHeader` and includes it in
  `APIError.Error()` when present -- the single most useful thing to grab
  when reporting a bug to the API team, since bodies are sometimes empty
  even on a 500).
- `internal/repoapi/repositories.go` — repository-specific request/response
  types and the four API calls (`ListRepositories`, `GetRepository`,
  `CreateRepository`, `DeleteRepository`), all scoped under
  `/project/{projectID}/repository[ies]`. `ListRepositories` omits the
  `search` query param entirely when empty — the API treats an empty string
  as a literal (matches nothing) rather than a wildcard.
- `internal/workflow_client/` — generated OpenAPI client for the Workflow
  Studio user API (from `openapi-public.yaml`). Covers services, pipelines,
  and workflows APIs. `cmd/` calls into this instead of the older hand-written
  `internal/workflowapi`.
- `openapi-public.yaml` — OpenAPI (Swagger 2.0) spec for the Workflow Studio
  user API; the source of truth for request/response shapes and for regenerating
  `internal/workflow_client`.
- `swagger/swagger.yaml` — OpenAPI spec for the upstream Repo API; the source
  of truth for request/response shapes when extending `internal/repoapi`.
  `swagger/swagger.ru.yaml` is a Russian-translated copy (all `summary`/
  `description` text values only — schema keys, types, `$ref`s untouched) for
  review purposes; keep it in sync by hand when `swagger.yaml` is
  re-synced from upstream.
- `scripts/install.sh` — self-installer (`curl | bash`), not part of the Go
  build. Downloads `eds-<os>-<arch>` assets from the latest GitHub Release of
  `cloud-ru/evolution-devservices-cli` by default and installs as `eds`;
  `EDS_CLI_BASE_URL`/`--base-url` points it at a custom mirror (e.g. the
  optional S3 upload from `make upload`) instead.
- `skills/eds/SKILL.md` — Agent Skills description of the CLI's command surface,
  config precedence and error-handling contract for AI agents. Keep this in
  sync with `cmd/` when commands/flags change, since agents rely on it
  verbatim.

## Conventions specific to this codebase

- Every new API subcommand should start with `ctx, err := resolveContext(cmd)`.
  Auth is not the command's concern: `resolveContext` validates the credential
  (`ensureCredentials`) and builds the clients with either `X-API-KEY` or
  `Authorization: Bearer`, refreshing an expired token if needed. Don't
  reintroduce per-command auth checks. Use `resolveNoAuthContext` only for
  commands that must work without credentials (like `eds config`).
- Repo subcommands and Workflow Studio subcommands both output JSON by
  default via `ctx.Printer`. Use `--yaml` for YAML output. `--quiet`
  suppresses all printer output.
- `eds repo` commands (and `eds wf app create --repository`) accept either a
  repository UUID or a name (`resolveRepoID` / `looksLikeUUID`); don't
  require callers to look up IDs first.
- New flags/env vars must follow the existing product-scoping convention:
  Repo-product settings get a `repo-`/`REPO_` infix (`--repo-api-url`,
  `EDS_REPO_API_URL`), Workflow Studio settings get a `wf-`/`WF_` infix
  (`--wf-api-url`, `EDS_WF_API_URL`), and only genuinely cross-product
  settings (project id and the API key) stay unprefixed. Don't add a third
  product's settings without picking an analogous short infix.
- Errors returned from `RunE` are printed as a single `Error: <msg>` line to
  stderr by `cmd.Execute()` (root sets `SilenceUsage`/`SilenceErrors`) — keep
  error messages one line and actionable (see `ensureCredentials`'s messages
  as the template).
- Target platforms are Linux + macOS + Windows (`DEFAULT_OSES := darwin linux windows` in
  the Makefile).
- If you ever scaffold a `Dockerfile` for a Workflow Studio deploy test
  (fixtures, examples, docs), it must run as non-root with a read-only-ish
  root filesystem -- that's what the Container Apps runtime enforces.
  Plain `nginx:alpine` crash-loops there (`mkdir /var/cache/nginx/client_temp:
  Permission denied`); use `nginxinc/nginx-unprivileged:alpine` and
  `EXPOSE 8080` instead. Confirmed empirically end-to-end against prod.
- When the CLI's user-facing command surface changes (new command, new flag,
  changed defaults), update `README.md`'s Commands section and
  `skills/eds/SKILL.md` in the same change — both are hand-maintained docs that
  will drift silently otherwise.
