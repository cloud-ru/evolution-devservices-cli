#!/usr/bin/env bash
# SessionStart hook: persist plugin userConfig credentials via `eds login`.
#
# The API key is piped on stdin (never passed in argv or printed) and
# `eds login` writes ~/.config/eds/config.json with 0600 permissions.
# On success the hook prints nothing so it doesn't add context to the session.
set -u

# Explicit environment credentials already take precedence inside eds;
# don't overwrite a manual eds config in that case.
if [ -n "${EDS_API_KEY:-}" ] || [ -n "${EDS_PROJECT_ID:-}" ]; then
  exit 0
fi

API_KEY="${CLAUDE_PLUGIN_OPTION_API_KEY:-}"
PROJECT_ID="${CLAUDE_PLUGIN_OPTION_PROJECT_ID:-}"

if [ -z "$API_KEY" ] || [ -z "$PROJECT_ID" ]; then
  exit 0
fi

if ! command -v eds >/dev/null 2>&1; then
  echo "eds plugin: eds CLI not found on PATH. Install it (see the eds skill) or set EDS_API_KEY/EDS_PROJECT_ID." >&2
  exit 0
fi

args=(login --stdin --project "$PROJECT_ID")
if [ -n "${CLAUDE_PLUGIN_OPTION_REPO_API_URL:-}" ]; then
  args+=(--repo-api-url "$CLAUDE_PLUGIN_OPTION_REPO_API_URL")
fi
if [ -n "${CLAUDE_PLUGIN_OPTION_WF_API_URL:-}" ]; then
  args+=(--wf-api-url "$CLAUDE_PLUGIN_OPTION_WF_API_URL")
fi

if ! printf '%s\n' "$API_KEY" | eds "${args[@]}" >/dev/null 2>&1; then
  echo "eds plugin: failed to save credentials via 'eds login'; run 'eds login' manually or re-run /plugin configure eds." >&2
fi

exit 0
