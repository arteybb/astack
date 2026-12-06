#!/usr/bin/env bash
set -euo pipefail

subject=$(head -n1 "$1")
types='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'

if [[ $subject =~ ^($types)(\([a-z0-9._/-]+\))?!?:\ .+ ]] || [[ $subject =~ ^(Merge|Revert|fixup!|squash!)\  ]]; then
  exit 0
fi

cat >&2 <<MSG
commit message must follow Conventional Commits:
  <type>(<optional scope>)!: <description>
  types: ${types//|/, }
got: $subject
MSG
exit 1
