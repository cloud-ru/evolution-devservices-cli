---
name: evolution-devservices-cli
description: Manage cloud.ru developer tools products via the `eds` CLI — git repositories (Repo product, "eds repo"), deploy/publish pipelines and managed databases (Workflow Studio product, "eds wf"). Use when the user asks to list, create, inspect, delete or clone repositories, to push/pull code, to create/deploy/monitor a Workflow Studio application, or to create/bind/inspect a managed database and obtain its connection string.
---

# Evolution DevServices CLI (eds) — Agent Skill

The `eds` CLI is a thin, agent-friendly wrapper around two independent
cloud.ru "developer tools" products:

- **Repo** (`eds repo`) — git repositories.
- **Workflow Studio** (`eds wf`) — deploy pipelines / publishing.

Both products are authenticated with the same API key (`EDS_API_KEY`).

It produces stable JSON output, accepts configuration through environment
variables, and is safe to invoke from automation.

This skill teaches an AI agent how to drive the CLI for the common
tasks: repository discovery/creation/inspection/deletion/cloning, Workflow
Studio application creation/deployment/monitoring, and managed database
provisioning/binding/connection-string retrieval.

## When to use this skill

Reach for `eds repo *` whenever the user wants to:

- find a repository by name or list all repositories in a project,
- create a new git repository,
- check whether a repository exists or read its metadata,
- delete a repository,
- clone a repository locally (for example, to inspect files or push code).

Reach for `eds wf app *` / `eds wf run *` / `eds wf job *` whenever the
user wants to:

- **publish or deploy** a repository as a live service (the main scenario:
  code was written and pushed to a Repo repository, now it needs to go live),
- check the status of a deployment/publish (run/stage/job progress, the
  live URL once it succeeds),
- inspect or control a specific pipeline run or job (stop, retry, read logs).

Reach for `eds wf db *` whenever the user wants to:

- **create a managed DBaaS database** for a service,
- **bind (move) a database to the application space** that service lives in,
- read the database's **connection string (DSN)** and hand it to the service,
- list, inspect, reset the password of, or delete a managed database.

Use `eds config` to inspect the active configuration / project id.

Do **not** use `eds` for non-git, non-deploy, non-database operations (model
cards, datasets, merge requests). Those are out of scope for this CLI.

## Tool contract

Every command outputs JSON by default. Use `--yaml` for YAML output.
`--quiet` suppresses all output (useful for fire-and-forget calls from agents).
Errors go to stderr and the process exits non-zero.

| Command                                                                                                                                 | Purpose                                                                                                                                                     |
|-----------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `eds version`                                                                                                                           | Print the installed CLI version                                                                                                                             |
| `eds config`                                                                                                                            | Print effective configuration                                                                                                                               |
| `eds repo list [--search S] [--sort name_asc\|name_desc\|updated_at_asc\|updated_at_desc] [--limit N] [--offset N]`            | List repositories in the configured project                                                                                                                 |
| `eds repo create <name> [--description "..."] [--visibility private\|shadow]`                                                  | Create a new git repository                                                                                                                                 |
| `eds repo show <id-or-name>`                                                                                                   | Show details: id, default_branch, size, clone URLs                                                                                                          |
| `eds repo delete <id-or-name> [--force]`                                                                                       | Delete (irreversible; requires confirmation unless `--force`)                                                                                               |
| `eds repo clone <id-or-name> [dir] [--ssh] [--target DIR]`                                                                              | Clone via local `git` CLI                                                                                                                                   |
| `eds repo remote-add <id-or-name> [--name N] [--ssh]`                                                                                   | Wire an existing local checkout to it (`git remote add`, authenticated)                                                                                     |
| `eds wf app create <name> --repository R\|--repository-url URL --branch B [--space-id S] [--port N]`                            | Create a Workflow Studio application from a repo + branch (auto-triggers first deploy)                                                                    |
| `eds wf app list [--search S] [--sort created_at_asc\|created_at_desc] [--space-id S]`                                          | List applications                                                                                                                                           |
| `eds wf app show <id>`                                                                                                         | Show application details (status, run_id, pipeline_id, ...)                                                                                                 |
| `eds wf app update <id> --branch B [--name N] [--space-id S] [--port N]`                                                       | Update an application's name/branch/space/port                                                                                                              |
| `eds wf app delete <id> [--force]`                                                                                             | Delete an application and its deployments (irreversible)                                                                                                    |
| `eds wf app deploy <id>`                                                                                                       | Run the pipeline and publish (the "deploy" action)                                                                                                          |
| `eds wf app deployments <id>`                                                                                                  | List publish history for an application                                                                                                                     |
| `eds wf pipeline list [--search S] [--sort ...] [--limit N] [--offset N]`                                                       | List pipelines in the configured project                                                                                                                    |
| `eds wf pipeline show <id>`                                                                                                      | Show pipeline details (config, type, etc.)                                                                                                                  |
| `eds wf run list [--pipeline-id ID] [--sort ...] [--limit N] [--offset N] [--with-config]`                                       | List pipeline runs                                                                                                                                          |
| `eds wf run show <id>` / `eds wf run stop <id>`                                                                                | Inspect/control a pipeline run                                                                                                                              |
| `eds wf space list [--search S] [--sort ...] [--limit N] [--offset N]`                                                           | List application spaces                                                                                                                                     |
| `eds wf space create --name <name>`                                                                                              | Create an application space                                                                                                                                 |
| `eds wf space show <id>`                                                                                                         | Show an application space                                                                                                                                   |
| `eds wf space update <id> --name <name>`                                                                                         | Update an application space                                                                                                                                 |
| `eds wf space delete <id>`                                                                                                       | Delete an application space                                                                                                                                 |
| `eds wf db list [--space-id S] [--search S] [--sort created_at_asc\|created_at_desc] [--limit N] [--offset N]`                   | List databases in an application space                                                                                                                      |
| `eds wf db create <name> [--space-id S]`                                                                                         | Create a managed database (Default space if omitted); prints its id                                                                                         |
| `eds wf db show <id>`                                                                                                            | Show a database                                                                                                                                             |
| `eds wf db bind <id> --space-id <S>`                                                                                             | Bind (move) a database to another application space                                                                                                        |
| `eds wf db reset-password <id>`                                                                                                  | Reset the database user password                                                                                                                           |
| `eds wf db dsn <id>`                                                                                                             | Get the connection string with its password (secret — do not log)                                                                                           |
| `eds wf db delete <id>`                                                                                                          | Delete a database, its user and password (irreversible)                                                                                                    |
| `eds wf variable list --pipeline-id <id>`                                                                                        | List variables for a pipeline                                                                                                                               |
| `eds wf variable create <name> <value> --pipeline-id <id>`                                                                          | Create a pipeline variable                                                                                                                                  |
| `eds wf variable update <name> <value> --pipeline-id <id>`                                                                          | Update a pipeline variable                                                                                                                                  |
| `eds wf variable delete <name> --pipeline-id <id>`                                                                                   | Delete a pipeline variable                                                                                                                                  |
| `eds wf job list --run-id <id> [--limit N] [--offset N]`                                                                        | List jobs for a run                                                                                                                                         |
| `eds wf job show <id>` / `eds wf job stop <id>`                                                                               | Inspect/control a job                                                                                                                                       |
| `eds wf job logs <id>`                                                                                                        | Stream job logs                                                                                                                                             |
| `eds login --api-key <KEY> --project <ID> [--repo-api-url URL]`                                                                         | Persist credentials (one-time setup)                                                                                                                      |

The `<id-or-name>` argument on `eds repo *` and `--repository` on
`eds wf app create` are resolved automatically: UUIDs are used as-is, names
are looked up against the configured project. All other `<id>` arguments
(application, run, job) are Workflow Studio ids returned by a previous call
and must be passed as-is.

## Configuration

`eds repo *` and `eds wf *` share the same API key (`EDS_API_KEY`).
Flags/env vars are namespaced by product for URLs: `--repo-*`/`EDS_REPO_*`
for Repo, `--wf-*`/`EDS_WF_*` for Workflow Studio; `--api-key`/`EDS_API_KEY`
and `--project`/`EDS_PROJECT_ID` are shared platform-level settings.

Precedence (lowest → highest):

1. Built-in defaults: `api_url=https://devtools.api.cloud.ru/repo/api/v1`,
   `git_host=https://repo.cloud.ru/`,
   `workflow_api_url=https://devtools.api.cloud.ru/workflow/v1`.
2. File at `~/.config/eds/config.json` (override with `EDS_CONFIG`).
3. Environment: `EDS_PROJECT_ID`, `EDS_REPO_API_URL`,
   `EDS_API_KEY`, `EDS_REPO_GIT_HOST`, `EDS_WF_API_URL`.
4. Flags: `--project`, `--repo-api-url`, `--api-key`,
   `--repo-git-host`, `--wf-api-url`.

Dev environment: `EDS_REPO_API_URL=https://devtools.dev.api.internal.cloud.ru/repo/api/v1`.

## Required environment for an agent

Before invoking any `eds repo *` or `eds wf *` command, the agent must
ensure:

- `EDS_API_KEY` is set (or the key was saved via `eds login --api-key`).
- `EDS_PROJECT_ID` is set.

The skill's runtime should arrange for these before the first call.

## Installation inside the agent's sandbox

**macOS / Linux:**

```bash
curl -fsSL https://raw.githubusercontent.com/cloud-ru/evolution-devservices-cli/main/scripts/install.sh | bash
export PATH="$HOME/.local/bin:$PATH"
eds version   # smoke-test
```

**Windows (PowerShell):**

```powershell
iwr -useb https://raw.githubusercontent.com/cloud-ru/evolution-devservices-cli/main/scripts/install.ps1 | iex
eds version   # smoke-test
```

The installer detects the platform (darwin/linux/windows × amd64/arm64),
downloads the matching binary, and verifies it.

**Via npx (Node.js 18+):**

```bash
npx -y @cloud-ru/eds@latest
```

The npm wrapper downloads the binary from the same GitHub Release and verifies
its SHA-256 checksum. Use this when the sandbox has Node.js but no Go or curl.

Supported platforms: **Linux + macOS + Windows** (developers locally + CI).

## Recipes

### Discover: list all repositories

```bash
eds repo list --json | jq '.repositories[] | {id, name, visibility: .visibility_level}'
```

### Search by substring

```bash
eds repo list --search demo --json
```

### Find a repository by exact name

```bash
eds repo list --search my-repo --json | \
  jq -r '.repositories[] | select(.name == "my-repo") | .id'
```

### Create a new repository and remember its id

```bash
NEW_ID=$(eds repo create my-new-repo --description "agent created" --json | jq -r '.id')
echo "Created repository id=$NEW_ID"
```

### Check existence + default branch before cloning

```bash
eds repo show my-new-repo --json | jq '{id, default_branch, clone: .clone.https}'
```

### Clone to a specific directory

```bash
eds repo clone my-new-repo ./work/my-new-repo
cd ./work/my-new-repo
git status
```

`eds repo clone` (HTTPS mode, the default) embeds `EDS_API_KEY` as HTTP
Basic Auth credentials directly in the clone URL it hands to `git clone`.
It does **not** need or use a git credential helper, an OS keychain, or
`~/.netrc` — none of which exist in a typical agent sandbox. If a plain
`git clone <url>` (bypassing this CLI) ever fails with something like
`could not read Username ... terminal prompts disabled` or a keychain/
credential-helper error, that's this exact gap — use `eds repo clone`
instead of shelling out to `git clone` directly.

### Push code (after clone)

The CLI does not implement a custom upload path — use git directly. Because
`eds repo clone` already wrote the API key into `origin`'s URL, `git push`
authenticates the same way, no extra setup needed:

```bash
cd ./work/my-new-repo
git add . && git commit -m "init" && git push origin main
```

### Wire up code that already exists locally (no clone involved)

If the code was scaffolded locally first and the repository was created
after the fact, use `eds repo remote-add` instead of a plain
`git remote add` — it embeds the same authenticated URL `eds repo clone`
would have:

```bash
eds repo create my-new-repo
cd path/to/existing/local/repo
eds repo remote-add my-new-repo
git push -u origin main
```

### Delete a repository (with confirmation)

```bash
echo "my-old-repo" | eds repo delete my-old-repo --force --json
```

### Inspect the active configuration

```bash
eds config
# { "project_id": "...",
#   "repo_api_url": "...", "api_key": "abcd…wxyz", "repo_git_host": "...",
#   "wf_api_url": "..." }
```

### Publish a repository as a live service (main Workflow Studio scenario)

This is the end-to-end path from "code was pushed to a repository" to
"it's live at a URL" — the primary reason to use `eds wf app *`:

```bash
export EDS_API_KEY=...
export EDS_PROJECT_ID=...

# 1. The repository already exists (created + pushed via `eds repo`), and its
#    Dockerfile is Container Apps-compatible -- see "Dockerfile requirements"
#    below. Skipping that step is the #1 cause of a deploy that never goes live.
REPO_ID=$(eds repo list --search my-site --json | jq -r '.repositories[] | select(.name=="my-site") | .id')

# 2. Wire it to a Workflow Studio application. Creating it auto-triggers the
#    first deploy -- you don't need a separate `deploy` call right after create.
APP_ID=$(eds wf app create my-site --repository "$REPO_ID" --branch main --json | jq -r '.id')

# 3. Poll until it's actually live. IMPORTANT: check application.status, not
#    just the run status -- application.status goes for_create -> publishing
#    -> running (live) or error, and "publishing" can last well after the
#    underlying run already reports "done" (the container is still starting).
for i in $(seq 1 20); do
  STATUS=$(eds wf app show "$APP_ID" --json | jq -r '.status')
  echo "status: $STATUS"
  [ "$STATUS" = "running" ] || [ "$STATUS" = "error" ] && break
  sleep 15
done
URL=$(eds wf app deployments "$APP_ID" --json | jq -r '.deployments[0].url')
echo "url: $URL"
```

To redeploy later (e.g. after a new push), skip straight to `eds wf app
deploy "$APP_ID"` — the application already exists.

### Create a managed database and wire it to a service

Use the public API behind `eds wf db` instead of the UI. A database belongs
to an application space, so "bind to a service" means moving it into the
space where that service's application lives.

```bash
export EDS_API_KEY=...
export EDS_PROJECT_ID=...

# 1. Find the service's space (from its application).
SPACE_ID=$(eds wf app show "$APP_ID" --json | jq -r '.space_id')

# 2. Create the database and remember its id.
DB_ID=$(eds wf db create orders --space-id "$SPACE_ID" --json | jq -r '.id')

# 3. If the database already exists, bind it to that space instead.
eds wf db bind "$DB_ID" --space-id "$SPACE_ID"

# 4. Get the connection string. It contains the password: keep it out of
#    logs and pass it to the service through a secret/variable.
DSN=$(eds wf db dsn "$DB_ID" --json | jq -r '.dsn')
```

`eds wf db list`, `show`, `reset-password`, and `delete` cover the remaining
operations. Do not retry `reset-password`/`delete` blindly: mutations are
serialized per database and a concurrent operation returns 409 Conflict.

### Dockerfile requirements for Workflow Studio (Container Apps)

The runtime executes containers as **non-root with a read-only-ish root
filesystem**. A plain `nginx:alpine` Dockerfile crash-loops there:

```
nginx: [emerg] mkdir() "/var/cache/nginx/client_temp" failed (13: Permission denied)
```

Use the unprivileged image and a non-privileged port instead:

```dockerfile
FROM nginxinc/nginx-unprivileged:alpine
COPY index.html /usr/share/nginx/html/index.html
EXPOSE 8080
```

Confirmed working end-to-end against prod. If you're scaffolding a
Dockerfile for any other base image, assume the same constraint (no root,
no writing outside a few known-writable paths) and pick a variant/config
built for unprivileged operation.

### Debug a failed deployment

```bash
eds wf app show "$APP_ID" --json | \
  jq -r '.run.stages[].jobs[] | select(.status=="failed") | .id' | \
  while read -r JOB_ID; do eds wf job logs "$JOB_ID"; done
```

### Redeploy an existing application (e.g. after a new push)

```bash
eds wf app deploy "$APP_ID" --json | jq -r '.deployment.run_id'
```

## Error handling

The CLI prints a single-line error to stderr and exits with a non-zero
status on failure. Suggested agent policy:

- **2xx**: parse stdout as JSON (or YAML when `--yaml`).
- **non-zero**: read stderr, retry only on transient errors (timeouts, 5xx). Do **not**
  retry on 4xx — they indicate an agent bug (wrong id, missing key, etc.).

Sample failure:

```
$ eds repo list
Error: API key is not set. Run `eds login --api-key <KEY>` or set EDS_API_KEY
exit=1
```

## Limits and non-features

- Only `type=git` repositories are created (model/dataset are out of scope).
- `eds wf db dsn` returns the database password. Never echo it into logs or
  tool output that is shown to other users; pass it straight to the service.
- `--ssh` requires the host's SSH public key to be registered separately
  (not handled by this CLI).
- No custom upload mechanism: use `git push` after `eds repo clone`.
- Workflow Studio application creation assumes a **default environment**
  already exists in the project; the CLI does not manage environments.
- `eds wf job logs` streams the server's SSE log feed as plain lines — it
  does not (yet) expose structured log levels or timestamps beyond what
  the server sends.
- The default Dockerfile pattern most agents reach for (`nginx:alpine`)
  does **not** work on Workflow Studio's runtime — see "Dockerfile
  requirements" above. Always use `nginxinc/nginx-unprivileged` (or another
  non-root-friendly base) for anything deployed via `eds wf app`.
- `eds wf app delete` has been observed returning `workflow api error 500`
  while still changing the application's state server-side (bouncing
  between `error`/`deleted` across repeated calls). Treat it as best-effort:
  call it, then check `eds wf app list`/`show` to see the actual outcome
  rather than trusting the delete call's own exit code.

## Quick reference

```text
# 1. bootstrap
export EDS_API_KEY=...
export EDS_PROJECT_ID=...
# (optional) install via curl | bash — see "Installation"

# 2. read
eds repo list --json | jq '.repositories[].name'

# 3. write
NEW_REPO=$(eds repo create my-app --json | jq -r '.id')

# 4. deploy (create auto-triggers the first deploy)
APP_ID=$(eds wf app create my-app --repository "$NEW_REPO" --branch main --json | jq -r '.id')
eds wf app show "$APP_ID" --json | jq '{status: .status, run_id: .run_id}'
```
