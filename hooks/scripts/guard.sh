#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
astack_enabled || exit 0

file=$(jq -r '.tool_input.file_path // empty')
[[ -n $file ]] || exit 0
name=$(basename "$file")

block() {
  echo "astack: blocked edit to $file: $1" >&2
  exit 2
}

[[ $name == go.sum ]] && block "go.sum is written by the go tool; run go mod tidy or go get instead"
[[ $name == .env* ]] && block ".env files hold secrets and are never edited by an agent"
if [[ -f $file ]]; then
  if head -n1 "$file" | grep -Eq '^// Code generated .* DO NOT EDIT\.$'; then
    block "generated file; change its source and regenerate"
  fi
  rel=${file#"$CLAUDE_PROJECT_DIR"/}
  if [[ $rel == migrations/* || $rel == */migrations/* ]]; then
    block "applied migrations are immutable; add a new migration file instead"
  fi
fi
exit 0
