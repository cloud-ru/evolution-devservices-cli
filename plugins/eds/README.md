# eds — Claude Code plugin

Claude Code plugin for the [Evolution DevServices CLI](../../README.md): lets
Claude Code create and inspect git repositories, deploy applications with
Workflow Studio, and provision managed databases on cloud.ru.

The plugin bundles the [`eds` Agent Skill](../../skills/eds/SKILL.md) and a
`SessionStart` hook that saves the credentials you enter in `/plugin configure`
via `eds login`.

## Requirements

Install the `eds` CLI once (the plugin doesn't download binaries):

```bash
curl -fsSL https://raw.githubusercontent.com/cloud-ru/evolution-devservices-cli/main/scripts/install.sh | bash
export PATH="$HOME/.local/bin:$PATH"
eds version
```

## Install

```bash
claude plugin marketplace add cloud-ru/evolution-devservices-cli
claude plugin install eds@cloud-ru-devtools
claude plugin configure eds@cloud-ru-devtools --config api_key=<KEY> --config project_id=<PROJECT_ID>
```

Prefer `/plugin configure` inside a Claude Code session when typing the key
interactively (input is masked and stored in the credential store), or pass
values from a script with `--values-stdin`.

Or from inside a Claude Code session:

```text
/plugin marketplace add cloud-ru/evolution-devservices-cli
/plugin install eds@cloud-ru-devtools
/plugin configure eds@cloud-ru-devtools
```

## Configure

`/plugin configure eds@cloud-ru-devtools` (the interactive dialog, with the
API key masked) or `claude plugin configure eds@cloud-ru-devtools --config
KEY=VALUE` sets:

| Option | Required | Notes |
| --- | --- | --- |
| `api_key` | yes | API key for both products; stored as a sensitive value in Claude Code's credential store |
| `project_id` | yes | Project ID (`EDS_PROJECT_ID`) |
| `repo_api_url` | no | Override the Repo API URL (dev environment) |
| `wf_api_url` | no | Override the Workflow Studio API URL (dev environment) |

On the next session start the `SessionStart` hook runs
`eds login --stdin --project <project_id>` so the CLI's `~/.config/eds/config.json`
(0600) is populated without the key ever appearing in argv or output. The hook
does nothing when `EDS_API_KEY`/`EDS_PROJECT_ID` are already set in the
environment or when no plugin options were configured.

Without the plugin options you can configure `eds` manually:

```bash
eds login --api-key "$EDS_API_KEY" --project "$EDS_PROJECT_ID"
# or
export EDS_API_KEY=...
export EDS_PROJECT_ID=...
```

## Usage

Once installed, Claude invokes the skill automatically when a task involves
cloud.ru repositories, deployments, or databases. You can also call it
directly:

```text
/eds:evolution-devservices-cli
```

See [`SKILL.md`](skills/eds/SKILL.md) for the full command reference and
recipes.
