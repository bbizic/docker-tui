package ui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	background    = lipgloss.Color("#10151F")
	panel         = lipgloss.Color("#151D2B")
	foreground    = lipgloss.Color("#D6E2F0")
	muted         = lipgloss.Color("#8B9BB4")
	border        = lipgloss.Color("#34435B")
	cyan          = lipgloss.Color("#5DE4C7")
	blue          = lipgloss.Color("#77B7FF")
	violet        = lipgloss.Color("#BDA4FF")
	amber         = lipgloss.Color("#FFCA80")
	red           = lipgloss.Color("#FF7B90")
	baseStyle     = lipgloss.NewStyle().Foreground(foreground).Background(background)
	mutedStyle    = lipgloss.NewStyle().Foreground(muted).Background(background)
	accentStyle   = lipgloss.NewStyle().Foreground(cyan).Background(background).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(cyan).Background(lipgloss.Color("#233847")).Bold(true)
)

func cleanMultiline(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(value))
}

func clean(value string) string {
	return strings.NewReplacer("\n", " ", "\t", " ").Replace(cleanMultiline(value))
}

func fit(value string, width int) string {
	if width <= 0 {
		return ""
	}
	value = ansi.Truncate(value, width, "…")
	return value + strings.Repeat(" ", max(0, width-ansi.StringWidth(value)))
}

func intLabel(value int) string { return fmt.Sprintf("%d", value) }

func frame(title string, lines []string, width, height int, focused bool) string {
	if width < 2 || height < 2 {
		return ""
	}
	color := border
	if focused {
		color = cyan
	}
	edge := lipgloss.NewStyle().Foreground(color).Background(background)
	title = "─ " + clean(title) + " "
	title = ansi.Truncate(title, width-2, "…")
	top := edge.Render("╭" + title + strings.Repeat("─", width-2-ansi.StringWidth(title)) + "╮")
	result := []string{top}
	for i := 0; i < height-2; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		result = append(result, edge.Render("│")+baseStyle.Render(fit(line, width-2))+edge.Render("│"))
	}
	result = append(result, edge.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return strings.Join(result, "\n")
}

func (m *Model) headerHeight() int {
	if height := m.metricCardHeight(); height > 0 {
		return m.navigationHeight() + height + 1
	}
	return m.navigationHeight()
}

func (m *Model) bodyHeight() int    { return max(4, m.height-m.headerHeight()-3) }
func (m *Model) tableCapacity() int { return max(1, m.bodyHeight()-3) }

func (m *Model) tableWidth() int {
	if m.width >= 116 {
		return m.width - min(44, m.width/3) - 1
	}
	return m.width
}

type zone struct {
	X, Y, W, H int
	Action     string
	Index      int
}

func (m *Model) View() tea.View {
	content, _ := m.render()
	view := tea.NewView(content)
	view.AltScreen = true
	if m.options.Mouse {
		view.MouseMode = tea.MouseModeCellMotion
	}
	view.BackgroundColor = background
	view.ForegroundColor = foreground
	return view
}

func (m *Model) render() (string, []zone) {
	if m.width < 60 || m.height < 16 {
		lines := []string{"DOCKER / TUI", "Resize to at least 60 × 16.", "80 × 24 recommended.  q quit"}
		for i := range lines {
			lines[i] = baseStyle.Render(fit(lines[i], m.width))
		}
		return strings.Join(lines[:min(len(lines), m.height)], "\n"), nil
	}
	var zones []zone
	mode := "LIVE"
	if m.options.Demo {
		mode = "DEMO"
	}
	state := "● " + mode
	if !m.connected {
		state = "○ OFFLINE"
	}
	if m.snapshotBusy || m.statsBusy || m.actionBusy {
		frames := []string{"◐", "◓", "◑", "◒"}
		state = frames[int((m.now.UnixMilli()/250)%int64(len(frames)))] + " " + mode
	}
	brandWidth, brandHeight := m.brandSize()
	headerWidth := m.width
	if brandWidth > 0 {
		headerWidth -= brandWidth + 3
	}
	lines := make([]string, m.navigationHeight())
	for index := range lines {
		width := m.width
		if index < brandHeight {
			width = headerWidth
		}
		lines[index] = baseStyle.Render(strings.Repeat(" ", width))
	}
	left := " " + state + "  " + m.now.Format("15:04:05") + "  / " + m.contextName()
	lines[0] = accentStyle.Render(fit(left, headerWidth))
	if brandWidth == 0 {
		right := " >_ DOCKER / TUI "
		lines[0] = mutedStyle.Render(fit(left, m.width-ansi.StringWidth(right))) + accentStyle.Render(right)
	}
	breadcrumb := " engine / " + m.contextName() + " / " + plural(m.resource)
	if m.scopeKind != "" {
		breadcrumb += " / " + clean(m.scopeName)
	}
	if m.filter != "" {
		breadcrumb += "   filter: " + clean(m.filter)
	}
	if m.screen == "disk" {
		breadcrumb = " engine / " + m.contextName() + " / disk usage"
	}
	lines[1] = mutedStyle.Render(fit(breadcrumb, headerWidth))
	tabWidth := m.width
	if brandHeight == 8 {
		tabWidth = headerWidth
	}
	var tabs string
	for i, kind := range resourceKinds {
		name := plural(kind)
		if kind == "disk" {
			name = "disk"
		}
		label := fmt.Sprintf(" %d %s ", i+1, name)
		if tabWidth < 76 {
			label = fmt.Sprintf(" %d %s ", i+1, []string{"ctrs", "images", "vols", "nets", "ctx", "disk"}[i])
		}
		x := ansi.StringWidth(tabs)
		style := mutedStyle
		if (m.resource == kind && m.screen != "disk") || (kind == "disk" && m.screen == "disk") {
			style = selectedStyle
		}
		tabs += style.Render(label) + " "
		zones = append(zones, zone{x, m.tabRow(), ansi.StringWidth(label), 1, kind, 0})
	}
	lines[m.tabRow()] = baseStyle.Render(fit(tabs, tabWidth))
	summaryRow := m.tabRow() + 1
	if m.screen == "metrics" {
		lines[summaryRow] = accentStyle.Render(fit(" "+m.detailTitle, tabWidth))
	} else if item, ok := m.selected(); m.screen == "resources" && m.resource == "container" && ok {
		prefix := " PORTS · p details  "
		lines[summaryRow] = accentStyle.Render(prefix) + baseStyle.Render(fit(mappedPortsSummary(item.Ports), tabWidth-ansi.StringWidth(prefix)))
	}
	if brandWidth > 0 {
		for index, line := range brandLines(brandWidth) {
			lines[index] = fit(lines[index], headerWidth) + baseStyle.Render("   ") + line
		}
	}
	if m.metricCardHeight() > 0 {
		lines = append(lines, m.metricCards(), baseStyle.Render(strings.Repeat(" ", m.width)))
	}
	var body string
	if m.confirm != nil {
		body = m.confirmView()
	} else if m.screen == "metrics" {
		body = m.metricsView()
	} else if m.screen == "disk" {
		body = m.diskView()
	} else if m.screen != "resources" {
		title := m.detailTitle
		if m.screen == "logs" {
			if m.follow {
				title += " / FOLLOW"
			} else {
				title += " / SCROLL"
			}
		}
		view := m.viewport
		view.SetWidth(max(1, m.width-4))
		view.SetHeight(max(1, m.bodyHeight()-2))
		body = frame(title, strings.Split(view.View(), "\n"), m.width, m.bodyHeight(), true)
	} else {
		body = m.tableView()
		if m.tableWidth() < m.width {
			body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", m.inspectorView(m.width-m.tableWidth()-1))
		}
		for index := m.offset; index < len(m.rows) && index < m.offset+m.tableCapacity(); index++ {
			action := "row"
			if m.rows[index].Heading {
				action = "group"
			}
			zones = append(zones, zone{1, m.headerHeight() + 2 + index - m.offset, m.tableWidth() - 2, 1, action, index})
		}
	}
	lines = append(lines, body)
	var buttons string
	button := func(label, action string) {
		x := ansi.StringWidth(buttons)
		if x+ansi.StringWidth(label)+2 > m.width {
			return
		}
		buttons += lipgloss.NewStyle().Foreground(blue).Background(panel).Render(" "+label+" ") + " "
		zones = append(zones, zone{x, m.height - 3, ansi.StringWidth(label) + 2, 1, action, 0})
	}
	if m.confirm != nil {
		button("Enter confirm", "confirm")
		button("Esc cancel", "cancel")
	} else if m.screen != "resources" {
		button("Esc back", "back")
		if m.screen == "disk" {
			button("R refresh", "disk-refresh")
		}
		if m.screen == "ports" {
			button("R refresh", "ports-refresh")
		}
		if m.screen == "logs" {
			button("f follow", "follow")
		}
	} else {
		button("Enter open", "enter")
		if m.resource == "container" {
			button("p ports", "ports")
		}
		if m.resource == "container" && m.grouping != "none" {
			button("Space group", "group-toggle")
		}
		button("m metrics", "metrics")
		if m.resource == "container" {
			button("l logs", "logs")
			button("s start", "start")
			button("S stop", "stop")
			button("r restart", "restart")
			button("e shell", "shell")
		} else if m.resource != "context" {
			button("d inspect", "inspect")
		}
		button("? help", "help")
	}
	lines = append(lines, baseStyle.Render(fit(buttons, m.width)))
	status, statusStyle := m.notice, mutedStyle
	if m.err != "" {
		status, statusStyle = "ENGINE: "+m.err, lipgloss.NewStyle().Foreground(red).Background(background)
	}
	if m.resource == "context" && m.contextErr != "" {
		status = "CONTEXTS: " + m.contextErr
	}
	if m.err == "" && m.statsErr != "" {
		status = "METRICS STALE: " + m.statsErr
	}
	if m.screen == "disk" {
		status = "Updated " + m.disk.At.Format("15:04:05") + "  · automatic refresh every 30s"
		if m.diskBusy {
			status = "Measuring disk usage…  · previous results stay visible"
		}
		if m.diskErr != "" {
			status = "DISK UNAVAILABLE: " + m.diskErr
			if !m.disk.At.IsZero() {
				status = "DISK STALE (" + m.disk.At.Format("15:04:05") + "): " + m.diskErr
			}
		}
	}
	if m.inputMode != "" {
		prefix := map[string]string{"filter": "/", "command": ":", "confirm": "confirm > "}[m.inputMode]
		status = prefix + m.input + "▏"
		statusStyle = accentStyle
	}
	lines = append(lines, statusStyle.Render(fit(" "+status, m.width)))
	hint := " :resource  /filter  g group  D delete  R refresh  ? help  q quit"
	if m.screen == "resources" && m.resource == "container" && m.tableWidth() == m.width {
		if item, ok := m.selected(); ok {
			if sample := m.metrics[item.ID]; sample != nil && sample.RateReady && item.State == "running" {
				hint = " " + strings.TrimSpace(fit(clean(item.Name), 16)) + "  NET " + bytesLabel(sample.RX+sample.TX) + "/s  DISK " + bytesLabel(sample.Read+sample.Write) + "/s  · ? help"
			}
		}
	}
	if m.inputMode == "command" {
		hint = " :containers :images :volumes :networks :contexts :disk :prune"
	}
	if m.inputMode == "confirm" {
		hint = " Type " + m.confirm.Token + " and press Enter. Esc cancels."
	}
	if m.screen == "metrics" {
		hint = " Two samples per cell · scales auto-range · m / Esc back · q back"
	}
	if m.screen == "logs" {
		hint = " Last 300 lines · refreshed every " + m.options.Interval.String() + " · ↑/↓ scroll · f follow · Esc back"
	}
	if m.screen == "disk" {
		hint = " █ retained  ▒ reclaimable  · R refresh  · Esc back"
	}
	if m.screen == "ports" {
		hint = " ↑/↓ scroll  · R refresh  · p / Esc back"
	}
	lines = append(lines, mutedStyle.Render(fit(hint, m.width)))
	return strings.Join(lines, "\n"), zones
}

func (m *Model) tableView() string {
	w := m.tableWidth() - 2
	title := strings.ToUpper(plural(m.resource))
	if m.resource == "container" {
		title += " / " + m.grouping
	}
	if m.scopeKind != "" {
		title += " / " + clean(m.scopeName)
	}
	heading := "  " + fit("NAME", max(12, w-28)) + fit("TYPE / SIZE", 15) + "LINKS"
	if m.resource == "container" {
		heading = m.containerLine(row{Name: "NAME", State: "STATE"}, true, w)
	}
	if m.resource == "context" {
		heading = "  " + fit("CONTEXT", 22) + "ENDPOINT"
	}
	lines := []string{mutedStyle.Render(fit(heading, w))}
	if len(m.rows) == 0 {
		message := "No matching " + plural(m.resource) + "."
		if m.snapshot.At.IsZero() && m.resource != "context" {
			message = "Connecting to Docker…"
			if m.err != "" {
				message = "Engine unavailable. Retrying automatically."
			}
		}
		lines = append(lines, "", "  "+message)
		if m.err != "" {
			lines = append(lines, wrap("  "+m.err, w)...)
			lines = append(lines, "", "  Check Docker, or run docker-tui --demo.")
		}
		if m.filter != "" || m.scopeKind != "" {
			lines = append(lines, "  Esc clears the filter and scope.")
		}
	}
	for index := m.offset; index < len(m.rows) && index < m.offset+m.tableCapacity(); index++ {
		item := m.rows[index]
		if item.Heading {
			marker := "▾"
			if item.Collapsed {
				marker = "▸"
			}
			style := lipgloss.NewStyle().Foreground(violet)
			if index == m.cursor {
				style = selectedStyle
			}
			lines = append(lines, style.Render(fit(" "+marker+" "+clean(item.Name)+"  · "+item.Extra+" containers", w)))
			continue
		}
		var line string
		if m.resource == "container" {
			line = m.containerLine(item, false, w)
		} else if m.resource == "context" {
			mark := "  "
			if item.State == "active" {
				mark = "● "
			}
			line = mark + fit(clean(item.Name), 22) + clean(item.Extra)
		} else {
			line = "  " + fit(clean(item.Name), max(12, w-28)) + fit(clean(item.Extra), 15) + intLabel(len(m.related(item)))
		}
		if index == m.cursor {
			line = selectedStyle.Render(fit("› "+strings.TrimPrefix(line, "  "), w))
		} else {
			line = baseStyle.Render(fit(line, w))
		}
		lines = append(lines, line)
	}
	return frame(title, lines, m.tableWidth(), m.bodyHeight(), true)
}

func (m *Model) containerLine(item row, heading bool, width int) string {
	nameWidth := max(12, width-47)
	portsWidth := 0
	if width >= 96 {
		portsWidth = 30
		nameWidth -= portsWidth
	}
	state := item.State
	cpu, mem, graph := "—", "—", ""
	if sample := m.metrics[item.ID]; sample != nil && item.State == "running" {
		cpu, mem = fmt.Sprintf("%.1f%%", sample.Sample.CPU), bytesLabel(sample.Sample.MemoryUsed)
		values := visibleHistory(sample.CPU, 12)
		_, peak := summary(values)
		graph = lipgloss.NewStyle().Foreground(cpuColors.High).Render(brailleGraph(values, 12, 1, graphCeiling(peak, 100), false)[0])
	}
	if heading {
		cpu, mem, graph = "CPU", "MEMORY", "CPU / AUTO"
	}
	line := "  " + fit(clean(item.Name), nameWidth) + fit(state, 9) + fit(cpu, 8) + fit(mem, 12) + fit(graph, 12)
	if portsWidth > 0 {
		ports := mappedPortsSummary(item.Ports)
		if heading {
			ports = "PUBLISHED PORTS"
		}
		line += "  " + fit(ports, portsWidth)
	}
	return line
}

func (m *Model) inspectorView(width int) string {
	if item, ok := m.focused(); ok && item.Heading {
		return frame("GROUP", []string{"", " " + clean(item.Name), " " + item.Extra + " matching containers", "", " Space / Enter to expand", " Click header to toggle"}, width, m.bodyHeight(), false)
	}
	item, ok := m.selected()
	if !ok {
		return frame("DETAILS", []string{"", " Select a resource to explore."}, width, m.bodyHeight(), false)
	}
	lines := []string{accentStyle.Render(" " + clean(item.Name)), mutedStyle.Render(" " + clean(item.State)), ""}
	if m.resource == "container" {
		container, _ := m.container(item.ID)
		// Prioritize the selected container's chart even in a short pane. Its
		// port summary is also available above the table and in the p view.
		lines = lines[:2]
		if sample := m.metrics[item.ID]; sample != nil && item.State == "running" {
			inner := width - 4
			columns := max(1, inner-7)
			values := visibleHistory(sample.CPU, columns)
			_, peak := summary(values)
			graphHeight := min(5, max(2, (m.bodyHeight()-12)/2))
			lines = append(lines, accentStyle.Render(m.graphTitle(fmt.Sprintf(" CPU      %.1f%%", sample.Sample.CPU))))
			for _, line := range plot(values, inner, graphHeight, graphCeiling(peak, 100), "%", cpuColors, false) {
				lines = append(lines, " "+line)
			}
			lines = append(lines, mutedStyle.Render(fmt.Sprintf(" %s history · peak %.0f%%", historySpan(sample.Times, columns), peak)),
				" memory   "+bytesLabel(sample.Sample.MemoryUsed)+" / "+bytesLabel(sample.Sample.MemoryLimit))
			if sample.RateReady {
				lines = append(lines, " net ↓↑   "+bytesLabel(sample.RX)+" / "+bytesLabel(sample.TX)+"/s", " disk r/w "+bytesLabel(sample.Read)+" / "+bytesLabel(sample.Write)+"/s")
			}
		}
		lines = append(lines, "")
		lines = append(lines, " image    "+clean(container.Image), " compose  "+orDash(clean(container.Project)), " status   "+clean(container.Status))
		lines = append(lines, accentStyle.Render(" PORTS / p full list"))
		mapped, _ := splitPorts(container.Ports)
		if len(mapped) == 0 {
			lines = append(lines, " None published")
		}
		for index, mapping := range mapped {
			if index == 2 {
				lines = append(lines, " +"+intLabel(len(mapped)-index)+" more · p to view all")
				break
			}
			lines = append(lines, " "+mapping.Host+" → "+mapping.Container)
		}
		lines = append(lines, "", lipgloss.NewStyle().Foreground(violet).Render(" RELATIONSHIPS"))
		for _, network := range container.Networks {
			lines = append(lines, " ├─ net  "+clean(network))
		}
		for _, volume := range container.Volumes {
			lines = append(lines, " ├─ vol  "+clean(volume))
		}
	} else if m.resource == "context" {
		lines = append(lines, wrap(" "+clean(item.Extra), width-3)...)
		lines = append(lines, "", " Enter connects to this context.", " Global Docker context is unchanged.")
	} else {
		lines = append(lines, " "+clean(item.Extra), "", " Enter → related containers", " d → inspect JSON", "", lipgloss.NewStyle().Foreground(violet).Render(" ATTACHED CONTAINERS"))
	}
	if m.resource != "context" {
		for _, related := range m.related(item) {
			lines = append(lines, " └─ "+clean(related.Name)+" · "+related.State)
		}
		if len(m.related(item)) == 0 {
			lines = append(lines, mutedStyle.Render(" No related containers."))
		}
	}
	return frame("RESOURCE LENS", lines, width, m.bodyHeight(), false)
}

func orDash(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

func wrap(value string, width int) []string {
	var result []string
	line := ""
	for _, word := range strings.Fields(value) {
		if ansi.StringWidth(line)+ansi.StringWidth(word)+1 > width && line != "" {
			result = append(result, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		result = append(result, line)
	}
	return result
}

func (m *Model) confirmView() string {
	confirm := m.confirm
	lines := []string{lipgloss.NewStyle().Foreground(red).Bold(true).Render("  " + strings.ToUpper(confirm.Action.Verb) + " / " + clean(confirm.Name)), "  Context: " + m.contextName()}
	for _, line := range wrap(confirm.Description, m.width-8) {
		lines = append(lines, "  "+line)
	}
	lines = append(lines, "  Type "+confirm.Token+" below and press Enter.", "  Esc cancels.")
	return frame("CONFIRM DESTRUCTIVE ACTION", lines, m.width, m.bodyHeight(), true)
}

func (m *Model) click(x, y int) tea.Cmd {
	_, zones := m.render()
	for _, zone := range zones {
		if x < zone.X || x >= zone.X+zone.W || y < zone.Y || y >= zone.Y+zone.H {
			continue
		}
		if m.confirm != nil {
			switch zone.Action {
			case "confirm":
				return m.submit()
			case "cancel":
				m.confirm, m.inputMode, m.input = nil, "", ""
			}
			return nil
		}
		if m.inputMode != "" {
			return nil
		}
		if m.screen == "disk" {
			for _, kind := range resourceKinds {
				if zone.Action == kind {
					return m.activateTab(kind)
				}
			}
			if zone.Action == "disk-refresh" {
				return m.loadDiskUsage()
			}
		}
		if m.screen != "resources" {
			switch zone.Action {
			case "ports-refresh":
				return m.key(tea.KeyPressMsg{Code: 'R', Text: "R"})
			case "back":
				return m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
			case "follow":
				m.follow = !m.follow
				if m.follow {
					m.viewport.GotoBottom()
				}
			}
			return nil
		}
		switch zone.Action {
		case "disk":
			return m.openDisk()
		case "container", "image", "volume", "network", "context":
			m.switchResource(zone.Action)
		case "row":
			m.cursor = zone.Index
			m.keepVisible()
		case "group":
			m.cursor = zone.Index
			m.toggleGroup()
		case "group-toggle":
			m.toggleGroup()
		case "enter":
			return m.enter()
		case "metrics":
			m.openMetrics()
		case "ports":
			m.openPorts()
		case "logs":
			return m.openLogs()
		case "start", "stop", "restart":
			return m.action(zone.Action)
		case "shell":
			return m.shell()
		case "inspect":
			return m.openInspect()
		case "help":
			m.openHelp()
		}
		return nil
	}
	return nil
}
