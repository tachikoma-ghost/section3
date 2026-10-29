<!-- L4: Spec -->
# Log Rotation

Log files live in the directory named by `logDir` in `main.go` (`/tmp/section3-logs`).
Each service gets `<name>.log`; the daemon's own messages go to `section3.log` in the same directory.

Service output is piped through a `rotatingWriter` owned by the supervisor, not held by the child process.
That is what makes rotation work while the service is running.

## Rotation

Rotation happens before any write that would push the file past the threshold.
The active file is renamed to `.1`, each previous `.N` shifts to `.N+1`, and `.5` is overwritten.
A maximum of `maxLogBackups` in `main.go` (5) rotated copies is kept; `.1` is the newest.

The threshold comes from a service's `log_max_size` option (see [config schema](config.md)), defaulting to `maxLogSize` in `main.go` (1MB).
The daemon's own `section3.log` rotates by the same rules, always at `maxLogSize`.

## Failure handling

Rename and reopen errors are logged, subject to `rotateRetryCooldown` in `main.go` (30s).
The cooldown keeps a persistent failure from recursing through the daemon's own log writer.

## Lifecycle

The writer survives crash restarts of a service.
It is closed on `Stop()` or on an exit with restart disabled, after `drainAndClose` gives the log copy goroutine a moment to flush the last output.

## Tail

`section3 tail` reads the active log and the newest backup (`<name>.log.1`), so the last lines stay visible right after a rotation.
