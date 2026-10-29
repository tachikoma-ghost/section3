<!-- L4: Spec -->
# Config Schema

section3 reads a config directory, not a single file.
`configDir` in `main.go` names it: `$XDG_CONFIG_HOME/section3/conf.d`, falling back to the user's `.config` directory when `XDG_CONFIG_HOME` is unset.
`LoadConfig` reads every `*.yml` and `*.yaml` in it, in lexical order, and merges them into one supervisor.
So a setup script can drop in one fragment file and the service exists, with no second edit in an unrelated file to remember.

An empty or missing config directory is an error, not an empty supervisor.
A section3 that starts cleanly and manages nothing looks identical to one doing its job until someone notices the services are gone.
A service name defined in two files is an error naming both files, instead of a last-one-wins that would depend on filename order.

## Fragment file format

```yaml
defaults:
  dir: /workspace            # default working directory for this file's services
  restart: always             # default restart policy
  log_max_size: 10M           # default log rotation threshold

services:
  <name>:
    command: /path/to/exe     # required; the command to run
    dir: /workspace           # working directory; uses this file's defaults.dir if omitted
    restart: always           # always | never | on-crash
    log_max_size: 100M        # rotation threshold; uses this file's default, else maxLogSize
    stop_timeout: 30s         # SIGTERM grace before SIGKILL; this file's default, else defaultStopTimeout (5s)
    depends_on:               # parsed but not enforced
      - other-service
```

## Service config

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `command` | string | required | Executable and arguments |
| `dir` | string | `defaults.dir` | Working directory for the service |
| `restart` | string | `defaults.restart` | `always` \| `never` \| `on-crash` |
| `log_max_size` | string | `maxLogSize` in `main.go` (1MB) | Log rotation threshold; accepts `K`/`M`/`G` suffixes or plain bytes, with an optional trailing `B` |
| `stop_timeout` | duration | `defaultStopTimeout` in `main.go` (5s) | How long SIGTERM is given before SIGKILL; any Go duration, e.g. `30s`, `2m` |
| `depends_on` | list | none | Service names this depends on (not enforced) |

An invalid `log_max_size` or `stop_timeout` is a config error.
`LoadConfig` fails and `reload` reports the error instead of falling back silently.
A non-positive `stop_timeout` is rejected for the same reason.

## Defaults

The `defaults` block sets fallback values for the services declared in the same fragment file.
A service with an explicit `dir:`, `restart:`, `stop_timeout:` or `depends_on:` uses that value instead of the default.
Omitting the key entirely uses the default from its own file.
A fragment inherits nothing from files that sort ahead of it, so an installer's file stays independent.

Example, two fragment files loaded together:

```yaml
# conf.d/10-web.yml
defaults:
  dir: /workspace
  restart: always

services:
  web:
    command: /usr/local/bin/my-web-server --serve
```

```yaml
# conf.d/20-cleanup.yml
services:
  one-shot:
    command: /bin/once.sh
    restart: never
    dir: /tmp
```

The `one-shot` service above takes no defaults from `10-web.yml`; each file's `defaults:` apply only to its own services.

## Restart policies

- **`always`** — restart on any exit, including clean exit
- **`never`** — do not restart; service runs once and stops
- **`on-crash`** — restart only on non-zero exit code

## Log files

`log_max_size` sets the rotation threshold for a service's log file.
Where the files live and how they rotate: [log rotation](logging.md).
