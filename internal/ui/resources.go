package ui

import (
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
)

var resourceKinds = []string{"container", "image", "volume", "network", "context", "disk"}

func (m *Model) activateTab(kind string) tea.Cmd {
	if kind == "disk" {
		return m.openDisk()
	}
	m.switchResource(kind)
	return nil
}

func (m *Model) cycleTab(back bool) tea.Cmd {
	current := m.resource
	if m.screen == "disk" {
		current = "disk"
	}
	step := 1
	if back {
		step = -1
	}
	for index, kind := range resourceKinds {
		if kind == current {
			return m.activateTab(resourceKinds[(index+step+len(resourceKinds))%len(resourceKinds)])
		}
	}
	return nil
}

type row struct {
	Key, ID, Name, Extra, State, Group, Ports string
	Heading, Collapsed                        bool
}

type groupKey struct {
	Context, Grouping, Name string
}

func (m *Model) groupCollapsed(group string) bool {
	return m.collapsedGroups[groupKey{m.options.Context, m.grouping, group}]
}

func (m *Model) toggleGroup() {
	item, ok := m.focused()
	if !ok || m.resource != "container" || item.Group == "" {
		return
	}
	if m.collapsedGroups == nil {
		m.collapsedGroups = make(map[groupKey]bool)
	}
	key := groupKey{m.options.Context, m.grouping, item.Group}
	m.collapsedGroups[key] = !m.collapsedGroups[key]
	// Anchor selection to the header before removing its children.
	for index, candidate := range m.rows {
		if candidate.Heading && candidate.Group == item.Group {
			m.cursor = index
			break
		}
	}
	m.rebuild()
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func matchesImage(container docker.Container, image docker.Image) bool {
	if container.Image == image.ID || contains(image.Tags, container.Image) {
		return true
	}
	if !strings.Contains(container.Image, ":") && contains(image.Tags, container.Image+":latest") {
		return true
	}
	id := strings.TrimPrefix(image.ID, "sha256:")
	ref := strings.TrimPrefix(container.Image, "sha256:")
	return len(ref) >= 12 && strings.HasPrefix(id, ref)
}

func (m *Model) inScope(container docker.Container) bool {
	switch m.scopeKind {
	case "project":
		return container.Project == m.scopeID
	case "network":
		for _, network := range m.snapshot.Networks {
			if network.ID == m.scopeID {
				return contains(container.Networks, network.Name)
			}
		}
		return false
	case "volume":
		return contains(container.Volumes, m.scopeID)
	case "image":
		for _, image := range m.snapshot.Images {
			if image.ID == m.scopeID {
				return matchesImage(container, image)
			}
		}
		return false
	}
	return true
}

func (m *Model) rebuild() {
	previous := ""
	if selected, ok := m.focused(); ok {
		previous = selected.Key
	}
	var items []row
	query := strings.ToLower(m.filter)
	match := func(values ...string) bool {
		return strings.Contains(strings.ToLower(strings.Join(values, " ")), query)
	}
	switch m.resource {
	case "container":
		for _, item := range m.snapshot.Containers {
			if !m.inScope(item) || !match(item.Name, item.ID, item.Image, item.Project, item.Service, item.Status, item.Ports, strings.Join(item.Networks, " ")) {
				continue
			}
			groups := []string{""}
			switch m.grouping {
			case "compose":
				group := item.Project
				if group == "" {
					group = "standalone"
				}
				groups = []string{group}
			case "network":
				groups = item.Networks
				if len(groups) == 0 {
					groups = []string{"no network"}
				}
			}
			for _, group := range groups {
				items = append(items, row{Key: group + "/" + item.ID, ID: item.ID, Name: item.Name, Extra: item.Image, State: item.State, Group: group, Ports: item.Ports})
			}
		}
	case "image":
		for _, item := range m.snapshot.Images {
			name := strings.Join(item.Tags, ", ")
			if match(name, item.ID) {
				items = append(items, row{Key: item.ID, ID: item.ID, Name: name, Extra: item.Size, State: "image"})
			}
		}
	case "volume":
		for _, item := range m.snapshot.Volumes {
			if match(item.Name, item.Driver) {
				items = append(items, row{Key: item.Name, ID: item.Name, Name: item.Name, Extra: item.Driver, State: "volume"})
			}
		}
	case "network":
		for _, item := range m.snapshot.Networks {
			if match(item.Name, item.ID, item.Driver) {
				items = append(items, row{Key: item.ID, ID: item.ID, Name: item.Name, Extra: item.Driver, State: "network"})
			}
		}
	case "context":
		for _, item := range m.contexts {
			if match(item.Name, item.Description, item.Endpoint) {
				state := "context"
				if m.options.Context == item.Name || (m.options.Context == "" && item.Current) {
					state = "active"
				}
				items = append(items, row{Key: item.Name, ID: item.Name, Name: item.Name, Extra: item.Endpoint, State: state})
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Group != items[j].Group {
			return items[i].Group < items[j].Group
		}
		return items[i].Name < items[j].Name
	})
	m.rows = nil
	lastGroup := ""
	counts := make(map[string]int)
	for _, item := range items {
		counts[item.Group]++
	}
	for _, item := range items {
		if item.Group != "" && item.Group != lastGroup {
			m.rows = append(m.rows, row{Key: "group/" + m.grouping + "/" + item.Group,
				Heading: true, Collapsed: m.groupCollapsed(item.Group), Group: item.Group,
				Name: item.Group, Extra: intLabel(counts[item.Group])})
			lastGroup = item.Group
		}
		if item.Group == "" || !m.groupCollapsed(item.Group) {
			m.rows = append(m.rows, item)
		}
	}
	m.cursor = min(m.cursor, len(m.rows)-1)
	for index, item := range m.rows {
		if item.Key == previous {
			m.cursor = index
			break
		}
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if len(m.rows) > 0 && m.rows[m.cursor].Heading && !m.rows[m.cursor].Collapsed {
		m.move(1)
	}
	m.keepVisible()
}

func (m *Model) selected() (row, bool) {
	item, ok := m.focused()
	return item, ok && !item.Heading
}

func (m *Model) focused() (row, bool) {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return row{}, false
	}
	return m.rows[m.cursor], true
}

func (m *Model) move(delta int) {
	if len(m.rows) == 0 {
		m.cursor, m.offset = 0, 0
		return
	}
	direction := 1
	if delta < 0 {
		direction = -1
	}
	target := max(0, min(len(m.rows)-1, m.cursor+delta))
	for target >= 0 && target < len(m.rows) && m.rows[target].Heading && !m.rows[target].Collapsed {
		target += direction
	}
	if target < 0 {
		target = 0
		for target < len(m.rows) && m.rows[target].Heading && !m.rows[target].Collapsed {
			target++
		}
	}
	if target >= len(m.rows) {
		target = len(m.rows) - 1
		for target >= 0 && m.rows[target].Heading && !m.rows[target].Collapsed {
			target--
		}
	}
	m.cursor = max(0, target)
	m.keepVisible()
}

func (m *Model) keepVisible() {
	capacity := m.tableCapacity()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+capacity {
		m.offset = m.cursor - capacity + 1
	}
	m.offset = max(0, min(m.offset, max(0, len(m.rows)-capacity)))
}

func (m *Model) container(id string) (docker.Container, bool) {
	for _, item := range m.snapshot.Containers {
		if item.ID == id {
			return item, true
		}
	}
	return docker.Container{}, false
}

func (m *Model) related(item row) []docker.Container {
	var result []docker.Container
	for _, container := range m.snapshot.Containers {
		match := false
		switch m.resource {
		case "container":
			selected, ok := m.container(item.ID)
			if !ok || container.ID == selected.ID {
				continue
			}
			match = selected.Project != "" && selected.Project == container.Project
			for _, network := range selected.Networks {
				match = match || contains(container.Networks, network)
			}
		case "image":
			for _, image := range m.snapshot.Images {
				if image.ID == item.ID {
					match = matchesImage(container, image)
				}
			}
		case "volume":
			match = contains(container.Volumes, item.ID)
		case "network":
			match = contains(container.Networks, item.Name)
		}
		if match {
			result = append(result, container)
		}
	}
	return result
}
