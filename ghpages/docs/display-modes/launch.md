# Launch

Runs a command while the mode is active and shows its output. stdout and stderr are merged in arrival order, with stderr in a different color, as a scrolling terminal tail.

## Quick Start

```sh
cyberhudctl display launch command="/usr/bin/journalctl -f -n 20"
cyberhudctl display set 0 launch
```

The command starts when the mode becomes active and is stopped when the mode is left.

## How It Works

The `command` option holds an executable path followed by its arguments. It is split the way a shell splits words (single quotes, double quotes, and backslash escapes), but no shell is involved: there is no globbing, variable expansion, piping, or redirection. To use those, run a shell explicitly:

```sh
cyberhudctl display launch command="/bin/sh -c 'dmesg | tail -n 30'"
```

The process runs as the user the daemon runs as, with no stdin.

- **Lifecycle** — the process starts when the first region activates the mode and is killed, along with any children it started, when the last region leaves it. Several regions showing `launch` share one process and one output buffer. Leaving the mode discards the output.
- **Output** — stdout and stderr lines are kept in arrival order, up to `lines` lines. The panel shows the most recent lines that fit. Lines wider than the panel are cut at the edge, like a terminal.
- **Cleaning** — terminal escape sequences are removed, a carriage return keeps only the text written after it (progress bars show their latest state), tabs become spaces, and characters outside ASCII are shown as `?` because the panel fonts are ASCII-only.
- **Exit** — when the process ends, a status line is added: `[exit N]`, or `[failed: ...]` if it could not be started. With `on_exit=hold` (the default) the output and status stay on screen. With `on_exit=restart` the process starts again after `restart_ms` milliseconds.
- **Changing the command** — setting a different `command` while the mode is active stops the running process, clears the output, and starts the new command.

With no `command` set the panel reads `(no command set)`.

## Styles

Launch has one look, a terminal tail, that adapts to the panel. On color panels stderr lines are red and the mode's own status lines (exit, failure) are amber. On mono and grayscale panels stderr lines carry a `! ` prefix instead.

**Widgets:** None

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| command | string | Executable path followed by its arguments (shell-style quoting). Runs while the mode is active. | (empty) | any command line, or empty to run nothing |
| on_exit | string | What to do when the process ends: keep its output on screen, or start it again. | hold | hold, restart |
| restart_ms | int | Milliseconds to wait before restarting when on_exit is restart. | 2000 | any integer >= 1 |
| lines | int | How many recent output lines to keep. | 100 | any integer >= 1 |

Configure options via the CLI:

```sh
cyberhudctl display launch <key>=<value> [<key>=<value> ...]
```

Quote a `command` value that contains spaces so the CLI passes it as one argument.

## CLI Examples

Query all current settings:

```sh
cyberhudctl display launch
```

Tail a log file:

```sh
cyberhudctl display launch command="/usr/bin/tail -F /var/log/syslog"
```

Rerun a command every five seconds after it finishes:

```sh
cyberhudctl display launch command="/usr/bin/uptime" on_exit=restart restart_ms=5000
```

Clear the buffered output:

```sh
cyberhudctl display launch clear
```

## Panel Compatibility

Works on all panels with room for at least two rows of eight characters. The same text engine runs everywhere. Color panels tint stderr; other panels mark it with a prefix.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED | Fully supported, stderr lines prefixed with `! ` |
| MonoSlow | Slow-refresh monochrome | Fully supported, redraws as output arrives, stderr lines prefixed with `! ` |
| GrayscaleFast | Fast-refresh grayscale | Fully supported, stderr lines prefixed with `! ` |
| GrayscaleSlow | Slow-refresh grayscale | Fully supported, redraws as output arrives, stderr lines prefixed with `! ` |
| ColorFast | Fast-refresh color TFT | Fully supported, stderr in red, status in amber |
| ColorSlow | Slow-refresh color | Fully supported, redraws as output arrives, stderr in red, status in amber |

| Input | Action |
|-------|--------|
| K1 / Primary | Navigate to the dashboard mode |
| K2 / Secondary | Clear the output buffer |

!!! warning
    A chatty command redraws the panel on every line. On slow-refresh panels, prefer a command that prints occasionally or use `on_exit=restart` with a long `restart_ms`.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Serial](serial.md) — live serial console monitor
- [Pager](pager.md) — tails a file or pipe with smooth scrolling

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
