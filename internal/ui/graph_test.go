package ui

import (
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/charmbracelet/x/ansi"
)

func TestBrailleRasterKeepsSamplesAndMissingHistoryDistinct(t *testing.T) {
	rows := brailleGraph([]float64{0, 8}, 2, 2, 8, false)
	for _, row := range rows {
		if runes := []rune(row); len(runes) != 2 || runes[1] != rune(0x2800+8+16+32+128) {
			t.Fatalf("full right sample encoded incorrectly: %q", rows)
		}
	}
	rows = brailleGraph([]float64{math.NaN(), 2}, 2, 2, 8, false)
	if []rune(rows[0])[1] != ' ' || []rune(rows[1])[1] != rune(0x2800+32+128) {
		t.Fatalf("partial/missing sample encoded incorrectly: %q", rows)
	}
	rows = brailleGraph([]float64{math.NaN(), 2}, 2, 2, 8, true)
	if []rune(rows[0])[1] != rune(0x2800+8+16) {
		t.Fatalf("mirrored trace was not inverted: %q", rows)
	}
	if got := brailleGraph([]float64{1}, 0, 5, 1, false); got != nil {
		t.Fatal("zero-width chart should be empty")
	}
}

func TestGraphScalesAndObservedTimeWindow(t *testing.T) {
	if graphCeiling(240, 100) != 500 || graphCeiling(81, 100) != 100 {
		t.Fatal("CPU scale clips multicore activity or magnifies low usage")
	}
	if byteCeiling(1536) != 2048 {
		t.Fatal("byte scale is not a stable power of two")
	}
	average, peak := summary([]float64{math.NaN(), 20, 40})
	if average != 30 || peak != 40 {
		t.Fatal("missing samples distort statistics")
	}
	at := time.Now()
	if got := historySpan([]time.Time{at, at.Add(3 * time.Second), at.Add(7 * time.Second)}, 1); got != "4s" {
		t.Fatalf("time axis ignores actual sample timestamps: %s", got)
	}
}

func TestMetricHistoriesStayAlignedAcrossCounterReset(t *testing.T) {
	var stats metric
	at := time.Now()
	for i := 0; i < historyLimit+10; i++ {
		counter := float64(i)
		if i == historyLimit+9 {
			counter = 0
		}
		stats.add(docker.Stats{At: at.Add(time.Duration(i) * time.Second), CPU: counter, MemoryUsed: 2048, NetRX: counter, NetTX: counter, BlockRead: counter, BlockWrite: counter})
	}
	for _, series := range [][]float64{stats.CPU, stats.Memory, stats.RXHistory, stats.TXHistory, stats.ReadHistory, stats.WriteHistory} {
		if len(series) != historyLimit {
			t.Fatal("history retention is not aligned")
		}
	}
	if len(stats.Times) != historyLimit || stats.Memory[0] != 2048 {
		t.Fatal("time or byte history was lost")
	}
	if !math.IsNaN(stats.RXHistory[historyLimit-1]) {
		t.Fatal("counter reset fabricated a zero-rate sample")
	}
}

func seededMetrics(t *testing.T) *Model {
	t.Helper()
	m := demoModel(t)
	start := time.Now().Add(-120 * time.Second)
	for step := 0; step < 120; step++ {
		var samples []docker.Stats
		for i, container := range m.snapshot.Containers {
			if container.State != "running" {
				continue
			}
			x := float64(step)
			phase := float64(i) / 5
			counter := func(base float64) float64 { return base * (x + 2*(1-math.Cos(x/4))) }
			samples = append(samples, docker.Stats{
				ID: container.ID, At: start.Add(time.Duration(step) * time.Second),
				CPU:        18 + 12*math.Sin(x/5+phase) + 10*(1+math.Sin(x/2)),
				MemoryUsed: (120 + 45*math.Sin(x/12+phase)) * 1024 * 1024, MemoryLimit: 512 * 1024 * 1024,
				MemoryPercent: (120 + 45*math.Sin(x/12+phase)) / 512 * 100,
				NetRX:         counter(float64(i+1) * 12000), NetTX: counter(float64(i+1) * 3000),
				BlockRead: counter(3000), BlockWrite: counter(7000),
			})
		}
		m.Update(statsMsg{Data: samples})
	}
	return m
}

func TestDetailedGraphsFitAllPaneSizes(t *testing.T) {
	m := seededMetrics(t)
	for _, size := range [][2]int{{60, 16}, {80, 24}, {80, 28}, {100, 32}, {120, 36}, {180, 50}} {
		for _, detail := range []bool{false, true} {
			m.screen = "resources"
			if detail {
				m.openMetrics()
			}
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			content, _ := m.render()
			lines := strings.Split(content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("%v detailed=%v: height %d", size, detail, len(lines))
			}
			for _, line := range lines {
				if ansi.StringWidth(line) != size[0] {
					t.Fatalf("%v detailed=%v: overflow %q", size, detail, line)
				}
			}
			if size == [2]int{120, 36} {
				t.Logf("detailed=%v:\n%s", detail, ansi.Strip(content))
			}
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.viewport.Height() != m.bodyHeight()-2 {
		t.Fatal("viewport retains expanded metrics dimensions after returning")
	}
}

func TestStoppedContainerDoesNotFallBackToEngineMetrics(t *testing.T) {
	m := demoModel(t)
	m.screen, m.metricID = "metrics", "removed-container"
	if !strings.Contains(m.metricsView(), "No live samples") {
		t.Fatal("missing container silently displays unrelated aggregate metrics")
	}
}

func TestContainerCPUChartsHandleMulticoreUsageAndShortPanes(t *testing.T) {
	m := demoModel(t)
	item, _ := m.selected()
	at := time.Now()
	sample := &metric{}
	sample.add(docker.Stats{At: at, CPU: 120})
	sample.add(docker.Stats{At: at.Add(time.Second), CPU: 240})
	m.metrics[item.ID] = sample
	row := ansi.Strip(m.containerLine(item, false, 78))
	if !strings.ContainsFunc(row, func(r rune) bool { return r >= 0x2801 && r <= 0x28ff }) {
		t.Fatal("container row does not render a Braille history")
	}
	// Both samples exceed one core. A fixed 100% scale would flatten them.
	sample.CPU[0] = 240
	flat := ansi.Strip(m.containerLine(item, false, 78))
	if row == flat {
		t.Fatal("multicore CPU variation clipped at 100%")
	}
	sample.CPU[0] = 120
	for _, height := range []int{16, 24, 28, 36, 50} {
		m.Update(tea.WindowSizeMsg{Width: 120, Height: height})
		lens := ansi.Strip(m.inspectorView(m.width - m.tableWidth() - 1))
		if !strings.Contains(lens, "500%") || !strings.Contains(lens, "peak 240%") {
			t.Fatalf("lens lost its scale or peak in %d-row pane:\n%s", height, lens)
		}
		graphRows := 0
		for _, line := range strings.Split(lens, "\n") {
			if strings.ContainsFunc(line, func(r rune) bool { return r >= 0x2801 && r <= 0x28ff }) {
				graphRows++
			}
		}
		if graphRows == 0 {
			t.Fatalf("lens chart hidden in %d-row pane", height)
		}
	}
	item.State = "exited"
	if row := m.containerLine(item, false, 78); strings.ContainsFunc(row, func(r rune) bool { return r >= 0x2801 && r <= 0x28ff }) {
		t.Fatal("stopped container displays a live CPU trace")
	}
}
