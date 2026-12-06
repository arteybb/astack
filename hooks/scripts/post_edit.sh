#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
astack_enabled || exit 0

input=$(cat)
file=$(jq -r '.tool_input.file_path // empty' <<<"$input")
[[ $file == "$CLAUDE_PROJECT_DIR"/*.go && -f $file ]] || exit 0
touch "$(astack_marker "$(jq -r '.session_id // empty' <<<"$input")")"

cd "$CLAUDE_PROJECT_DIR"
rel=${file#"$CLAUDE_PROJECT_DIR"/}
pkg=./$(dirname "$rel")

status=0
out=$(
  {
    golangci-lint fmt "$rel" &&
      golangci-lint run "$pkg" &&
      astack check
  } 2>&1
) || status=$?

if ((status != 0)); then
  printf 'astack: %s has findings; fix them before continuing.\n%s\n' "$rel" "$out" >&2
  exit 2
fi
exit 0
