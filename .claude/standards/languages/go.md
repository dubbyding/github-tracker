# Go Language Standard

Editable coding standard for Go in this repo (backend lives in `backend/`, Go 1.25+).

> **Full detail:** [`docs/standards/go-backend.md`](../../docs/standards/go-backend.md). This file is the concise index — the linked doc is authoritative for anything not covered here.

## Naming conventions

- `MixedCaps` / `mixedCaps`, never underscores. Exported = capitalized, unexported = lowercase.
- Short receiver names (`s *Server`, not `server *Server`); be consistent per type.
- Package names: short, lowercase, no plurals, no `util`/`common` dumping grounds.
- Errors: sentinel vars named `ErrX`; error-returning constructors return `(T, error)`.

## Project / package structure

- `cmd/server/` — thin entrypoint: wire deps, start server. No business logic.
- `internal/<domain>/` — one package per domain (handlers, service, store). `internal/` keeps packages private to the module.
- No global mutable state except config loaded once at startup. Inject dependencies via structs.

## Error handling

- Wrap with context: `fmt.Errorf("doing X: %w", err)`. Use `%w` so callers can `errors.Is`/`errors.As`.
- Never swallow errors. Handle or return — no bare `_ = err`.
- **No `panic` in request paths / handlers.** Panics are for truly unrecoverable startup failures only.
- Every I/O and handler takes `context.Context` as the first arg; honor cancellation.

## Logging

- Structured logging via `log/slog`. Key-value attrs, no string concatenation.
- Log at boundaries (request in/out, external calls, failures). No noisy per-iteration logs.
- Never log secrets, tokens, or full request bodies with credentials.

## Testing expectations

- Table-driven tests, co-located `_test.go` files.
- Run `go test ./... -race -cover`. New logic ships with tests.
- Guard shared state and verify concurrency with `-race`.

## Dependency rules

- **Stdlib-first.** Use `net/http`, `encoding/json`, `log/slog`, `context` before reaching for a library.
- Any third-party dependency must be justified (why stdlib is insufficient). Keep the dependency surface minimal.

## Performance guidance

- Measure before optimizing; prefer clarity until a profile says otherwise.
- Preallocate slices/maps when size is known; avoid unnecessary allocations in hot paths.
- Stream large payloads; don't load unbounded data into memory.

## Forbidden patterns

- `panic` in request/handler paths.
- Swallowed or ignored errors.
- Global mutable state beyond startup config.
- Hardcoded secrets, ports, or hosts (use env/config).
- Unformatted code — `gofmt` and `golangci-lint run` must be clean.
