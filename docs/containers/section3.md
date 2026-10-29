<!-- L2: Container -->
# Section3

Single Go binary (`main.go` + `selfupdate.go`).
Runs as the init/supervisor process of its container or machine.
Reads YAML config files, forks services, monitors them, and restarts on failure.

## Responsibility

Start, stop, restart, and monitor all configured services.
Rotate logs.
Provide a CLI for status inspection and service control.
Run continuously as PID 1 of the workspace process tree.

## Technology

Go, `os/exec`, process groups via `Setpgid`.
Binary at `bin/section3`.

## Interfaces

### CLI

```
section3               Start the supervisor daemon
section3 status        Show status of all services
section3 status <name> Show status of one service
section3 start <name>  Start a service
section3 stop <name>   Stop a service
section3 restart <name> Restart a service
section3 reload        Reload config (add/remove/redefine services)
section3 config        Show the config directory and which file declared each service
section3 tail [-n N] [name]  Show last N log lines (default: 20, all if no name)
section3 version       Show binary version
section3 self version  Show version, commit and build time of the client binary
section3 self exit     Stop all services and exit (a supervisor may restart it)
section3 self update   Update the binary to the latest release
section3 help          Show help
```

`self` commands are handled in the client process; `self exit` is the one that reaches the daemon, taking the same path as SIGTERM.
Every other unknown subcommand is forwarded to the daemon as a socket command.
The daemon refuses a second instance by probing the socket at startup.

### Unix socket

The daemon serves a unix socket at `/tmp/section3.sock` (`socketPath` in `main.go`), chmod 0600.
Each CLI request is one text line over the socket; the response is plain text.
`self update` and `self version` do not use the socket.

### Config files

YAML fragment files in a config directory.
Location and full format: [config schema](../specs/config.md).
`section3 config` shows which fragment file declared each service.

### Log files

One log file per service plus `section3.log` for the daemon's own messages.
Where they live and how they rotate: [log rotation](../specs/logging.md).

### Release endpoint

`self update` fetches `releaseManifestURL` in `selfupdate.go` (`https://signalshell.com/releases/section3/latest.json`), which carries the integer version number.
It downloads `section3-<goos>-<goarch>` from the release server and verifies its minisign signature against the public key embedded in `selfupdate.go`.
Then it prints the SHA256 of the new binary and replaces itself with an atomic rename in the binary's directory.
A running daemon keeps the old version until it is restarted.

### Signals

- **SIGTERM / SIGINT** — graceful stop: all services are stopped concurrently (`StopAll()` in `main.go`), each given its `stop_timeout` before SIGKILL
  Defaults are in the [config schema](../specs/config.md).
- **SIGHUP** — reload config from all fragment files, applying changes without touching running services whose definition is unchanged

## Key decisions

- **Process groups** — each service runs in its own process group (`Setpgid` in `Service.Start()`), so stopping a service kills all of its children
- **Restart backoff** — the restart delay doubles per crash (`backoffMul` in `main.go` is 2) up to `maxBackoff` in `main.go` (60s)
  A run of at least `healthyRunReset` in `main.go` (60s) counts as recovery and resets the backoff, so the first crash after a long healthy stretch restarts after 1s.
  Explicit `stop`/`restart` also resets it.
- **Config reload** — `section3 reload` re-reads every fragment file
  New services are started, removed services are stopped, and a service whose `command`, `dir` or `restart` changed is stopped and restarted with the new definition.
  Changes to `log_max_size`, `stop_timeout` and `depends_on` are not definition changes and take effect at the next start of that service.
- **Alphabetical startup** — services start in sorted order, not in dependency order (see [config schema](../specs/config.md))
- **Per-service working directory** — each service can specify `dir:` to set its working directory; services without explicit `dir` use their own fragment file's `defaults.dir`

## Code pointers

- Config loading: `LoadConfig()` in `main.go`
- Service lifecycle: `Service.Start()`, `Service.Stop()`, `Service.wait()` in `main.go`
- Supervisor loop: `runDaemon()` in `main.go`
- Concurrent shutdown: `StopAll()` in `main.go`
- Log rotation: `rotatingWriter` in `main.go`
- Socket CLI: `serveSocket()`, `handleConn()` in `main.go`
- Self-update: `runSelf()`, `verifyMinisign()`, `selfReplace()` in `selfupdate.go`

## Contributing

See [development](../ops/development.md) for contributor documentation (architecture walkthrough, testing, building).
