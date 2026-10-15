package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestBrandedHeaderFitsAndKeepsTabsClickable(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {60, 22}, {80, 24}, {115, 28}, {116, 28}, {120, 36}, {180, 50}} {
		m := demoModel(t)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		content, zones := m.render()
		lines := strings.Split(content, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v height: %d", size, len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) != size[0] {
				t.Fatalf("%v overflow: %q", size, ansi.Strip(line))
			}
		}
		brandWidth, brandHeight := m.brandSize()
		if brandWidth > 0 {
			if !strings.Contains(ansi.Strip(lines[brandHeight-1]), "D O C K E R  /  T U I") {
				t.Fatalf("%v wordmark missing", size)
			}
			// Empty space beside the artwork should stay empty, without a
			// truncation ellipsis introduced by padding the narrower column.
			for index := 4; index < brandHeight-1; index++ {
				if strings.Contains(ansi.Strip(lines[index]), "…") {
					t.Fatalf("%v spurious header truncation", size)
				}
			}
		}
		for _, target := range zones {
			if !contains(resourceKinds, target.Action) {
				continue
			}
			if target.X+target.W > m.width || (brandHeight == 8 && target.X+target.W > m.width-brandWidth-3) {
				t.Fatalf("%v tab overlaps logo: %+v", size, target)
			}
			command := m.click(target.X+1, target.Y)
			if target.Action == "disk" {
				if m.screen != "disk" || command == nil {
					t.Fatal("disk tab hit target moved")
				}
			} else if m.resource != target.Action {
				t.Fatalf("tab click selected %s instead of %s", m.resource, target.Action)
			}
		}
	}
}
