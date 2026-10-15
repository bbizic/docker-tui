package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type portMapping struct {
	Host, Container string
}

// Docker formats published bindings with ->. Keep endpoints and ranges intact,
// including IPv6 addresses; bare ports are exposed but have no host binding.
func splitPorts(value string) ([]portMapping, []string) {
	var mapped []portMapping
	var exposed []string
	for _, part := range strings.Split(clean(value), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		host, target, published := strings.Cut(part, "->")
		if published {
			mapped = append(mapped, portMapping{strings.TrimSpace(host), strings.TrimSpace(target)})
		} else {
			exposed = append(exposed, part)
		}
	}
	return mapped, exposed
}

func mappedPortsSummary(value string) string {
	mapped, _ := splitPorts(value)
	if len(mapped) == 0 {
		return "none published"
	}
	parts := make([]string, len(mapped))
	for index, mapping := range mapped {
		parts[index] = mapping.Host + " → " + mapping.Container
	}
	return strings.Join(parts, ", ")
}

func (m *Model) openPorts() {
	item, ok := m.selected()
	if !ok || m.resource != "container" {
		m.notice = "Select a container to view port mappings"
		return
	}
	m.screen, m.portsID, m.detailTitle = "ports", item.ID, "PORTS / "+clean(item.Name)
	m.request++
	m.refreshPortsView()
	m.viewport.GotoTop()
}

func (m *Model) refreshPortsView() {
	container, ok := m.container(m.portsID)
	if !ok {
		m.viewport.SetContent("Container is no longer in the current snapshot.")
		return
	}
	mapped, exposed := splitPorts(container.Ports)
	lines := []string{accentStyle.Render("PUBLISHED PORTS"), mutedStyle.Render("Host address:port → container port/protocol"), ""}
	if len(mapped) == 0 {
		lines = append(lines, "No published port mappings reported by Docker.")
	}
	for _, mapping := range mapped {
		lines = append(lines, "  "+mapping.Host+" → "+mapping.Container)
	}
	if len(exposed) > 0 {
		lines = append(lines, "", accentStyle.Render("EXPOSED ONLY / no host binding"))
		for _, port := range exposed {
			lines = append(lines, "  "+port)
		}
	}
	lines = append(lines, "", mutedStyle.Render("0.0.0.0 = all IPv4 interfaces; [::] / :: = all IPv6 interfaces."),
		mutedStyle.Render("Loopback bindings (127.0.0.1 / ::1) are local to the Docker host."))
	if contains(container.Networks, "host") {
		lines = append(lines, "", "Host networking: Docker does not publish separate port mappings.")
	}
	if m.err != "" {
		lines = append(lines, "", "STALE: showing the last successful container snapshot.")
	}
	m.viewport.SetContent(ansi.Hardwrap(strings.Join(lines, "\n"), max(1, m.width-4), true))
}
