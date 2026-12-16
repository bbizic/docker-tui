package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/charmbracelet/x/ansi"
)

func loadDemoDisk(t *testing.T, m *Model) {
	t.Helper()
	command := m.key(tea.KeyPressMsg{Code: '6', Text: "6"})
	if command == nil || m.screen != "disk" || !m.diskBusy {
		t.Fatal("disk shortcut did not start measurement")
	}
	m.Update(command())
	if m.diskBusy || m.diskErr != "" || m.disk.At.IsZero() {
		t.Fatalf("disk measurement failed: %s", m.diskErr)
	}
}

func TestDiskPageNavigationAndRefresh(t *testing.T) {
	m := demoModel(t)
	selected, _ := m.selected()
	loadDemoDisk(t, m)
	if m.actionBusy || m.confirm != nil {
		t.Fatal("disk page performed an action")
	}
	m.key(tea.KeyPressMsg{Code: 'D', Text: "D"})
	if m.confirm != nil {
		t.Fatal("disk page allowed deletion of hidden selection")
	}
	command := m.key(tea.KeyPressMsg{Code: 'R', Text: "R"})
	if command == nil || m.loadDiskUsage() != nil {
		t.Fatal("refresh must start exactly one query")
	}
	m.Update(command())
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	if item, _ := m.selected(); m.screen != "resources" || item.Key != selected.Key {
		t.Fatal("return from disk lost resource selection")
	}
	m.switchResource("context")
	command = m.key(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.screen != "disk" || command == nil {
		t.Fatal("Tab did not reach disk page")
	}
	m.Update(command())
	m.key(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.screen != "resources" || m.resource != "container" {
		t.Fatal("Tab did not wrap to containers")
	}
	m.inputMode, m.input = "command", "df"
	command = m.submit()
	if command == nil || m.screen != "disk" {
		t.Fatal(":df did not open disk page")
	}
	m.Update(command())
}

func TestDiskRefreshRetainsDataAndRejectsOldContexts(t *testing.T) {
	m := demoModel(t)
	loadDemoDisk(t, m)
	at := m.disk.At
	m.Update(diskUsageMsg{Epoch: m.epoch, Err: errors.New("daemon unavailable")})
	if !m.disk.At.Equal(at) || m.diskErr == "" {
		t.Fatal("failed refresh discarded previous data")
	}
	content, _ := m.render()
	if !strings.Contains(ansi.Strip(content), "DISK STALE") {
		t.Fatal("failed refresh not marked stale")
	}
	old := m.disk
	m.switchContext("another")
	m.Update(diskUsageMsg{Epoch: m.epoch - 1, Data: old})
	if !m.disk.At.IsZero() || m.diskBusy || m.diskErr != "" {
		t.Fatal("previous engine's disk usage leaked into new context")
	}
}

func TestDiskOnlyRefreshesWhileVisible(t *testing.T) {
	m := demoModel(t)
	loadDemoDisk(t, m)
	m.Update(tickMsg(m.lastDisk.Add(29 * time.Second)))
	if m.diskBusy {
		t.Fatal("disk measurement refreshed too often")
	}
	m.Update(tickMsg(m.lastDisk.Add(30 * time.Second)))
	if !m.diskBusy {
		t.Fatal("visible disk page did not refresh")
	}
	m.diskBusy = false
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.Update(tickMsg(m.lastDisk.Add(time.Minute)))
	if m.diskBusy {
		t.Fatal("hidden disk page triggered expensive measurement")
	}
}

func TestDiskFramesAndMouseNavigation(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {60, 24}, {75, 24}, {76, 24}, {80, 24}, {120, 36}, {180, 50}} {
		m := demoModel(t)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		loadDemoDisk(t, m)
		data := m.disk
		for _, state := range []string{"ready", "empty", "partial", "loading", "error"} {
			m.disk, m.diskErr = data, ""
			switch state {
			case "empty":
				m.disk.Categories = []docker.DiskCategory{}
				for _, section := range diskSections {
					m.disk.Categories = append(m.disk.Categories, docker.DiskCategory{Kind: section.Kind, SizeKnown: true, ReclaimableKnown: true})
				}
			case "partial":
				m.disk.Categories = data.Categories[:1]
			case "loading":
				m.disk = docker.DiskUsage{}
			case "error":
				m.disk = docker.DiskUsage{}
				m.diskErr = "unavailable"
			}
			content, _ := m.render()
			lines := strings.Split(content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("%v/%s height: %d", size, state, len(lines))
			}
			for _, line := range lines {
				if ansi.StringWidth(line) != size[0] {
					t.Fatalf("%v/%s width: %d", size, state, ansi.StringWidth(line))
				}
			}
			if state == "ready" {
				for _, label := range []string{"Images", "Containers", "Local volumes", "Build cache"} {
					if !strings.Contains(strings.ToLower(ansi.Strip(content)), strings.ToLower(label)) {
						t.Fatalf("%v missing category %s", size, label)
					}
				}
				if size == [2]int{80, 24} {
					t.Log("disk preview:\n" + ansi.Strip(content))
				}
			}
		}
		m.disk = data
		m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
		_, zones := m.render()
		found := false
		for _, target := range zones {
			if target.Action == "disk" {
				if target.X+target.W > m.width {
					t.Fatalf("disk tab outside pane at %v", size)
				}
				command := m.click(target.X+1, target.Y)
				if command == nil || m.screen != "disk" {
					t.Fatal("mouse did not open disk page")
				}
				m.Update(command())
				found = true
				break
			}
		}
		if !found {
			t.Fatal("disk tab missing")
		}
		_, zones = m.render()
		for _, target := range zones {
			if target.Action == "image" {
				m.click(target.X+1, target.Y)
				if m.resource != "image" || m.screen != "resources" {
					t.Fatal("mouse did not leave disk page")
				}
				break
			}
		}
	}
}
