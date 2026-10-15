package ui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

type graphColors struct{ Low, High color.Color }

var (
	cpuColors  = graphColors{lipgloss.Color("#287F71"), lipgloss.Color("#94FFE1")}
	memColors  = graphColors{lipgloss.Color("#765394"), lipgloss.Color("#E0B9FF")}
	rxColors   = graphColors{lipgloss.Color("#3B6EAB"), lipgloss.Color("#94D4FF")}
	txColors   = graphColors{lipgloss.Color("#367F76"), lipgloss.Color("#88F5C9")}
	readColors = graphColors{lipgloss.Color("#957047"), lipgloss.Color("#FFE1A3")}
)

func gradient(colors graphColors, amount float64) color.Color {
	lr, lg, lb, _ := colors.Low.RGBA()
	hr, hg, hb, _ := colors.High.RGBA()
	channel := func(low, high uint32) uint8 { return uint8((float64(low) + (float64(high)-float64(low))*amount) / 257) }
	return color.RGBA{R: channel(lr, hr), G: channel(lg, hg), B: channel(lb, hb), A: 255}
}

func plot(values []float64, width, height int, ceiling float64, unit string, colors graphColors, inverted bool) []string {
	const axisWidth = 6
	graph := brailleGraph(values, max(1, width-axisWidth-1), height, ceiling, inverted)
	var lines []string
	for y, line := range graph {
		label := ""
		axisY := y
		if inverted {
			axisY = height - 1 - y
		}
		if axisY == 0 {
			label = shortBytes(ceiling)
			if unit == "%" {
				label = fmt.Sprintf("%.0f%%", ceiling)
			}
		} else if axisY == height-1 {
			label = "0"
		}
		amount := float64(height-axisY) / float64(max(1, height))
		style := lipgloss.NewStyle().Foreground(gradient(colors, amount)).Background(background)
		lines = append(lines, mutedStyle.Render(fit(label, axisWidth)+"│")+style.Render(line))
	}
	return lines
}

func (m *Model) metricCardHeight() int {
	if m.screen == "metrics" || m.screen == "disk" || m.screen == "ports" || m.width < 80 || m.height < 28 {
		return 0
	}
	if m.height >= 44 {
		return 12
	}
	if m.height >= 34 {
		return 10
	}
	return 7
}

func (m *Model) openMetrics() {
	m.metricID = ""
	m.detailTitle = "METRICS / all running containers"
	if item, ok := m.selected(); ok && m.resource == "container" {
		m.metricID = item.ID
		m.detailTitle = "METRICS / " + clean(item.Name)
	}
	m.screen = "metrics"
}

func (m *Model) graphTitle(title string) string {
	if m.statsErr != "" || (!m.aggregate.Sample.At.IsZero() && m.now.Sub(m.aggregate.Sample.At) > 3*m.options.Interval) {
		return title + " · STALE"
	}
	return title
}

func (m *Model) metricCards() string {
	width := (m.width - 3) / 4
	cards := make([]string, 4)
	for i := range cards {
		w := width
		if i == 3 {
			w = m.width - 3 - width*3
		}
		cards[i] = m.metricCard(i, &m.aggregate, w, m.metricCardHeight())
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cards[0], " ", cards[1], " ", cards[2], " ", cards[3])
}

func (m *Model) metricsView() string {
	stats := &m.aggregate
	if m.metricID != "" {
		var ok bool
		stats, ok = m.metrics[m.metricID]
		if !ok {
			return frame(m.detailTitle, []string{"", " No live samples for this container.", " It may be stopped or no longer present.", " Esc returns to the resource list."}, m.width, m.bodyHeight(), true)
		}
	}
	w := (m.width - 1) / 2
	h := (m.bodyHeight() - 1) / 2
	top := lipgloss.JoinHorizontal(lipgloss.Top, m.metricCard(0, stats, w, h), " ", m.metricCard(1, stats, m.width-w-1, h))
	bottomH := m.bodyHeight() - h - 1
	bottom := lipgloss.JoinHorizontal(lipgloss.Top, m.metricCard(2, stats, w, bottomH), " ", m.metricCard(3, stats, m.width-w-1, bottomH))
	return top + "\n" + baseStyle.Render(strings.Repeat(" ", m.width)) + "\n" + bottom
}

func (m *Model) metricCard(kind int, stats *metric, width, height int) string {
	if kind >= 2 {
		return m.duplexCard(kind == 3, stats, width, height)
	}
	inner := width - 4
	columns := max(1, inner-7)
	values, colors := stats.CPU, cpuColors
	current, title := fmt.Sprintf("%.1f%%", stats.Sample.CPU), "CPU / SUM"
	unit := "%"
	if kind == 1 {
		values, colors, current, title, unit = stats.Memory, memColors, bytesLabel(stats.Sample.MemoryUsed), "MEMORY / USED", "B"
	}
	values = visibleHistory(values, columns)
	average, peak := summary(values)
	ceiling := graphCeiling(peak, 100)
	foot := fmt.Sprintf("avg %.0f%% · peak %.0f%%", average, peak)
	if kind == 1 {
		ceiling = byteCeiling(peak)
		foot = "peak " + shortBytes(peak) + " · auto scale"
		if stats.Sample.MemoryLimit > 0 {
			ceiling = max(stats.Sample.MemoryLimit, peak)
			current += fmt.Sprintf("  %.1f%%", stats.Sample.MemoryPercent)
			foot = "limit " + shortBytes(stats.Sample.MemoryLimit) + " · peak " + shortBytes(peak)
		}
	}
	if stats.Sample.At.IsZero() {
		current, foot = "waiting for samples", "no history yet"
	}
	graphHeight := max(1, height-5)
	lines := []string{lipgloss.NewStyle().Foreground(colors.High).Bold(true).Render(" " + current)}
	for _, line := range plot(values, inner, graphHeight, ceiling, unit, colors, false) {
		lines = append(lines, " "+line)
	}
	lines = append(lines, mutedStyle.Render(" "+fit("└ "+historySpan(stats.Times, columns)+" history", max(0, inner-5))+" now"))
	if height >= 6 {
		lines = append(lines, mutedStyle.Render(" "+foot))
	}
	return frame(m.graphTitle(title), lines, width, height, false)
}

func (m *Model) duplexCard(disk bool, stats *metric, width, height int) string {
	inner := width - 4
	columns := max(1, inner-7)
	up, down := visibleHistory(stats.RXHistory, columns), visibleHistory(stats.TXHistory, columns)
	a, b, totalA, totalB := stats.RX, stats.TX, stats.Sample.NetRX, stats.Sample.NetTX
	labelA, labelB, title := "↓", "↑", "NETWORK / I/O"
	legendA, legendB := "RX", "TX"
	colorsA, colorsB := rxColors, txColors
	if disk {
		up, down = visibleHistory(stats.ReadHistory, columns), visibleHistory(stats.WriteHistory, columns)
		a, b, totalA, totalB = stats.Read, stats.Write, stats.Sample.BlockRead, stats.Sample.BlockWrite
		labelA, labelB, title = "R", "W", "DISK / I/O"
		legendA, legendB = "READ", "WRITE"
		colorsA = readColors
		colorsB = memColors
	}
	_, peakA := summary(up)
	_, peakB := summary(down)
	ceiling := byteCeiling(max(peakA, peakB))
	header := labelA + " " + shortBytes(a) + "/s  " + labelB + " " + shortBytes(b) + "/s"
	if !stats.RateReady {
		header = "waiting for rate"
	}
	if height < 7 {
		return frame(m.graphTitle(title), []string{" " + header, " total " + shortBytes(totalA) + " / " + shortBytes(totalB)}, width, height, false)
	}
	// Equal trace heights keep the vertical units identical in both directions.
	traceHeight := (height - 5) / 2
	lines := []string{lipgloss.NewStyle().Foreground(colorsA.High).Bold(true).Render(" " + header)}
	for _, line := range plot(up, inner, traceHeight, ceiling, "B", colorsA, false) {
		lines = append(lines, " "+line)
	}
	legend := legendA + " ↑ " + historySpan(stats.Times, columns) + " ↓ " + legendB
	lines = append(lines, mutedStyle.Render(" "+fit(legend, inner)))
	for _, line := range plot(down, inner, traceHeight, ceiling, "B", colorsB, true) {
		lines = append(lines, " "+line)
	}
	if (height-5)%2 != 0 {
		lines = append(lines, mutedStyle.Render(" peak "+shortBytes(peakA)+" / "+shortBytes(peakB)+"/s"))
	}
	lines = append(lines, mutedStyle.Render(" total "+shortBytes(totalA)+" / "+shortBytes(totalB)))
	return frame(m.graphTitle(title), lines, width, height, false)
}
