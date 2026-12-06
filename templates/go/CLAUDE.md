# CLAUDE.md

Read `docs/architecture.md` before writing code. It is the source of truth for layout, import rules, naming and code rules.

## Commands

- `make check` runs build, vet, lint, arch, race tests and govulncheck. Git pre-push and CI run the same target.
- `make check-fast` runs build, vet, lint and arch. Run it before you say a change is done.
- `astack new-module <name>` creates a module (contract plus `<name>impl`). Never create a module by hand.
- `make fmt` formats with gofumpt and goimports.
- `make up` starts local dependencies with Docker Compose and waits until they are healthy; `make down` stops them.
- `make run` runs the service against them.
- `make test-integration` runs the tests behind `//go:build integration` against them (needs `make up`).

## Hard rules

- A contract package (`internal/services/<m>`) holds only the `Service` interface, models and sentinel errors. It never imports `platform`, `api`, `server`, any `*impl`, a database driver or `net/http`.
- An impl (`<m>impl`) imports contracts and `platform`, never another impl, `api` or `server`.
- `internal/api` sees contracts only. `internal/server/wire.go` is the only place that imports impls.
- DI is hand-written in `server/wire.go`. Long-running work implements `BackgroundService { Run(ctx) error }`; `server.Run` runs them in one errgroup.
- HTTP is gin, only in `internal/api`. `api.ProvideHTTPServer(api.Dependencies{...})` holds every service; handlers are `func (hs *HTTPServer) Xxx(c *gin.Context)` in `api/<module>.go`; routes live in one `routes()`. Use `gin.New()`, `readJSON`/`writeJSON`, never `c.JSON`/`c.Bind*`.
- `cmd/<binary>` only calls `internal/server`.
- One use case per file, named after the method in snake_case (`GetByID` lives in `get_by_id.go`).
- Package names are full nouns, never abbreviations: `authorization`, not `authz`. `.astack.json` lists the banned names.
- Types never repeat the package (`user.Service`, not `user.UserService`). Fields and variables that hold another module's service are named `<module>Service` (`userService user.Service`).
- A module's storage is the unexported `repository` interface in `repository.go`, implemented by `<backend>Repository` in `repository_<backend>.go`, held in a field named `repository`.
- Receivers are one or two letters (`func (s *Service)`). Initialisms are all caps (`userID`, `GetByID`). No abbreviated identifiers except `ctx`, `err`, `ok`, `id`, `db`, `tx`, `i`, `j`, and `w`/`r` in HTTP handlers.
- `ctx context.Context` is always the first parameter. Wrap errors with `%w`. Map domain errors to HTTP status only in `internal/api/response.go`.
- Log only through `internal/platform/logger`: `log.For(ctx).Info("msg", logger.String("k", v))`, or `log.Bg()` outside a request. Never import `go.uber.org/zap`, `log/slog` or `log` outside `internal/platform/logger`.
- Inject `logger.Factory` through `ProvideService`. No global logger. No `Fatal`; return the error up to `main`.
- No `fmt.Print*`, no `math/rand`.
- No `if` inside `if` and no `else if`. Use guard clauses with early return, or `switch`. `nestif` enforces it. A `//nolint:nestif // <reason>` needs a real reason.
- No `for` inside `for` and no `switch` inside `switch` (including through an `if`, `case` or other block). Move the inner one into its own function. `astack check` enforces it and has no nolint escape.
- Style (adapted from samber/cc-skills-golang `golang-code-style`): at most 4 parameters, `range n` for counting loops, modern idioms (`any`, `slices`, `maps`), lines within 120 chars. golangci-lint enforces these.
- Split an `if` condition with 3+ operands into named booleans. Never return a nil slice in an API response DTO. `var` for zero values, `:=` otherwise. Name fields in composite literals. `%q` for strings in error messages. Unexport by default.
- Pass the caller's ctx; no `context.Background()`/`TODO()` outside `cmd`, `internal/server` and tests. Never `return nil, nil`. No globals, no `init()`.
- JSON: `encoding/json/v2`, `snake_case` field names. IDs: stdlib `uuid.NewV7()`. A new dependency needs an entry in the depguard allow list.
- Errors: contracts and impls return, never log. `api/response.go` logs once and sends a fixed body for unmapped errors. Compare secrets in constant time.
- API error codes are SCREAMING_SNAKE_CASE: `<MODULE>_<REASON>` (`USER_NOT_FOUND`) or the shared set (`INVALID_REQUEST`, `INVALID_CREDENTIALS`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `RATE_LIMITED`, `NOT_READY`, `INTERNAL`). Add each one to the table in `api/response.go`; never build a code anywhere else.
- Every package has a one-line package doc. Other comments only for a non-obvious why.
- Read the Patterns section of `docs/architecture.md` before adding an interface, a transaction or a `List`. No abstraction "just in case".

## What the astack hooks block

- Edits to `go.sum`, any `.env*` file, generated files (`// Code generated ... DO NOT EDIT.`) and existing files under `migrations/`. Add a new migration file instead.
- After each `.go` edit the file is formatted, its package is linted and `astack check` runs. Fix every finding before moving on.
- When a session edited Go code, stopping runs `make check-fast`. Stopping is blocked until it passes.
