<!-- L1: System Context -->
# Section3

Documentation follows the [Refraction documentation standard v1.2](https://signalshell.com/refraction/v1.2).

Service supervisor in a single static binary.
Reads YAML config files from a config directory, starts all configured services, monitors them, and restarts on failure.
Designed to run as the init process of a container that hosts more than one long-running process.

## External actors

- **Operator** — edits the config files and runs the `section3` CLI (`status`, `start`, `stop`, `restart`, `reload`, `tail` and friends)
- **Managed services** — the long-running processes defined in the config
- **Release server** — `signalshell.com/releases/section3/` serves signed binaries for `section3 self update` and the install script
- **Operating system** — process groups, signals, file system for logs

## Containers

- [section3](containers/section3.md) — Go binary: config loader, process manager, log rotator, CLI

## Ops

- [Development](ops/development.md) — architecture walkthrough, testing, building

## Specs

- [Config schema](specs/config.md) — the config directory and the YAML format of the fragment files in it
- [Log rotation](specs/logging.md) — how service and daemon logs are written and rotated

## Constraints and non-goals

- Not a replacement for systemd — intended for development and personal server use
- `depends_on` is parsed but not enforced; services start alphabetically, not in dependency order (see [config schema](specs/config.md))
- No health checks beyond process alive/dead
- Logs to files only; no log aggregation or forwarding
