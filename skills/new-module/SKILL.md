---
name: new-module
description: Add a module (contract package plus <name>impl) to a Go project that has .astack.json. Use when asked to add a new domain module, service, or bounded context such as user, session, tenant, or authorization, and before creating any directory under internal/services.
---

# Add a module

Never create a module directory by hand. The generator writes the contract and impl in the shape `astack check` and the linters expect.

1. From the repo root, run `astack new-module <name>`. The name is one lowercase word (`^[a-z][a-z0-9]*$`), not a banned name such as `util` or `common`. It creates:
   - `internal/services/<name>/<name>.go` with the `Service` interface
   - `internal/services/<name>/model.go` with the domain model
   - `internal/services/<name>/errors.go` with sentinel errors
   - `internal/services/<name>/<name>impl/service.go` with `Service`, `ProvideService` and `var _ <name>.Service = (*Service)(nil)`
2. Read `docs/architecture.md` before adding anything to it.
3. Add use cases one at a time. For each use case:
   - Add the method to `Service` in `<name>.go`. Start with a verb (`Create`, `GetByID`, `List`). `ctx context.Context` comes first.
   - Add its input and output types to `model.go`: `XxxCommand` for writes, `XxxQuery` for reads, `XxxResult` for aggregate results. Do not repeat the package name (`user.CreateCommand`, not `user.CreateUserCommand`). No storage tags on domain types.
   - Add any new sentinel errors to `errors.go`.
   - Implement it in `<name>impl/<method_in_snake_case>.go`, for example `GetByID` in `get_by_id.go`. Wrap sentinel errors with `%w`.
   - Put storage behind an unexported `repository` interface in `repository.go`, implemented by `<backend>Repository` in `repository_<backend>.go`, held in a field named `repository`.
   - Name fields that hold another module's service `<module>Service` (`userService user.Service`). Receivers are one or two letters (`func (s *Service)`).
4. Wire the module in `internal/server/wire.go` by calling `<name>impl.ProvideService`. Nothing else may import the impl. Expose it over HTTP by adding `<Name>Service <name>.Service` to `api.Dependencies` and the matching `<name>Service` field to `HTTPServer`, then write handlers as `func (hs *HTTPServer) Xxx(c *gin.Context)` in `internal/api/<name>.go`, registered in `routes()`. Use `readJSON`/`writeJSON`, never `c.JSON` or `c.Bind*`.
5. Run `make check-fast` and fix every finding.
