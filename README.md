# astack

astack keeps agent-written Go code inside a project's conventions. It is two things in one repo:

1. A Claude Code plugin (three hooks and one skill) that blocks edits to protected files, lints every Go edit, and runs `make check-fast` before a session that touched Go may stop.
2. The `astack` CLI, which installs Go project templates, scaffolds modules, and checks architecture rules.

The same `make check` runs from Claude hooks, git hooks (lefthook) and CI, so an agent, a human and CI hit the same rules.

## Install

```sh
make install                                   # go install ./cmd/astack
astack doctor                                  # go, golangci-lint v2, lefthook, govulncheck, jq
claude plugin marketplace add /path/to/astack  # registers the local "astack" marketplace
claude plugin install astack@astack
```

Missing tools install with `go install`:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
GOEXPERIMENT=nojsonv2 go install github.com/evilmartians/lefthook@latest
```

`GOEXPERIMENT=nojsonv2` works around a build failure of lefthook's `go-json-experiment/json` dependency under Go 1.27.

A project can instead enable the plugin for everyone who opens it, through `.claude/settings.json`:

```json
{
  "extraKnownMarketplaces": {
    "astack": {"source": {"source": "directory", "path": "/path/to/astack"}}
  },
  "enabledPlugins": {"astack@astack": true}
}
```

Claude Code honors `extraKnownMarketplaces` from a project file only after you trust the folder.

## CLI

| Command | What it does |
|---|---|
| `astack init go [dir]` | Copies `templates/go` into `dir`. Never overwrites: prints `create <path>` or `skip <path> (exists)`. Substitutes `{{.Module}}` from `dir/go.mod`. |
| `astack new-module <name>` | From the repo root, creates `internal/services/<name>/{<name>.go,model.go,errors.go}` and `<name>impl/service.go`. Refuses an existing module or a name that is not `^[a-z][a-z0-9]*$`, a Go keyword, or banned. |
| `astack check [dir]` | Checks import and structure rules from `.astack.json`. One line per violation, exit 1 on any. |
| `astack doctor` | Reports each required tool on PATH with its version. Exit 1 if any is missing or golangci-lint is not v2. |

`astack init go` writes `.astack.json`, `.golangci.yml`, `Makefile`, `lefthook.yml`, `scripts/commit-msg.sh`, `.github/workflows/ci.yml`, `CLAUDE.md`, `.gitignore` and `docs/architecture.md`. Run `lefthook install` afterwards.

### `.astack.json`

Its presence at the project root is also what turns the plugin hooks on.

- `imports`: each rule says packages matching `from` must not import anything matching `deny`. In-module paths are matched relative to the module path (`internal/api`), external ones by full path (`net/http`). Only non-test imports count.
- `moduleRoot`: under `<moduleRoot>/<m>/`, the only allowed subdirectory is `<m>impl`.
- `bannedPackageNames`: no package directory may use these names.
- Every `.go` file name must match `^[a-z0-9_]+\.go$`.

## Hooks

Every hook exits 0 at once unless `$CLAUDE_PROJECT_DIR/.astack.json` exists.

| Event | Script | Behavior |
|---|---|---|
| PreToolUse on `Edit\|Write\|MultiEdit` | `guard.sh` | Blocks edits to `go.sum`, any `.env*` file, generated files (first line `// Code generated ... DO NOT EDIT.`) and existing files under a `migrations/` directory. New migration files are allowed. |
| PostToolUse on `Edit\|Write\|MultiEdit` | `post_edit.sh` | For `.go` files in the project: `golangci-lint fmt <file>`, `golangci-lint run ./<pkgdir>`, `astack check`. Findings go back to Claude (exit 2). Marks the session dirty. |
| Stop | `stop_check.sh` | Does nothing for sessions that never edited Go. Otherwise runs `make check-fast` and blocks the stop with the last 60 lines on failure. When the stop is already a retry (`stop_hook_active`), it reports but lets the session stop, so it can never loop. Clears the dirty mark on success. |

The dirty marker is `${TMPDIR:-/tmp}/astack-<session_id>.dirty`.

## CI

The template workflow installs astack with `go install github.com/arteybb/astack/cmd/astack@latest`. That works only after this repo is pushed to `github.com/arteybb/astack`.

## Develop

```sh
make check   # gofmt -l, go vet, go test
```

Fixture modules for the checker live in `internal/arch/testdata/`. The tests run them against the shipped `templates/go/.astack.json` and assert exact violation lines.
