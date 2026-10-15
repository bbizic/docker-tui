package ui

const helpLogo = `              [_]
          [_][_][_]
   \_   .--------------.
    \__/   >_       o   \     DOCKER / TUI
     \__________________/    Your containers. In view.`

const helpText = `NAVIGATE
  1 / 2 / 3 / 4 / 5   Containers / images / volumes / networks / contexts
  6                    Disk usage: images, containers, volumes, build cache
  Tab / Shift+Tab      Next / previous resource
  ↑ ↓ or k j           Move selection; mouse wheel also moves selection
  Home / End           First / last resource
  PgUp / PgDown        Move a page
  /                    Filter names, IDs, images, projects, networks, ports
  Esc                  Clear filter and relationship scope; close a detail view
  g                    Group containers: Compose → network → flat
  Space                Collapse / expand the current Compose or network group
                       Enter also expands a collapsed group
  Enter                Inspect a container, or show a resource's containers
  d                    Inspect the selected resource as JSON
  m                    Detailed CPU / memory / RX-TX / disk graphs
                       Selected container, or engine totals on other tabs
  p                    Published ports for the selected container; p closes
                       Host bindings, protocols, ranges, and exposed-only ports

COMMANDS (press : then type)
  :containers  :c      Containers
  :images      :img    Images
  :volumes     :vol    Volumes
  :networks    :net    Networks
  :contexts    :ctx    Docker contexts; Enter connects within this app
  :disk        :df     Disk usage dashboard; R refreshes, Esc returns
  :project NAME       Scope containers to a Compose project
  :all                Clear project / relationship scope
  :prune              Prune the active resource type (typed confirmation)

CONTAINER ACTIONS
  l                    Logs: last 300 lines, refreshed at the metrics interval
  f                    Toggle auto-follow in logs; scrolling up pauses follow
  s / S / r            Start / stop / restart the selected container
  e                    Interactive shell; exit returns to the TUI
  D                    Delete selected resource (type DELETE to confirm)
  R                    Refresh resources and contexts
  ?                    This guide
  q / Ctrl+C           Quit (q closes a detail view first)

MOUSE
  Click a tab to switch resources, a row to select, or an action to run it.
  Click a group header to collapse / expand it. Counts follow the filter.
  Collapsed groups are remembered per Docker context for this session.
  Wheel scrolls resource lists and detail views. Use --no-mouse for native
  terminal selection. Host borders/title bars belong to tmux/TUIOS/Herdr.

METRICS & RELATIONSHIPS
  CPU 100% represents one core; multicore containers can exceed 100%.
  Memory uses Docker's working-set reporting. Disk means block I/O, not
  filesystem occupancy. Network/disk rates need two samples; counters reset
  on container restarts. Small panes keep metrics in the container rows.
  Wide panes show a resource lens; tall panes add filled Braille activity graphs.
  Container rows use Braille CPU histories with individual automatic scales.
  The resource lens adds a taller CPU chart with a scale, duration, and peak.
  m opens larger graphs even in compact panes; m or Esc returns to the list.
  Each graph cell shows two samples at four dots of vertical resolution per row.
  Network RX/TX and disk read/write mirror around a shared scale. CPU scales
  include multicore usage; aggregate memory auto-scales, not a host RAM limit.
  Charts hold up to 240 samples, showing the actual time span and visible peaks.
  Missing rate samples leave gaps; histories advance only when data arrives.
  Network grouping lists a container in every network it joins.
  Resource counts and metrics never double-count these repeated rows.

DISK USAGE (6)
  Colored segments compare Docker's reported category sizes.
  Each category shows retained (solid) and reclaimable (shaded) space.
  Containers means writable layers; local volumes hold persistent data.
  Shared image/cache layers can overlap, so the category sum is not an
  exact physical total. This report does not measure host disk capacity,
  bind-mounted directories, or all container log/metadata storage.
  Refreshes on opening and every 30 seconds while visible; R refreshes now.
  A failed refresh keeps the last report and marks it stale.

SAFETY & CONNECTIONS
  Deletion is never forced. Prune applies to the entire selected context,
  regardless of the visible filter. Read the confirmation before proceeding.
  Failed reads retain the previous list and show an error; actions are disabled
  while disconnected. Context switching never changes docker context use.
  --demo is entirely simulated and never executes Docker commands.
`
