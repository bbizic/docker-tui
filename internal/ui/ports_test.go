package ui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/charmbracelet/x/ansi"
)

func TestPortMappingsPreserveAddressesProtocolsAndRanges(t *testing.T) {
	mapped, exposed := splitPorts("0.0.0.0:8080->80/tcp, [::]:8080->80/tcp, 127.0.0.1:5353->53/udp, [2001:db8::1]:9000-9002->8000-8002/tcp, 443/tcp")
	want := []portMapping{{"0.0.0.0:8080", "80/tcp"}, {"[::]:8080", "80/tcp"}, {"127.0.0.1:5353", "53/udp"}, {"[2001:db8::1]:9000-9002", "8000-8002/tcp"}}
	if !reflect.DeepEqual(mapped, want) || !reflect.DeepEqual(exposed, []string{"443/tcp"}) {
		t.Fatalf("ports changed during display parsing: %+v / %v", mapped, exposed)
	}
	for _, input := range []string{"", "443/tcp, 53/udp"} {
		if got := mappedPortsSummary(input); got != "none published" {
			t.Fatalf("exposed ports presented as host bindings: %s", got)
		}
	}
}

func TestPortsViewUpdatesAndKeepsItsContainer(t *testing.T) {
	m := demoModel(t)
	container := docker.Container{ID: "one", Name: "api", State: "running", Ports: "127.0.0.1:8080->80/tcp, [::]:8080->80/tcp, 443/tcp"}
	m.Update(snapshotMsg{Data: docker.Snapshot{Containers: []docker.Container{container}}})
	m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.screen != "ports" || m.portsID != container.ID {
		t.Fatal("ports shortcut did not open selected container")
	}
	content := ansi.Strip(m.viewport.GetContent())
	for _, want := range []string{"127.0.0.1:8080 → 80/tcp", "[::]:8080 → 80/tcp", "EXPOSED ONLY", "443/tcp"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q from ports page", want)
		}
	}
	container.Ports = "127.0.0.1:9090->90/tcp"
	m.Update(snapshotMsg{Data: docker.Snapshot{Containers: []docker.Container{container}}})
	if got := m.viewport.GetContent(); !strings.Contains(got, "9090") || strings.Contains(got, "8080") {
		t.Fatal("ports page did not refresh with snapshot")
	}
	m.Update(snapshotMsg{Data: docker.Snapshot{Containers: []docker.Container{{ID: "two", Name: "another"}}}})
	if !strings.Contains(m.viewport.GetContent(), "no longer") {
		t.Fatal("removed target replaced with unrelated container")
	}
	m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.screen != "resources" {
		t.Fatal("p did not close ports view")
	}
}

func TestPortsVisibleSearchableAndMouseAccessible(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 24}, {120, 36}, {180, 50}} {
		m := demoModel(t)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.filter = "8080"
		m.rebuild()
		if item, ok := m.selected(); !ok || item.Name != "api" {
			t.Fatal("port search did not find API container")
		}
		content, zones := m.render()
		if !strings.Contains(ansi.Strip(content), "0.0.0.0:8080 → 8080/tcp") {
			t.Fatalf("port summary missing at %v", size)
		}
		found := false
		for _, target := range zones {
			if target.Action == "ports" {
				m.click(target.X+1, target.Y)
				found = true
				break
			}
		}
		if !found || m.screen != "ports" {
			t.Fatal("ports mouse button missing")
		}
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		content, _ = m.render()
		lines := strings.Split(content, "\n")
		if len(lines) != size[1] {
			t.Fatalf("ports height at %v: %d", size, len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) != size[0] {
				t.Fatalf("ports width at %v: %d", size, ansi.StringWidth(line))
			}
		}
	}
}

func TestPortsViewWrapsLongBindingsAndScrolls(t *testing.T) {
	m := demoModel(t)
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 16})
	bindings := strings.Repeat("[2001:db8:1234:5678:90ab:cdef:1234:5678]:9000-9010->8000-8010/udp, ", 15)
	m.Update(snapshotMsg{Data: docker.Snapshot{Containers: []docker.Container{{ID: "long", Name: "long", Ports: bindings}}}})
	m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	for _, line := range strings.Split(m.viewport.GetContent(), "\n") {
		if ansi.StringWidth(line) > m.width-4 {
			t.Fatal("long port binding was not wrapped")
		}
	}
	if !strings.Contains(strings.ReplaceAll(m.viewport.GetContent(), "\n", ""), "8000-8010/udp") {
		t.Fatal("long binding lost its target")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.viewport.YOffset() == 0 {
		t.Fatal("ports view cannot scroll")
	}
}
