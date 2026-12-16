package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/charmbracelet/x/ansi"
)

func demoModel(t *testing.T) *Model {
	t.Helper()
	backend := docker.NewDemo()
	m := New(context.Background(), backend, Options{Demo: true, Mouse: true})
	t.Cleanup(m.cancel)
	snapshot, err := backend.Snapshot(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	m.Update(snapshotMsg{Data: snapshot})
	return m
}

func TestMetricsRatesAndReset(t *testing.T) {
	m := &metric{}
	at := time.Now()
	m.add(docker.Stats{At: at, NetRX: 100, NetTX: 50, BlockRead: 20, BlockWrite: 10})
	if m.RateReady {
		t.Fatal("first sample fabricated a rate")
	}
	m.add(docker.Stats{At: at.Add(2 * time.Second), NetRX: 300, NetTX: 90, BlockRead: 30, BlockWrite: 30})
	if !m.RateReady || m.RX != 100 || m.TX != 20 || m.Read != 5 || m.Write != 10 {
		t.Fatalf("incorrect rates: %+v", m)
	}
	m.add(docker.Stats{At: at.Add(4 * time.Second), NetRX: 0})
	if m.RateReady || m.RX != 0 {
		t.Fatal("counter reset reported as a rate")
	}
	for i := 0; i < historyLimit+10; i++ {
		m.add(docker.Stats{At: at.Add(time.Duration(i+5) * time.Second)})
	}
	if len(m.CPU) != historyLimit {
		t.Fatalf("history unbounded: %d", len(m.CPU))
	}
}

func TestContextSwitchRejectsLateResults(t *testing.T) {
	m := demoModel(t)
	_ = m.switchContext("other")
	m.Update(snapshotMsg{Epoch: 0, Data: docker.Snapshot{Containers: []docker.Container{{ID: "old", Name: "wrong engine"}}}})
	m.Update(statsMsg{Epoch: 0, Data: []docker.Stats{{ID: "old", CPU: 99}}})
	if len(m.snapshot.Containers) != 0 || len(m.metrics) != 0 || !m.snapshotBusy {
		t.Fatal("late old-context response changed active engine")
	}
}

func TestGroupingFilteringAndRelationshipScope(t *testing.T) {
	m := demoModel(t)
	if item, ok := m.selected(); !ok || item.Heading {
		t.Fatal("group header selected")
	}
	m.grouping = "network"
	m.rebuild()
	apiRows := 0
	for _, item := range m.rows {
		if item.Name == "api" && !item.Heading {
			apiRows++
		}
	}
	if apiRows != 2 {
		t.Fatalf("multi-network container appears %d times", apiRows)
	}
	m.filter = "storefront"
	m.rebuild()
	for _, item := range m.rows {
		if !item.Heading {
			container, _ := m.container(item.ID)
			if container.Project != "storefront" {
				t.Fatal("project filter failed")
			}
		}
	}
	m.switchResource("volume")
	item, _ := m.selected()
	m.enter()
	if m.resource != "container" || m.scopeKind != "volume" || m.scopeID != item.ID {
		t.Fatal("volume drill-down lost scope")
	}
	for _, row := range m.rows {
		if !row.Heading {
			container, _ := m.container(row.ID)
			if !contains(container.Volumes, item.ID) {
				t.Fatal("unrelated container in scope")
			}
		}
	}
}

func TestDeleteRequiresExactConfirmationAndFreezesTarget(t *testing.T) {
	m := demoModel(t)
	selected, _ := m.selected()
	if command := m.action("rm"); command != nil {
		t.Fatal("delete executed without confirmation")
	}
	if m.confirm == nil || m.confirm.Action.ID != selected.ID {
		t.Fatal("confirmation has wrong target")
	}
	m.move(1)
	m.input = "yes"
	if command := m.submit(); command != nil || m.confirm == nil {
		t.Fatal("ambiguous confirmation accepted")
	}
	if m.confirm.Action.ID != selected.ID {
		t.Fatal("confirmation target followed selection")
	}
	m.input = "DELETE"
	if command := m.submit(); command == nil || !m.actionBusy || m.confirm != nil {
		t.Fatal("confirmed action was not scheduled")
	}
}

func TestFailureRetainsRowsAndDisablesActions(t *testing.T) {
	m := demoModel(t)
	count := len(m.rows)
	m.Update(snapshotMsg{Err: errors.New("daemon unreachable")})
	if m.connected || len(m.rows) != count || m.err == "" {
		t.Fatal("failed refresh lost last snapshot or error")
	}
	if m.action("start") != nil || m.actionBusy {
		t.Fatal("action scheduled while disconnected")
	}
}

func TestMouseUsesRenderedRowCoordinates(t *testing.T) {
	m := demoModel(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	_, zones := m.render()
	for _, target := range zones {
		if target.Action == "row" && target.Index != m.cursor {
			m.click(target.X+1, target.Y)
			if m.cursor != target.Index {
				t.Fatalf("clicked row %d selected %d", target.Index, m.cursor)
			}
			return
		}
	}
	t.Fatal("no clickable row")
}

func TestRenderedFramesFitPane(t *testing.T) {
	m := demoModel(t)
	for _, size := range [][2]int{{60, 16}, {80, 24}, {100, 32}, {120, 36}, {180, 50}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, mode := range []string{"resources", "help", "confirm", "metrics"} {
			m.screen, m.confirm = "resources", nil
			m.inputMode = ""
			if mode == "help" {
				m.openHelp()
			}
			if mode == "confirm" {
				m.action("rm")
			}
			if mode == "metrics" {
				m.metricID = ""
				m.screen = "metrics"
			}
			content, _ := m.render()
			lines := strings.Split(content, "\n")
			if len(lines) != size[1] {
				t.Errorf("%v/%s: height %d", size, mode, len(lines))
			}
			for line, text := range lines {
				if width := ansi.StringWidth(text); width != size[0] {
					t.Errorf("%v/%s line %d: width %d", size, mode, line, width)
				}
			}
		}
	}
}

func TestClosedLogResponseDoesNotReplaceHelp(t *testing.T) {
	m := demoModel(t)
	m.openLogs()
	epoch, request := m.epoch, m.request
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.openHelp()
	m.Update(contentMsg{Epoch: epoch, Request: request, Content: "late log data"})
	if strings.Contains(m.viewport.GetContent(), "late log data") {
		t.Fatal("closed log response replaced another view")
	}
}

func TestTerminalControlSequencesAreRemoved(t *testing.T) {
	input := "before\x1b[2Jafter\x1b]52;c;YWJj\a\nnext"
	if got := clean(input); got != "beforeafter next" {
		t.Fatalf("unsafe metadata: %q", got)
	}
}
