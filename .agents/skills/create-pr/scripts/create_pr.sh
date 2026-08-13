#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'USAGE'
Usage:
  create_pr.sh "<title>" <body-file>

Creates a PR if none exists for the current branch; otherwise updates the open PR.

Examples:
  ./scripts/create_pr.sh "feat: add user sync" ./pr_body.md
USAGE
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
  usage
  exit 0
fi

if [[ $# -lt 2 ]]; then
  usage
  exit 1
fi

title="$1"
body_file="$2"

if ! command -v gh >/dev/null 2>&1; then
  echo "error: gh CLI not found in PATH" >&2
  exit 1
fi

if [[ ! -f "$body_file" ]]; then
  echo "error: body file not found: $body_file" >&2
  exit 1
fi

if gh pr view >/dev/null 2>&1; then
  gh pr edit --title "$title" --body-file "$body_file"
else
  gh pr create --base master --head "$(git branch --show-current)" --title "$title" --body-file "$body_file"
fi
