# Docker TUI

![Docker TUI — a whale carrying containers with a terminal prompt](assets/logo.svg)

A pane-friendly Docker control room: live activity charts, Compose and network
groups, k9s-style navigation, and mouse input. Written in Go with Bubble Tea v2,
Lip Gloss, and Bubbles. Windows is outside the current scope.

## Quick start

Install Go **1.24.2 or newer**, then run from this directory:

```sh
go mod tidy
make build
./bin/docker-tui --demo
./bin/docker-tui
```

Demo mode is animated and entirely isolated: it never runs Docker commands.
Real mode requires the Docker CLI (24+ recommended) and access to a local or
remote Docker Engine. Shell access also requires a shell inside the container.
If a fresh macOS Go installation is not yet on your PATH, open a new terminal
or add `/usr/local/go/bin` to your PATH.

```sh
./bin/docker-tui --context my-remote-engine
./bin/docker-tui --interval 3s --shell /bin/bash
./bin/docker-tui --no-mouse
```

Without `--context`, Docker's environment and current context choose the engine.
The context picker affects this app only; it never runs `docker context use`.
Remote authentication, SSH transport, TLS, and credentials remain managed by the
Docker CLI. Noninteractive connections should already work with `docker ps`.

## Navigation

| Input | Action |
| --- | --- |
| `1`–`6`, Tab / Shift+Tab | Containers, images, volumes, networks, contexts, disk usage |
| `:c`, `:img`, `:vol`, `:net`, `:ctx` | Jump to a resource; full plural names also work |
| `6`, `:disk`, `:df` | Disk usage dashboard; `R` refreshes, Escape returns |
| `/`, Escape | Filter the current list; clear filter and relationship scope |
| `j` / `k`, arrows, PgUp / PgDown | Navigate resources |
| `g` | Group by Compose project, network, or no grouping |
| Space | Collapse / expand the selected container's group; Enter also expands a collapsed group |
| `:project NAME`, `:all` | Scope containers to a Compose project; clear scope |
| Enter | Inspect a container; show containers using an image, volume, or network; select a context |
| `d` | Inspect the selected resource as JSON |
| `m` | Expand the selected container's metrics (engine totals on other tabs); press again to return |
| `p` | Show selected container's full port mappings; press again or Escape to return |
| `l`, `f` | Open logs; toggle follow within logs |
| `s`, `S`, `r`, `e` | Start, stop, restart, or open a container shell |
| `D`, `:prune` | Delete a resource or prune the current resource type; typed confirmation required |
| `R`, `?`, `q` | Refresh, help, quit (or close the current detail view) |

Click tabs, rows, and action buttons. Scroll lists and logs with the mouse wheel.
Click a Compose or network group header to collapse or expand it. Headers retain
the matching container count, including while filtering. Collapsed state survives
refreshes and tab changes, separately for each grouping and Docker context during
the current session. Collapsing a group only changes its display.
Use `--no-mouse` to allow normal terminal text selection. The app avoids the
common `Ctrl+B`, `Ctrl+P`, and Alt+arrow bindings of terminal pane managers.
In tmux, enable host mouse forwarding with `set -g mouse on` if needed.

## Container ports

Select a container to see its published ports directly below the resource tabs.
Press `p` or click **p ports** for the full, scrollable list of host addresses and
ports mapped to container ports/protocols. IPv4, IPv6, UDP, and port ranges are
preserved. Exposed ports without host bindings appear in a separate section.
The view updates with the container list; `R` refreshes immediately.

Wide lists include a **PUBLISHED PORTS** column, and the resource lens also shows
port mappings. Filter with `/8080` to find matching containers. Host addresses
refer to the selected Docker host, which may be remote. Containers using host
networking do not have separate Docker port mappings.

## Disk usage

Press `6` or click the **disk** tab for a colored breakdown of images, container
writable layers, local volumes, and build cache. A stacked bar compares category
sizes; individual cards show counts, sizes, and reclaimable portions. Small panes
use a compact table with bars. This view covers the selected Docker context,
independent of the resource filter or Compose scope.

Data comes from [`docker system df`](https://docs.docker.com/reference/cli/docker/system/df/)
and refreshes when opened, every 30 seconds while visible, or on `R`. Queries run
asynchronously with a timeout; failed refreshes retain the last successful report
and mark it stale. Demo mode supplies simulated storage data.

Sizes and reclaimable amounts are Docker's rounded estimates. Shared image and
build-cache layers can overlap, so the category sum is not an exact physical
total or a promise of space recovered by pruning. Host free space, bind mounts,
container logs/metadata, and caches in separate builders are not comprehensively
accounted for by this report. Missing measurements appear as `n/a`.

## Layout and metrics

An 80×24 pane keeps resource navigation, CPU/memory, and selected-container
network/disk rates visible. Wider panes add a resource lens with relationships;
taller panes add four aggregate activity charts. Press `m` for a dedicated
2×2 metrics dashboard with larger graphs, including in an 80×24 pane. Below 60×16, the app requests
a larger pane. UTF-8 and a modern terminal are recommended; a Nerd Font is not
required; the font should include Unicode Braille characters. Colors adapt to
the terminal through Bubble Tea's renderer.

The main dashboard has a shaded whale-and-terminal logo in the upper-right
header. It uses colored Unicode Braille, with a compact version for narrow panes
and a text fallback for very short panes. Detail pages keep their space for data.
The artwork is embedded in the executable; no terminal image protocol is needed.
Its editable source is `assets/terminal-mark.svg`. To regenerate the embedded
asset with librsvg: `rsvg-convert -w 440 -h 140 assets/terminal-mark.svg -o internal/ui/brand.png`.

Container rows use compact Braille CPU histories with two samples per cell.
The selected container's resource lens shows a taller chart with the same green
gradient, percentage axis, history duration, and visible peak as the main graphs.
CPU charts scale above 100% for multicore workloads; row charts are labeled
**CPU / AUTO** because each container scales to its visible history.

Resources refresh every five seconds. Metrics and the last 300 log lines refresh
every second by default; log following is polling, not a durable log stream.
Requests run asynchronously with timeouts, cancellation, and no overlapping polls
of the same type. Context switches discard late responses from the old engine.

CPU 100% represents one core. Memory follows Docker's working-set reporting.
Network and disk charts show rates derived from cumulative byte counters; rates
need two samples and reset when counters decrease. **Disk means block I/O, not
filesystem space usage.** CLI counters are rounded, so derived rates are
approximate. History holds 240 samples per running container.
Filled Braille plots show two samples per character and four vertical dots per
row, with color gradients, visible-window averages/peaks, and time-span labels.
Receive/send and disk read/write traces are mirrored around a shared scale.
CPU axes account for usage above one core; memory uses a container's limit when
available, while aggregate memory auto-scales without implying host capacity.
Missing rate samples remain gaps. Graphs advance on observed samples; animation
never invents measurements. Use `--interval 2s` for less frequent polling.
Network groups repeat containers that join multiple networks; aggregate metrics
count each container once. Bind mounts are not Docker volume resources.

Deletion is never forced. Pruning applies to the **whole selected context**,
including resources outside the visible filter: stopped containers, dangling
images, unused anonymous volumes, or unused custom networks. Confirmation names
the resource type, target context, and impact. Failed reads retain the last list,
show the error, and disable actions until the connection recovers.

## Development

```sh
make fmt       # gofmt
make check     # vet, tests, formatting check
make test      # tests with the race detector
make demo      # run the simulated engine
make build     # bin/docker-tui
```

The application uses the conventional Go layout:

- `cmd/docker-tui/`: flags, backend selection, terminal lifecycle.
- `internal/docker/`: CLI adapter, wire-format parsing, cancellable operations,
  and isolated demo engine. `Backend` is the boundary used by the UI.
- `internal/ui/`: event/state model, resource relationships, bounded metric
  history, responsive rendering, mouse hit regions, and keyboard commands.
- Tests live beside their packages as `*_test.go`; they need no Docker daemon.

Use `gofmt`, descriptive Go names, and focused behavioral tests. Changes to
polling should test stale responses and cancellation; layout changes should
test terminal cell widths and mouse coordinates. Avoid shell command strings:
Docker arguments are passed directly to `exec.Command`.

## Unix portability

The application has no C dependencies. It targets Unix terminals on Linux,
macOS, the BSDs, Solaris, illumos, and AIX; a remote Linux Docker engine can serve
hosts that cannot run a local engine. Build a binary for each OS/architecture;
one executable does not run across every Unix ABI.

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/docker-tui-linux-amd64 ./cmd/docker-tui
CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -o bin/docker-tui-freebsd-amd64 ./cmd/docker-tui
```

CI runs native tests on Linux and macOS and cross-compilation checks for the
Unix targets above. A small, licensed copy of the terminal window-size dependency
in `third_party/termios/` adds the missing AIX operation. Cross-compilation does
not establish runtime compatibility: terminal
input, mouse forwarding, shell handoff, and resizing need checks in each host.
TUIOS and Herdr compatibility is a design target, not yet a certified integration.

## Manual acceptance check

Run `--demo` in a standalone terminal and a tmux/TUIOS/Herdr pane. Resize through
80×24 and 120×36; switch every tab with keyboard and mouse; group by network;
open and scroll logs; cancel a deletion. With a disposable Docker container,
check start/stop/restart, shell return, log output, and deletion confirmation.
Switch contexts while a request is pending and verify the old list never returns.

Input conventions draw on [k9s](https://k9scli.io/topics/commands/),
[TUIOS](https://tuios.dev/docs/keybindings), and
[Herdr](https://herdr.dev/docs/keyboard/). Metrics follow
[Docker stats](https://docs.docker.com/reference/cli/docker/container/stats/).
