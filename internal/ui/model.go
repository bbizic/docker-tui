package ui

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
)

type Options struct {
	Context, Shell string
	Demo, Mouse    bool
	Interval       time.Duration
}

type confirmation struct {
	Action                   docker.Action
	Name, Description, Token string
	Epoch                    int
}

type Model struct {
	backend        docker.Backend
	options        Options
	root, session  context.Context
	cancel         context.CancelFunc
	epoch, request int

	width, height                         int
	resource, grouping, screen            string
	filter, scopeKind, scopeID, scopeName string
	inputMode, input, previousFilter      string
	rows                                  []row
	collapsedGroups                       map[groupKey]bool
	cursor, offset                        int

	snapshot     docker.Snapshot
	contexts     []docker.Context
	metrics      map[string]*metric
	aggregate    metric
	connected    bool
	snapshotBusy bool
	statsBusy    bool
	logsBusy     bool
	actionBusy   bool
	lastSnapshot time.Time
	lastStats    time.Time
	lastLogs     time.Time
	now          time.Time
	disk         docker.DiskUsage
	diskBusy     bool
	diskErr      string
	lastDisk     time.Time

	err, statsErr, contextErr, notice string
	confirm                           *confirmation
	viewport                          viewport.Model
	detailTitle, logID                string
	metricID                          string
	portsID                           string
	follow                            bool
}

type tickMsg time.Time
type snapshotMsg struct {
	Epoch int
	Data  docker.Snapshot
	Err   error
}
type statsMsg struct {
	Epoch int
	Data  []docker.Stats
	Err   error
}
type contextsMsg struct {
	Data []docker.Context
	Err  error
}
type contentMsg struct {
	Epoch, Request int
	Content        string
	Err            error
}
type actionMsg struct {
	Epoch int
	Verb  string
	Err   error
}
type shellMsg struct{ Err error }

func New(ctx context.Context, backend docker.Backend, options Options) *Model {
	if options.Interval < time.Second {
		options.Interval = time.Second
	}
	if options.Shell == "" {
		options.Shell = "sh"
	}
	session, cancel := context.WithCancel(ctx)
	return &Model{backend: backend, options: options, root: ctx, session: session, cancel: cancel,
		width: 80, height: 24, resource: "container", grouping: "compose", screen: "resources",
		metrics: make(map[string]*metric), viewport: viewport.New(viewport.WithWidth(76), viewport.WithHeight(16)),
		collapsedGroups: make(map[groupKey]bool),
		now:             time.Now(), notice: "Connecting to Docker…  ·  ? help"}
}

func tick() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(tick(), m.loadSnapshot(), m.loadStats(), m.loadContexts())
}

func (m *Model) loadSnapshot() tea.Cmd {
	m.snapshotBusy = true
	m.lastSnapshot = time.Now()
	backend, ctx, name, epoch := m.backend, m.session, m.options.Context, m.epoch
	return func() tea.Msg {
		data, err := backend.Snapshot(ctx, name)
		return snapshotMsg{epoch, data, err}
	}
}

func (m *Model) loadStats() tea.Cmd {
	m.statsBusy = true
	m.lastStats = time.Now()
	backend, ctx, name, epoch := m.backend, m.session, m.options.Context, m.epoch
	return func() tea.Msg {
		data, err := backend.Stats(ctx, name)
		return statsMsg{epoch, data, err}
	}
}

func (m *Model) loadContexts() tea.Cmd {
	backend, ctx := m.backend, m.root
	return func() tea.Msg {
		data, err := backend.Contexts(ctx)
		return contextsMsg{data, err}
	}
}

func (m *Model) loadContent(logs bool, kind, id string) tea.Cmd {
	backend, ctx, name := m.backend, m.session, m.options.Context
	epoch, request := m.epoch, m.request
	if logs {
		m.logsBusy = true
		m.lastLogs = time.Now()
	}
	return func() tea.Msg {
		var content string
		var err error
		if logs {
			content, err = backend.Logs(ctx, name, id)
		} else {
			content, err = backend.Inspect(ctx, name, kind, id)
		}
		return contentMsg{epoch, request, content, err}
	}
}

func (m *Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	defer func() {
		m.viewport.SetWidth(max(1, m.width-4))
		m.viewport.SetHeight(max(1, m.bodyHeight()-2))
		if m.screen == "ports" {
			switch message.(type) {
			case snapshotMsg, tea.WindowSizeMsg:
				m.refreshPortsView()
			}
		}
		m.keepVisible()
	}()
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
	case tickMsg:
		m.now = time.Time(msg)
		commands := []tea.Cmd{tick()}
		if !m.snapshotBusy && !m.actionBusy && m.now.Sub(m.lastSnapshot) >= 5*time.Second {
			commands = append(commands, m.loadSnapshot())
		}
		if !m.statsBusy && m.now.Sub(m.lastStats) >= m.options.Interval {
			commands = append(commands, m.loadStats())
		}
		if m.screen == "logs" && !m.logsBusy && m.now.Sub(m.lastLogs) >= m.options.Interval {
			commands = append(commands, m.loadContent(true, "container", m.logID))
		}
		if m.screen == "disk" && !m.diskBusy && m.now.Sub(m.lastDisk) >= 30*time.Second {
			commands = append(commands, m.loadDiskUsage())
		}
		return m, tea.Batch(commands...)
	case diskUsageMsg:
		if msg.Epoch != m.epoch {
			return m, nil
		}
		m.diskBusy = false
		if msg.Err != nil {
			m.diskErr = clean(msg.Err.Error())
		} else {
			m.disk, m.diskErr = msg.Data, ""
		}
	case snapshotMsg:
		if msg.Epoch != m.epoch {
			return m, nil
		}
		m.snapshotBusy = false
		if msg.Err != nil {
			m.connected = false
			m.err = clean(msg.Err.Error())
			return m, nil
		}
		m.connected, m.err = true, ""
		m.snapshot = msg.Data
		m.rebuild()
		if strings.HasPrefix(m.notice, "Connecting") {
			m.notice = "Ready  ·  : commands  / filter  ? help"
		}
	case statsMsg:
		if msg.Epoch != m.epoch {
			return m, nil
		}
		m.statsBusy = false
		if msg.Err != nil {
			m.statsErr = clean(msg.Err.Error())
			return m, nil
		}
		m.statsErr = ""
		active := make(map[string]*metric)
		var total docker.Stats
		var rx, tx, read, write float64
		ready := false
		for _, sample := range msg.Data {
			if sample.At.After(total.At) {
				total.At = sample.At
			}
			item := m.metrics[sample.ID]
			if item == nil {
				item = &metric{}
			}
			item.add(sample)
			active[sample.ID] = item
			total.CPU += sample.CPU
			total.MemoryUsed += sample.MemoryUsed
			total.NetRX += sample.NetRX
			total.NetTX += sample.NetTX
			total.BlockRead += sample.BlockRead
			total.BlockWrite += sample.BlockWrite
			rx += item.RX
			tx += item.TX
			read += item.Read
			write += item.Write
			ready = ready || item.RateReady
		}
		m.metrics = active
		if total.At.IsZero() {
			total.At = time.Now()
		}
		m.aggregate.RX, m.aggregate.TX, m.aggregate.Read, m.aggregate.Write = rx, tx, read, write
		m.aggregate.RateReady = ready
		m.aggregate.record(total)
	case contextsMsg:
		if msg.Err != nil {
			m.contextErr = clean(msg.Err.Error())
		} else {
			m.contexts, m.contextErr = msg.Data, ""
		}
		m.rebuild()
	case contentMsg:
		if msg.Epoch != m.epoch || msg.Request != m.request {
			return m, nil
		}
		m.logsBusy = false
		content := cleanMultiline(msg.Content)
		if msg.Err != nil {
			content = "Unable to load content\n\n" + cleanMultiline(msg.Err.Error())
		}
		if content == "" {
			content = "No output yet."
		}
		m.viewport.SetContent(content)
		if m.screen == "logs" && m.follow {
			m.viewport.GotoBottom()
		}
	case actionMsg:
		if msg.Epoch != m.epoch {
			return m, nil
		}
		m.actionBusy = false
		if msg.Err != nil {
			m.notice = "Action failed: " + clean(msg.Err.Error())
		} else {
			m.notice = msg.Verb + " completed"
		}
		m.lastSnapshot = time.Time{}
		if !m.snapshotBusy {
			return m, m.loadSnapshot()
		}
	case shellMsg:
		if msg.Err != nil {
			m.notice = "Shell: " + clean(msg.Err.Error())
		} else {
			m.notice = "Shell closed"
		}
		m.lastSnapshot = time.Time{}
	case tea.KeyPressMsg:
		return m, m.key(msg)
	case tea.PasteMsg:
		if m.inputMode != "" {
			m.input = limitInput(m.input + clean(msg.Content))
			m.updateFilter()
		}
	case tea.MouseClickMsg:
		if m.options.Mouse && msg.Button == tea.MouseLeft {
			return m, m.click(msg.X, msg.Y)
		}
	case tea.MouseWheelMsg:
		if m.screen == "metrics" || m.screen == "disk" {
			return m, nil
		}
		if !m.options.Mouse || m.confirm != nil || m.inputMode != "" {
			return m, nil
		}
		if m.screen == "resources" {
			if msg.Button == tea.MouseWheelUp {
				m.move(-3)
			} else if msg.Button == tea.MouseWheelDown {
				m.move(3)
			}
		} else {
			m.follow = false
			var command tea.Cmd
			m.viewport, command = m.viewport.Update(msg)
			return m, command
		}
	}
	return m, nil
}

func (m *Model) key(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		m.cancel()
		return tea.Quit
	}
	if m.inputMode != "" {
		switch key {
		case "esc":
			if m.inputMode == "filter" {
				m.filter = m.previousFilter
				m.rebuild()
			}
			m.inputMode, m.input, m.confirm = "", "", nil
		case "enter":
			return m.submit()
		case "backspace":
			runes := []rune(m.input)
			if len(runes) > 0 {
				m.input = string(runes[:len(runes)-1])
			}
		case "ctrl+u":
			m.input = ""
		default:
			if msg.Text != "" {
				m.input = limitInput(m.input + clean(msg.Text))
			}
		}
		m.updateFilter()
		return nil
	}
	if m.screen == "disk" {
		switch key {
		case "R":
			return m.loadDiskUsage()
		case "1", "2", "3", "4", "5":
			return m.activateTab(resourceKinds[int(key[0]-'1')])
		case "tab", "shift+tab":
			return m.cycleTab(key == "shift+tab")
		}
	}
	if m.screen != "resources" {
		if m.screen == "ports" && key == "R" {
			if !m.snapshotBusy {
				return m.loadSnapshot()
			}
			return nil
		}
		if m.screen == "ports" && key == "p" {
			m.screen = "resources"
			return nil
		}
		if m.screen == "metrics" && key == "m" {
			m.screen = "resources"
			return nil
		}
		switch key {
		case "esc", "q":
			m.screen, m.logID = "resources", ""
			m.request++
			m.logsBusy = false
			return nil
		case "f":
			if m.screen == "logs" {
				m.follow = !m.follow
				if m.follow {
					m.viewport.GotoBottom()
				}
			}
			return nil
		default:
			if m.screen == "metrics" || m.screen == "disk" {
				return nil
			}
			if key == "up" || key == "k" || key == "pgup" || key == "home" {
				m.follow = false
			}
			var command tea.Cmd
			m.viewport, command = m.viewport.Update(msg)
			return command
		}
	}
	switch key {
	case "q":
		m.cancel()
		return tea.Quit
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "pgdown":
		m.move(m.tableCapacity())
	case "pgup":
		m.move(-m.tableCapacity())
	case "home":
		m.cursor = -1
		m.move(1)
	case "end":
		m.cursor = len(m.rows)
		m.move(-1)
	case "1", "2", "3", "4", "5", "6":
		return m.activateTab(resourceKinds[int(key[0]-'1')])
	case "tab", "shift+tab":
		return m.cycleTab(key == "shift+tab")
	case ":":
		m.inputMode, m.input = "command", ""
	case "/":
		m.inputMode, m.input, m.previousFilter = "filter", m.filter, m.filter
	case "esc":
		m.filter, m.scopeKind, m.scopeID, m.scopeName = "", "", "", ""
		m.rebuild()
	case "g":
		switch m.grouping {
		case "compose":
			m.grouping = "network"
		case "network":
			m.grouping = "none"
		default:
			m.grouping = "compose"
		}
		m.rebuild()
	case "space":
		m.toggleGroup()
	case "enter":
		return m.enter()
	case "d":
		return m.openInspect()
	case "m":
		m.openMetrics()
	case "p":
		m.openPorts()
	case "l":
		return m.openLogs()
	case "s":
		return m.action("start")
	case "S":
		return m.action("stop")
	case "r":
		return m.action("restart")
	case "D":
		return m.action("rm")
	case "e":
		return m.shell()
	case "?":
		m.openHelp()
	case "R":
		commands := []tea.Cmd{m.loadContexts()}
		if !m.snapshotBusy {
			commands = append(commands, m.loadSnapshot())
		}
		return tea.Batch(commands...)
	}
	return nil
}

func limitInput(value string) string {
	runes := []rune(value)
	return string(runes[:min(len(runes), 256)])
}

func (m *Model) updateFilter() {
	if m.inputMode == "filter" {
		m.filter = m.input
		m.rebuild()
	}
}

func (m *Model) submit() tea.Cmd {
	mode, input := m.inputMode, strings.TrimSpace(m.input)
	if mode == "confirm" {
		if m.confirm == nil {
			return nil
		}
		if input != m.confirm.Token {
			m.notice = "Type " + m.confirm.Token + " exactly to confirm"
			return nil
		}
		if m.confirm.Epoch != m.epoch {
			m.confirm, m.inputMode = nil, ""
			return nil
		}
		action := m.confirm.Action
		m.confirm, m.inputMode, m.input = nil, "", ""
		return m.runAction(action)
	}
	m.inputMode, m.input = "", ""
	if mode == "filter" {
		return nil
	}
	switch input {
	case "c", "co", "containers":
		m.switchResource("container")
	case "i", "img", "images":
		m.switchResource("image")
	case "v", "vol", "volumes":
		m.switchResource("volume")
	case "n", "net", "networks":
		m.switchResource("network")
	case "ctx", "contexts":
		m.switchResource("context")
	case "disk", "df":
		return m.openDisk()
	case "q", "quit":
		m.cancel()
		return tea.Quit
	case "help":
		m.openHelp()
	case "prune":
		return m.action("prune")
	case "project", "all":
		m.scopeKind, m.scopeID, m.scopeName = "", "", ""
		m.rebuild()
	default:
		if strings.HasPrefix(input, "project ") {
			m.switchResource("container")
			m.scopeKind, m.scopeID = "project", strings.TrimSpace(strings.TrimPrefix(input, "project "))
			m.scopeName = m.scopeID
			m.rebuild()
		} else {
			m.notice = "Unknown command: " + clean(input) + "  ·  ? lists commands"
		}
	}
	return nil
}

func (m *Model) switchResource(kind string) {
	m.screen = "resources"
	m.resource, m.filter, m.scopeKind, m.scopeID, m.scopeName = kind, "", "", "", ""
	m.cursor, m.offset = 0, 0
	m.rebuild()
}

func (m *Model) enter() tea.Cmd {
	if item, ok := m.focused(); ok && item.Heading {
		m.toggleGroup()
		return nil
	}
	item, ok := m.selected()
	if !ok {
		return nil
	}
	if m.resource == "context" {
		return m.switchContext(item.ID)
	}
	if m.resource == "container" {
		return m.openInspect()
	}
	kind := m.resource
	m.switchResource("container")
	m.scopeKind, m.scopeID, m.scopeName = kind, item.ID, item.Name
	m.rebuild()
	return nil
}

func (m *Model) switchContext(name string) tea.Cmd {
	if m.actionBusy {
		m.notice = "Wait for the current action before switching contexts"
		return nil
	}
	m.cancel()
	m.session, m.cancel = context.WithCancel(m.root)
	m.epoch++
	m.request++
	m.options.Context = name
	m.snapshot, m.aggregate = docker.Snapshot{}, metric{}
	m.metrics = make(map[string]*metric)
	m.disk, m.diskBusy, m.diskErr, m.lastDisk = docker.DiskUsage{}, false, "", time.Time{}
	m.connected, m.snapshotBusy, m.statsBusy, m.logsBusy = false, false, false, false
	m.err, m.statsErr = "", ""
	m.notice = "Connecting to " + clean(name) + "…"
	m.switchResource("container")
	return tea.Batch(m.loadSnapshot(), m.loadStats())
}

func (m *Model) openInspect() tea.Cmd {
	item, ok := m.selected()
	if !ok || m.resource == "context" {
		return nil
	}
	m.screen, m.detailTitle = "inspect", "INSPECT / "+clean(item.Name)
	m.request++
	m.viewport.SetContent("Loading inspection…")
	m.viewport.GotoTop()
	return m.loadContent(false, m.resource, item.ID)
}

func (m *Model) openLogs() tea.Cmd {
	item, ok := m.selected()
	if !ok || m.resource != "container" {
		m.notice = "Select a container to view logs"
		return nil
	}
	m.screen, m.detailTitle, m.logID, m.follow = "logs", "LOGS / "+clean(item.Name), item.ID, true
	m.request++
	m.viewport.SetContent("Loading logs…")
	m.viewport.GotoTop()
	return m.loadContent(true, "container", item.ID)
}

func (m *Model) shell() tea.Cmd {
	item, ok := m.selected()
	if !ok || m.resource != "container" || item.State != "running" {
		m.notice = "Select a running container to open a shell"
		return nil
	}
	if !m.connected || m.actionBusy {
		m.notice = "Engine unavailable or action still running"
		return nil
	}
	command, err := m.backend.Shell(m.options.Context, item.ID, m.options.Shell)
	if err != nil {
		m.notice = clean(err.Error())
		return nil
	}
	return tea.ExecProcess(command, func(err error) tea.Msg { return shellMsg{err} })
}

func (m *Model) action(verb string) tea.Cmd {
	if m.resource == "context" {
		return nil
	}
	if !m.connected || m.actionBusy {
		m.notice = "Engine unavailable or action still running"
		return nil
	}
	item, ok := m.selected()
	if !ok && verb != "prune" {
		return nil
	}
	if verb != "rm" && verb != "prune" && m.resource != "container" {
		m.notice = "This action requires a container"
		return nil
	}
	action := docker.Action{Kind: m.resource, Verb: verb, ID: item.ID}
	if verb == "rm" || verb == "prune" {
		description := "Remove this " + m.resource + ". Docker will reject resources still in use."
		token, name := "DELETE", item.Name
		if verb == "prune" {
			action.ID = ""
			token, name = "PRUNE", "all eligible "+plural(m.resource)
			description = map[string]string{"container": "Remove ALL stopped containers, including their writable data.", "image": "Remove ALL dangling images unused by containers.", "volume": "Remove ALL unused anonymous local volumes and their data.", "network": "Remove ALL unused custom networks."}[m.resource]
			description += " Applies to the entire context, ignoring filters."
		}
		m.confirm = &confirmation{action, name, description, token, m.epoch}
		m.inputMode, m.input = "confirm", ""
		return nil
	}
	return m.runAction(action)
}

func (m *Model) runAction(action docker.Action) tea.Cmd {
	if !m.connected || m.actionBusy {
		m.notice = "Engine unavailable or action still running"
		return nil
	}
	m.actionBusy, m.notice = true, "Running "+action.Verb+"…"
	backend, ctx, name, epoch := m.backend, m.session, m.options.Context, m.epoch
	return func() tea.Msg { return actionMsg{epoch, action.Verb, backend.Act(ctx, name, action)} }
}

func (m *Model) openHelp() {
	m.screen, m.detailTitle = "help", "FIELD GUIDE / keyboard + mouse"
	m.viewport.SetContent(strings.Join(brandLines(44), "\n") + "\n\n" + helpText)
	m.viewport.GotoTop()
}

func (m *Model) contextName() string {
	if m.options.Demo {
		return "demo"
	}
	if m.options.Context != "" {
		return clean(m.options.Context)
	}
	for _, item := range m.contexts {
		if item.Current {
			return clean(item.Name) + " (env)"
		}
	}
	return "Docker environment"
}

func plural(kind string) string { return kind + "s" }

var _ tea.Model = (*Model)(nil)
