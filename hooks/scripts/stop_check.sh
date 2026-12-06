#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
astack_enabled || exit 0

input=$(cat)
marker=$(astack_marker "$(jq -r '.session_id // empty' <<<"$input")")
[[ -f $marker ]] || exit 0

cd "$CLAUDE_PROJECT_DIR"
status=0
out=$(make check-fast 2>&1) || status=$?
if ((status == 0)); then
  rm -f "$marker"
  exit 0
fi

printf 'astack: make check-fast failed; fix it before stopping.\n%s\n' "$(tail -n 60 <<<"$out")" >&2
# Already continuing because of this hook: report, but never block twice.
if [[ $(jq -r '.stop_hook_active // false' <<<"$input") == true ]]; then
  exit 0
fi
exit 2
