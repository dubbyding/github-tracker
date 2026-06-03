# Go Backend Standard

Target: **Go 1.25+**. Service lives in `backend/`.

## Layout

```
backend/
  cmd/server/        main entrypoint (thin)
  internal/          app code, not importable outside module
    <domain>/        one package per domain (handlers, service, store)
  go.mod
  Makefile
  .golangci.yml
```

`internal/` keeps packages private. `cmd/` stays thin — wire deps and start the server.

## Rules

- **Format**: `gofmt` (enforced by guard hook). No unformatted code merges.
- **Lint**: `golangci-lint run` must be clean.
- **Errors**: wrap with `fmt.Errorf("doing X: %w", err)`. Never swallow. No `panic` in request paths.
- **Context**: every I/O / handler takes `context.Context` as first arg. Honor cancellation.
- **No global state** except config loaded at startup. Inject dependencies via structs.
- **HTTP**: standard `net/http`; explicit status codes; JSON request/response structs with tags.
- **Concurrency**: guard shared state with mutex or channels; run `go test -race`.
- **Config**: from env (`os.Getenv` / a config struct). Never hardcode secrets, ports, hosts.

## Testing

- Table-driven tests. Co-locate `_test.go` with code.
- `go test ./... -race -cover`. New logic ships with tests.

## Commands

```
make -C backend check    # fmt + vet + lint + test (run before "done")
make -C backend run      # start the server
```
