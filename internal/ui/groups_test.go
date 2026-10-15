package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCollapseGroupPersistsAndProtectsContainerActions(t *testing.T) {
	m := demoModel(t)
	selected, _ := m.selected()
	before := len(m.rows)
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	header, ok := m.focused()
	if !ok || !header.Heading || !header.Collapsed || header.Group != selected.Group || len(m.rows) >= before {
		t.Fatalf("collapse did not hide children and focus header: %+v", header)
	}
	for _, item := range m.rows {
		if !item.Heading && item.Group == selected.Group {
			t.Fatal("collapsed child is still visible")
		}
	}
	for _, action := range []string{"start", "stop", "restart", "rm"} {
		if m.action(action) != nil || m.confirm != nil || m.actionBusy {
			t.Fatalf("group heading allowed container action %s", action)
		}
	}
	m.Update(snapshotMsg{Data: m.snapshot})
	if item, _ := m.focused(); item.Key != header.Key || !item.Collapsed {
		t.Fatal("refresh lost collapsed state or selection")
	}
	m.switchResource("image")
	m.switchResource("container")
	if !m.groupCollapsed(selected.Group) || len(m.rows) >= before {
		t.Fatal("tab change lost collapsed state")
	}
	m.filter = selected.Name
	m.rebuild()
	if len(m.rows) != 1 || !m.rows[0].Collapsed || m.rows[0].Extra != "1" {
		t.Fatalf("filtered group should retain its matching count: %+v", m.rows)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if item, ok := m.selected(); !ok || item.ID != selected.ID || m.screen != "resources" {
		t.Fatal("Enter did not expand and select the matching child")
	}
}

func TestCollapsedGroupsAreNavigableAndIsolated(t *testing.T) {
	m := demoModel(t)
	for _, item := range m.rows {
		if item.Heading {
			m.collapsedGroups[groupKey{m.options.Context, m.grouping, item.Group}] = true
		}
	}
	m.rebuild()
	for _, item := range m.rows {
		if !item.Heading || !item.Collapsed {
			t.Fatal("expected only collapsed group headers")
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	if m.cursor != 0 {
		t.Fatal("Home cannot reach first collapsed group")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.cursor != 1 {
		t.Fatal("cannot navigate between collapsed groups")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if m.cursor != len(m.rows)-1 {
		t.Fatal("End cannot reach last collapsed group")
	}
	group := m.rows[m.cursor].Group
	m.grouping = "network"
	if m.groupCollapsed(group) {
		t.Fatal("Compose collapse leaked into network grouping")
	}
	m.grouping = "compose"
	m.options.Context = "another-engine"
	m.rebuild()
	if m.groupCollapsed(group) {
		t.Fatal("collapse leaked into another Docker context")
	}
	m.options.Context = ""
	m.rebuild()
	if !m.groupCollapsed(group) {
		t.Fatal("returning to context lost collapse state")
	}
}

func TestMouseTogglesGroupHeadersAtDifferentPaneSizes(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 24}, {120, 36}} {
		m := demoModel(t)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, wantCollapsed := range []bool{true, false} {
			_, zones := m.render()
			found := false
			for _, target := range zones {
				if target.Action != "group" {
					continue
				}
				group := m.rows[target.Index].Group
				m.click(target.X+1, target.Y)
				if m.groupCollapsed(group) != wantCollapsed {
					t.Fatalf("header click at %v did not toggle group %s", size, group)
				}
				found = true
				break
			}
			if !found {
				t.Fatalf("no clickable header at %v", size)
			}
			content, _ := m.render()
			lines := strings.Split(content, "\n")
			if len(lines) != size[1] {
				t.Fatalf("frame height at %v: %d", size, len(lines))
			}
			for _, line := range lines {
				if ansi.StringWidth(line) != size[0] {
					t.Fatalf("frame width at %v: %d", size, ansi.StringWidth(line))
				}
			}
		}
	}
}
