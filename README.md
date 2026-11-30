<p align="center">
  <img src="assets/logo.svg" alt="Docker TUI — your containers, in view" width="800">
</p>

# Docker TUI

**Manage Docker without leaving your terminal.**

A Docker dashboard with live charts, Compose groups, container logs, and shell
access. Navigate with the keyboard or mouse, on a full terminal or in a small
pane. Built in Go with Bubble Tea v2, Lip Gloss, and Bubbles.

[![Checks](https://github.com/bbizic/docker-tui/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/bbizic/docker-tui/actions/workflows/check.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/bbizic/docker-tui)](go.mod)

![Docker TUI in demo mode, showing live metric charts, containers grouped by Compose project, published ports, and details for the selected API container](assets/demo.png)

*Demo mode with simulated containers. Try it with `./bin/docker-tui --demo` — no Docker daemon required.*

[Quick start](#quick-start) · [Features](#features) · [Keyboard shortcuts](#keyboard-shortcuts) · [Usage guide](docs/usage.md) · [Development](#development)

## Features

- **Your Docker resources in one place.** Browse containers, images, volumes,
  networks, contexts, and disk usage. Follow relationships between resources.
- **Live metrics.** Watch CPU, memory, network traffic, and block I/O with colored
  Braille charts and per-container history.
- **Compose and network groups.** Collapse groups, filter resources, and focus
  on a single Compose project.
- **Everyday container actions.** Start, stop, restart, inspect, read logs, and
  open a shell. Deletion and pruning require typed confirmation.
- **Ports and storage at a glance.** See published port mappings and a disk usage
  breakdown for images, containers, volumes, and build cache.
- **Local or remote engines.** Switch Docker contexts inside the app while the
  Docker CLI handles connections and credentials.
- **An isolated demo.** Explore an animated sample environment without Docker.

## Quick start

You need **Go 1.24.2 or newer** and Git to build from source. Use a Unix terminal
with UTF-8 support; Linux and macOS have native CI checks. Windows is outside the
current scope.

```sh
git clone https://github.com/bbizic/docker-tui.git
cd docker-tui
go mod download
go build -trimpath -o bin/docker-tui ./cmd/docker-tui
./bin/docker-tui --demo
```

Demo mode never runs Docker commands. Press `?` for help or `q` to quit.

To work with your containers, install the **Docker CLI** (24+ recommended),
connect it to a Docker Engine, and run:

```sh
docker ps
./bin/docker-tui
```

Use a terminal at least **80×24** for a comfortable layout. Wider panes show more
resource details; taller panes show aggregate activity charts. A Nerd Font is
not required, but your font should include Unicode Braille characters.

## Usage

```sh
./bin/docker-tui --context my-remote-engine
./bin/docker-tui --interval 3s --shell /bin/bash
./bin/docker-tui --no-mouse
```

| Flag | Purpose | Default |
| --- | --- | --- |
| `--demo` | Use the isolated, animated demo engine | Off |
| `--context NAME` | Select a Docker context | Docker environment/current context |
| `--interval DURATION` | Set the metrics and log refresh interval; minimum `1s` | `1s` |
| `--shell PATH` | Choose the executable for container shell access | `sh` |
| `--no-mouse` | Disable mouse capture for terminal text selection | Mouse enabled |
| `--version` | Print the build version and exit | — |
| `--help` | Show command-line help | — |

The context picker changes the connection for this app only. SSH, TLS, and
credentials remain managed by the Docker CLI; `docker ps` should work for your
chosen connection before starting the app. Container shell access requires the
chosen shell to exist inside the container.

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| `1`–`6`, Tab / Shift+Tab | Switch resource views |
| `j` / `k`, arrows | Move through the list |
| `/`, Escape | Filter; clear a filter or close a detail view |
| `g`, Space | Change grouping; collapse or expand a group |
| Enter | Inspect or follow a resource relationship |
| `m`, `p` | Toggle metrics or container port details |
| `l`, `f` | Open logs; toggle following in the log view |
| `s`, `S`, `r` | Start, stop, restart a container |
| `e`, `d` | Open a container shell; inspect JSON |
| `D`, `:prune` | Delete or prune with typed confirmation |
| `R`, `?`, `q` | Refresh, help, quit |

Click tabs, rows, and action buttons, or scroll with the mouse wheel. In tmux,
enable mouse forwarding with `set -g mouse on` if needed.

See the [full navigation reference](docs/usage.md#navigation) for command aliases,
project scopes, and grouping behavior.

## Operating notes

- **Pruning covers the selected Docker context**, including resources outside
  the current filter. The confirmation shows the target and impact.
- Metrics and logs refresh every second by default; resource lists refresh
  every five seconds. Logs use polling and show the last 300 lines.
- CPU usage of 100% represents one core. Network and block I/O rates are derived
  from Docker's rounded counters. Block I/O is different from storage usage.
- Disk usage comes from `docker system df` and refreshes every 30 seconds while
  visible. Docker's size and reclaimable estimates can overlap.

Read more about [container ports](docs/usage.md#container-ports),
[disk usage](docs/usage.md#disk-usage), and
[layout and metrics](docs/usage.md#layout-and-metrics).

## Development

With Go and Make installed, run these commands from the repository root:

```sh
go mod download  # download pinned dependencies
make build       # compile bin/docker-tui
make demo        # run the simulated engine
make run         # run against your Docker connection
make fmt         # format Go code with gofmt
make check       # go vet, unit tests, and formatting check
make test        # full test suite with the race detector
```

Tests run without a Docker daemon. To run one test:

```sh
go test ./internal/ui -run '^TestDemoProgramEventLoop$' -v
```

The project follows the conventional Go layout:

| Path | Responsibility |
| --- | --- |
| `cmd/docker-tui/` | CLI flags, backend selection, and terminal lifecycle |
| `internal/docker/` | Docker CLI adapter, parsing, and isolated demo engine |
| `internal/ui/` | State, views, input handling, and metric charts |
| `assets/` | Editable logo artwork |
| `docs/` | Detailed usage and manual acceptance guidance |
| `third_party/termios/` | Licensed terminal dependency with an AIX compatibility patch |

Tests live beside their packages as `*_test.go`. Generated binaries go in the
ignored `bin/` directory. Formatting and checks are defined in the [Makefile](Makefile).

### Portability

The application has no C dependencies. CI runs native checks on Linux and macOS,
and cross-compiles for Linux, macOS, the BSDs, Solaris, illumos, and AIX. Build a
separate executable for each OS and architecture:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/docker-tui-linux-amd64 ./cmd/docker-tui
CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -o bin/docker-tui-freebsd-amd64 ./cmd/docker-tui
```

Cross-compilation does not establish runtime compatibility. Terminal input,
resizing, mouse forwarding, and shell handoff still need testing on each host.
TUIOS and Herdr compatibility are design targets, not certified integrations.

### Contributing

Issues and pull requests are welcome. Describe the behavior you want to change,
keep changes focused, and run `make check` and `make test` before submitting.
Include a terminal capture for visible interface changes and regression tests
for bug fixes. The [manual acceptance check](docs/usage.md#manual-acceptance-check)
covers terminal resizing, navigation, and Docker actions.

## Acknowledgements

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss), and
[Bubbles](https://github.com/charmbracelet/bubbles).
Input conventions draw on [k9s](https://k9scli.io/topics/commands/),
[TUIOS](https://tuios.dev/docs/keybindings), and
[Herdr](https://herdr.dev/docs/keyboard/).
