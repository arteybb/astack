# Architecture

This service follows the astack Go layout. Every module has a contract package and an implementation package, wired by hand in one place.

## Layout

```
cmd/
  <binary>/main.go           calls server.Run(ctx) and nothing else
internal/
  server/
    server.go                Run(ctx): load config, wire, run every BackgroundService in one errgroup, graceful shutdown
    wire.go                  hand-written DI (what Grafana's wire_gen.go looks like), the only place that imports *impl
  api/                       HTTP with gin, the only package that imports gin
    http_server.go           Dependencies, HTTPServer, ProvideHTTPServer, Run(ctx), routes() registering every route
    middleware.go            recovery, request log, request id, auth (through logger.Factory)
    <module>.go              handlers as methods on *HTTPServer, plus that module's request/response DTOs
    response.go              readJSON, writeJSON (json/v2), writeError and the error → status + code table
  services/
    <module>/                CONTRACT
      <module>.go            Service interface
      model.go               domain model, Command, Query, Result
      errors.go              sentinel errors
      <module>impl/          IMPLEMENTATION
        service.go           Service struct and ProvideService(...)
        <use_case>.go        one use case per file
        repository.go        repository interface (unexported)
        repository_<backend>.go  repository implementation, e.g. repository_mongo.go
      <module>test/          hand-written fake of Service for other modules' and api tests (like Grafana's usertest)
  platform/                  infrastructure without business logic (config, logger, database clients)
docs/
  architecture.md
```

## Why contract and impl are separate

Go forbids import cycles, and modules refer to each other. An impl imports other modules' contracts, and a contract imports nothing in `internal/`, so a cycle cannot form. Other modules see only the interface and can never reach another module's repository. Contracts carry no database driver, so fakes for tests are cheap. The cost is two packages per module.

## Import rules

`astack check` enforces these from `.astack.json`.

| Package | May import | Must not import |
|---|---|---|
| `services/<x>` (contract) | stdlib, other contracts | `*impl`, `platform`, `api`, `server`, database drivers, `net/http` |
| `services/<x>/<x>impl` | any contract, `platform` | other `*impl`, `api`, `server` |
| `api` | contracts, `platform` | `*impl`, `server` |
| `platform/*` | stdlib, external libraries | `services`, `api`, `server` |
| `server` | everything | nothing |
| `cmd/*` | `server` | `services`, `api`, `platform` |

## Naming rules

1. Package names are one lowercase full noun that says what the package provides. No abbreviations (`authorization`, not `authz`) and no grab-bag names (`util`, `common`, `helpers`). `.astack.json` lists the banned names.
2. File names are snake_case. One use case per file, named after the method: `GetByID` lives in `get_by_id.go`.
3. Names do not repeat the package: `user.Service` and `user.CreateCommand`, not `user.UserService`.
4. Inputs that change data are `XxxCommand`, inputs that read are `XxxQuery`, aggregate outputs are `XxxResult`.
5. Methods start with a verb: `Create`, `GetByID`, `List`, `Update`, `Delete`.
6. The impl package is `<module>impl`. Its constructor is `ProvideService`.
7. A module's storage is the unexported `repository` interface in `repository.go`, implemented by `<backend>Repository` in `repository_<backend>.go`.
8. Fields and variables that hold another module's service are named `<module>Service` (`userService user.Service`). The module's own repository field is `repository`.
9. Receivers are one or two letters, the same in every method of a type (`func (s *Service)`).
10. Initialisms are all caps (`userID`, `GetByID`, `httpServer`).
11. No abbreviated identifiers except `ctx`, `err`, `ok`, `id`, `db`, `tx`, `i`, `j`, and `w`/`r` in HTTP handlers.

## Style

Adapted from [samber/cc-skills-golang `golang-code-style`](https://github.com/samber/cc-skills-golang/blob/main/skills/golang-code-style/SKILL.md) (MIT). This document wins where they differ.

Enforced by golangci-lint:

- At most 4 parameters; group the rest into a struct such as `XxxCommand` (revive `argument-limit`).
- Counting loops use `for i := range n` (`intrange`).
- Current Go idioms: `any`, `slices`, `maps`, `min`/`max` (`modernize`).
- Lines stay within 120 characters; break at semantic boundaries (`lll`).
- Suspicious or clumsy patterns such as `x = x + 1` (`gocritic`).

Needs review:

- An `if` condition with 3 or more operands is split into named booleans. Keep expensive checks last so they short-circuit.
- Slices in API response DTOs are never nil (nil marshals to `null`, not `[]`). Inside the system nil slices are fine.
- `var x T` for a zero start, `x := ...` for a non-zero start.
- Composite literals always name their fields, except rows of a same-package table type where every row has the same shape (e.g. `errorTable()` in `api/response.go`).
- Use `%q` for string values in error messages.
- Unexport by default; export when another package actually needs it.

## Code rules

- `ctx context.Context` is always the first parameter.
- Sentinel errors live in the contract's `errors.go`. Impls wrap them with `%w`. Only `api/response.go` maps them to HTTP status.
- Domain models carry no storage tags (`bson`, `db`). The repository converts to its own private structs.
- Validate and normalize at the boundary: `api` for request shape, `Service` methods for domain rules. Inside, trust the types.
- Wire dependencies by hand in `server/wire.go`. No DI framework. Long-running work (HTTP server, jobs) implements `BackgroundService { Run(ctx) error }`, and `server.Run` runs them all in one `errgroup`. A `ProvideService` that needs more than 4 dependencies takes that module's own `Dependencies` struct.
- `api.ProvideHTTPServer(api.Dependencies{...})` holds every service. Handlers are methods on `*HTTPServer` (receiver `hs`) in `api/<module>.go`; all routes are registered in one `routes()`.
- gin only inside `internal/api`: `gin.New()` (never `gin.Default()`), our own middleware, always `SetTrustedProxies`. Never `c.JSON`/`c.Bind*`/`c.ShouldBind*` (gin uses encoding/json v1); use `readJSON`/`writeJSON`. No `binding:` tags.
- `ProvideService` is the module's only entry point until it must export more than one thing to the server.
- Log only through `internal/platform/logger` (zap underneath, HotROD style). `Factory.For(ctx)` attaches request-scoped fields, `Factory.Bg()` is for logs outside a request. Callers use `logger.String`, `logger.Err` and friends and never import zap. No `Fatal`.
- No `if` inside `if` and no `else if`. Use guard clauses that return early, or a `switch`. Enforced by `nestif` (`min-complexity: 1`). An exception needs `//nolint:nestif // <reason>`, and `nolintlint` rejects a nolint without a linter name and a reason.
- No `for` inside `for` and no `switch` (or type switch) inside `switch` in the same function, including through an `if`, `case` or block. Move the inner one into a named function. Enforced by `astack check` (`noNested` in `.astack.json`), test files included, with no nolint escape. A closure starts a new function and does not count as nesting, but prefer a named function.
- Pass the caller's ctx. No `context.Background()`/`context.TODO()` outside `cmd`, `internal/server` and tests; use `context.WithoutCancel(ctx)` for work that must outlive the request. Never store a ctx in a struct.
- Never `return nil, nil`; return a sentinel such as `ErrNotFound`.
- An enum's zero value is never a valid state.
- No globals (except sentinel errors and `platform/logger`) and no `init()`.
- JSON goes through `encoding/json/v2`. JSON field names are `snake_case`.
- A new external dependency means editing the depguard allow list in `.golangci.yml`.
- Every package has a one-line package doc saying what it owns (`// Package user ...`, `// Command app ...`).
- Other comments only for a non-obvious why.
- A commit never mixes a structural move with a behaviour change.
- Contracts and impls return errors and never log them. `api/response.go` logs once; an unmapped error gets a fixed 500 body, never `err.Error()`.
- API errors are `{"error":{"code":"USER_NOT_FOUND","message":"..."}}`. `code` is SCREAMING_SNAKE_CASE (`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`), `<MODULE>_<REASON>` for module errors, and one shared set otherwise: `INVALID_REQUEST`, `INVALID_CREDENTIALS`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `RATE_LIMITED`, `NOT_READY` (503, readiness probe), `INTERNAL`. `code` is the client contract (changing it is breaking); `message` is for humans. Codes come only from the sentinel to status+code table in `api/response.go`, and `api/response_test.go` checks every code matches the regex and is unique.
- Repositories map driver errors (not found, duplicate key) to the module's sentinels. `defer cursor.Close(ctx)` right after a query.
- Compare secrets with `subtle.ConstantTimeCompare` or `hmac.Equal`. `http.Server` sets all four timeouts and every body is wrapped in `http.MaxBytesReader`.

## Patterns

Use a pattern only for the reason in this table. Add an interface when a second implementation exists or is certain, never "just in case".

| Pattern | Use when | Notes |
|---|---|---|
| Transaction through ctx | Steps that must succeed or fail together, across modules too | Rules below |
| Strategy (small interface + map) | Several ways to do one thing (hashers, login methods, signers, policy evaluators) | Replace a growing switch on a kind with this |
| Table-driven state machine | Status with transition rules | One `allowed[from][to]` table, no scattered status checks |
| Value object | Values that need normalizing/validating (`Email` built only by `ParseEmail`) | Parse once at the boundary. Each module's ID is its own type |
| Typed enum | Closed sets: `type Status string` + consts + `ParseStatus` at the boundary | Zero value is never valid; `exhaustive` checks switches |
| Injected clock and IDs | Any impl that reads time or makes IDs: `now func() time.Time`, `newID func() ID`, defaults set in `ProvideService` | No `time.Now()` inside use cases |
| Three data shapes | API DTO (json tags) / contract model (no tags) / repository document (bson tags) | Converters live on the outer side: `toXxxResponse` in api, `toDocument`/`fromDocument` in the repository |
| Fake in `<module>test` | Other modules and api need to test without the real impl | Hand-written, no mock generator |
| Decorator | Add behaviour without editing the original (cache around a repository, gin middleware) | |
| Functional options | **Never** for `ProvideService`/`ProvideHTTPServer` (use a `Dependencies` struct) | Only for `platform/*` with many optional knobs |
| Singleton / global | **Never** | `gochecknoglobals` enforces it |

Transactions (after Grafana's `InTransaction`): `platform/mongo.InTransaction(ctx, fn)` puts the session in ctx and joins an existing one (`mongo.SessionFromContext`). Only Service methods open transactions, through an impl-local `transactor` interface so tests can pass a fake that calls `fn(ctx)`. No external side effects inside `fn` (the driver may retry it for up to 120s); build IDs and timestamps before opening it; no goroutines on the transaction ctx; keep it short (no hashing inside); Mongo runs as a replica set.

`List` uses cursors, not offsets: `ListQuery{Cursor, Limit}` returns `ListResult{Items, NextCursor}`; an empty cursor means first page / last page.
