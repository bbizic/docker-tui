package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/bbizic/docker-tui/internal/docker"
)

type diskUsageMsg struct {
	Epoch int
	Data  docker.DiskUsage
	Err   error
}

func (m *Model) openDisk() tea.Cmd {
	m.screen = "disk"
	return m.loadDiskUsage()
}

func (m *Model) loadDiskUsage() tea.Cmd {
	if m.diskBusy {
		return nil
	}
	m.diskBusy, m.lastDisk = true, m.now
	backend, ctx, name, epoch := m.backend, m.session, m.options.Context, m.epoch
	return func() tea.Msg {
		data, err := backend.DiskUsage(ctx, name)
		return diskUsageMsg{epoch, data, err}
	}
}

type diskSection struct {
	Kind, Name, Description string
	Color                   color.Color
}

var diskSections = []diskSection{
	{"image", "Images", "Image layers stored by this engine", blue},
	{"container", "Containers", "Writable container layers", cyan},
	{"volume", "Local volumes", "Persistent data in Docker volumes", violet},
	{"cache", "Build cache", "Build artifacts retained by this engine", amber},
}

func (m *Model) diskCategory(kind string) docker.DiskCategory {
	for _, item := range m.disk.Categories {
		if item.Kind == kind {
			return item
		}
	}
	return docker.DiskCategory{Kind: kind}
}

func (m *Model) diskTotal() (float64, bool) {
	total, complete := 0.0, true
	for _, section := range diskSections {
		item := m.diskCategory(section.Kind)
		if item.SizeKnown {
			total += item.Size
		} else {
			complete = false
		}
	}
	return total, complete
}

func diskSize(value float64, known bool) string {
	if !known {
		return "n/a"
	}
	return bytesLabel(value)
}

// Cumulative rounding keeps segment widths proportional and fills exactly width
// cells without inventing visible usage for categories whose size is zero.
func (m *Model) diskSplit(width int) string {
	total, _ := m.diskTotal()
	if total <= 0 {
		return mutedStyle.Render(strings.Repeat("░", width))
	}
	var result strings.Builder
	used, cumulative := 0, 0.0
	for _, section := range diskSections {
		item := m.diskCategory(section.Kind)
		if item.SizeKnown {
			cumulative += item.Size
		}
		end := min(width, int(math.Round(cumulative/total*float64(width))))
		result.WriteString(lipgloss.NewStyle().Foreground(section.Color).Background(background).Render(strings.Repeat("█", max(0, end-used))))
		used = end
	}
	return result.String()
}

func diskReclaimBar(item docker.DiskCategory, width int, tint color.Color) string {
	if !item.SizeKnown || !item.ReclaimableKnown || item.Size <= 0 {
		return mutedStyle.Render(strings.Repeat("░", width))
	}
	reclaim := min(width, max(0, int(math.Round(item.Reclaimable/item.Size*float64(width)))))
	style := lipgloss.NewStyle().Foreground(tint).Background(background)
	return style.Render(strings.Repeat("█", width-reclaim) + strings.Repeat("▒", reclaim))
}

func (m *Model) diskView() string {
	height := m.bodyHeight()
	if m.disk.At.IsZero() {
		message := "Measuring Docker disk usage…"
		if m.diskErr != "" {
			message = "Disk usage unavailable. Press R to retry."
		}
		return frame("DISK USAGE / "+m.contextName(), []string{"", " " + message,
			"", " Images · Containers · Local volumes · Build cache"}, m.width, height, true)
	}
	if height < 17 {
		return m.compactDiskView(height)
	}
	total, complete := m.diskTotal()
	label := "Category sum  " + bytesLabel(total)
	if !complete {
		label = "Known categories  " + bytesLabel(total) + "  · partial data"
	}
	legend := ""
	for _, section := range diskSections {
		legend += lipgloss.NewStyle().Foreground(section.Color).Background(background).Render("■ " + section.Name + "  ")
	}
	overview := frame("DISK USAGE / "+m.contextName(), []string{
		" " + accentStyle.Render(label),
		" " + m.diskSplit(m.width-4),
		" " + legend,
		mutedStyle.Render(" Shared image/cache layers may overlap; not host capacity."),
		mutedStyle.Render(" █ retained   ▒ reclaimable   ░ empty / unavailable"),
	}, m.width, 7, true)
	leftWidth := (m.width - 1) / 2
	topHeight := (height - 7) / 2
	cards := make([]string, 4)
	for index, section := range diskSections {
		width, h := leftWidth, topHeight
		if index%2 == 1 {
			width = m.width - leftWidth - 1
		}
		if index >= 2 {
			h = height - 7 - topHeight
		}
		cards[index] = m.diskCard(section, width, h, total)
	}
	return lipgloss.JoinVertical(lipgloss.Left, overview,
		lipgloss.JoinHorizontal(lipgloss.Top, cards[0], " ", cards[1]),
		lipgloss.JoinHorizontal(lipgloss.Top, cards[2], " ", cards[3]))
}

func (m *Model) diskCard(section diskSection, width, height int, total float64) string {
	item := m.diskCategory(section.Kind)
	style := lipgloss.NewStyle().Foreground(section.Color).Background(background).Bold(true)
	size := diskSize(item.Size, item.SizeKnown)
	if item.SizeKnown && total > 0 {
		size += fmt.Sprintf("  · %.1f%% of sum", 100*item.Size/total)
	}
	lines := []string{" " + style.Render(size), " " + diskReclaimBar(item, width-4, section.Color),
		" Reclaimable  " + diskSize(item.Reclaimable, item.ReclaimableKnown)}
	if height >= 7 {
		lines = append(lines, "", mutedStyle.Render(" "+section.Description))
	}
	if height >= 9 {
		lines = append(lines, "", mutedStyle.Render(" Estimates from Docker's disk report."))
	}
	title := fmt.Sprintf("%s / %d total · %d active", strings.ToUpper(section.Name), item.Total, item.Active)
	if !item.SizeKnown {
		title = strings.ToUpper(section.Name) + " / unavailable"
	}
	return frame(title, lines, width, height, false)
}

func (m *Model) compactDiskView(height int) string {
	lines := []string{mutedStyle.Render(" CATEGORY       SIZE         RECLAIMABLE"), " " + m.diskSplit(m.width-4)}
	for _, section := range diskSections {
		item := m.diskCategory(section.Kind)
		style := lipgloss.NewStyle().Foreground(section.Color).Background(background)
		lines = append(lines, " "+style.Render(fit(section.Name, 14))+fit(diskSize(item.Size, item.SizeKnown), 13)+
			fit(diskSize(item.Reclaimable, item.ReclaimableKnown), 13)+diskReclaimBar(item, m.width-43, section.Color))
	}
	lines = append(lines, mutedStyle.Render(" Shared layers may overlap; not host disk capacity."))
	return frame("DISK USAGE / "+m.contextName(), lines, m.width, height, true)
}
