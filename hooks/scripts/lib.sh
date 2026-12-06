# Sourced by every astack hook. Projects opt in by having .astack.json at the root.
astack_enabled() {
  [[ -n ${CLAUDE_PROJECT_DIR:-} && -f $CLAUDE_PROJECT_DIR/.astack.json ]]
}

# session_id comes from hook input; strip anything that could escape the temp dir.
astack_marker() {
  local tmp=${TMPDIR:-/tmp}
  printf '%s/astack-%s.dirty' "${tmp%/}" "${1//[^A-Za-z0-9_-]/}"
}
