<!-- Ops -->
# Development

## Architecture

Single `main` package: `main.go` (supervisor, CLI, log rotation) and `selfupdate.go` (`self` commands: version, update, exit).
The container-level view of the same: [section3 container](../containers/section3.md).

Key functions:
- `LoadConfig()` — read every fragment file from the config directory and merge them
- `StartAll()` — start services in sorted order, with `startStagger` in `main.go` (100ms) between starts
- `Service.Start()` — fork+exec via `/bin/sh -c`, capture stdout/stderr to the log writer, launch a goroutine that calls `Wait()`
- `Service.wait()` — monitor the process, and on exit check `shouldRestart()` and restart after the backoff delay
- `Service.Stop()` — set the stopped flag and stop the process group (the exact sequence is in the container's [signals](../containers/section3.md#signals) section)
- `StopAll()` — stop all services concurrently

## Config

Full schema: [config schema](../specs/config.md).

## Running Tests

```bash
go test ./...
```

## Building

```bash
make build
```

`make build` embeds version, commit, and build time via `-ldflags`; a plain `go build` works but `self version` then reports `dev`.
Releases are built with `make release` (see the README).
