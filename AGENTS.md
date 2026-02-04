# AGENTS.md

Guidance for agentic coding tools working in this repo.

## Project snapshot

- Language: Go (module `homescout`, Go 1.21).
- Entry point: `cmd/homescout/main.go`.
- Packages: `pkg/analysis`, `pkg/config`, `pkg/output`, `pkg/scanner`, `pkg/speedtest`.
- Config: simple YAML + `HOMESCOUT_` env overrides.
- Output: JSON and JSONL files under `output_dir`.

## Build / test / lint

### Build

- `make build` (creates `bin/homescout` via `go build -o bin/homescout ./cmd/homescout`).
- `go build ./cmd/homescout` (direct Go build).

### Install (Raspberry Pi)

- `make install-pi` (builds and installs to `/usr/local/bin/homescout`).

### Tests

- `make test` (runs `go test ./...`).
- `go test ./...` (direct Go test).

There are currently no `*_test.go` files in the repo. If you add tests, use the patterns below.

#### Run a single test

- `go test ./... -run TestName` (runs a specific test across packages).
- `go test ./pkg/analysis -run TestName` (limit to a package).
- `go test ./pkg/analysis -run TestName -count=1` (disable test caching).

### Lint / format

- There is no dedicated lint target in the Makefile.
- Use Go tooling when needed:
  - `gofmt -w ./cmd ./pkg` (format code).
  - `go vet ./...` (static checks).

## Repo-specific conventions

### Imports

- Group imports in the standard Go order with blank lines:
  - Standard library.
  - Third-party libraries.
  - Local module imports (e.g., `homescout/pkg/...`).

### Formatting

- Always run `gofmt` on Go files.
- Use tabs for indentation (Go default).
- Keep lines readable; prefer early returns over nested blocks.

### Types and structs

- Exported types use `CamelCase` (e.g., `SpeedtestStats`).
- Internal helpers use `camelCase` (e.g., `pingSweep`).
- Struct tags follow snake_case JSON/YAML keys, e.g., `json:"speedtest_retention_days"`.
- Use `omitempty` for optional JSON fields (see `scanner.Device`).

### Naming

- Package names are short, lowercase, singular when possible (`config`, `output`).
- Constants are `camelCase` if unexported, `CamelCase` if exported.
- Error sentinels use `ErrX` naming (e.g., `scanner.ErrNoNetwork`).

### Error handling

- Return errors rather than panic.
- Wrap errors with context using `fmt.Errorf("...: %w", err)`.
- Check sentinel errors with `errors.Is`.
- Non-fatal failures are logged and then continue (see known devices load, speedtest failures).

### Logging

- Use the standard `log` package; no third-party logger in use.
- `main` exits with `log.Fatal` on top-level errors.
- For recoverable issues, use `log.Printf` and continue when safe.

### Context usage

- Public entry points accept `context.Context` even if currently unused.
- Use `exec.CommandContext` for external commands that should respect cancellation.

### Time and timestamps

- Store timestamps in UTC (`time.Now().UTC()`).
- Use RFC3339 when serializing to strings (see export CSV).
- `time.Duration` values are derived from config seconds.

### Concurrency

- Use `sync.WaitGroup` + a buffered channel semaphore for bounded concurrency.
- Protect shared maps with `sync.Mutex`.
- Avoid goroutine leaks by honoring `ctx.Done()`.

### I/O and file layout

- Output is written under `output_dir`:
  - `current.json` (atomic replace).
  - `history/YYYY-MM-DD.jsonl` (append-only).
  - `speedtests.jsonl` (append-only).
- Use atomic writes for whole-file updates (`writeFileAtomic`).
- JSONL files are newline-delimited; preserve trailing newline.

### Parsing and validation

- YAML parsing is intentionally simple (line-based `key: value`).
- Ignore comments/blank lines; avoid introducing complex YAML features.
- Config is layered: defaults -> YAML -> env overrides -> CLI flags.

### Networking / OS behavior

- Ping and ARP collection are disabled on Windows (`runtime.GOOS == "windows"`).
- ARP lookup tries `ip neigh` then falls back to `arp -an`.

### External dependencies

- `github.com/showwin/speedtest-go` is the only third-party dependency.
- Keep imports minimal; prefer standard library when possible.

## Cursor / Copilot rules

- No `.cursor/rules/`, `.cursorrules`, or `.github/copilot-instructions.md` files were found in this repo.

## Agent workflow tips

- Prefer Makefile targets when present (`make build`, `make test`).
- Keep changes localized; this is a small codebase with simple layering.
- When adding new features, update config defaults and env parsing if needed.
