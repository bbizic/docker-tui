package ui

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/charmbracelet/x/ansi"
)

type checkpoint struct {
	Resource, Screen, Scope, Content string
	Zones                            []zone
	Confirm, Follow                  bool
}

type captureRequest chan checkpoint

// The wrapper takes snapshots on the event-loop goroutine, keeping integration
// assertions independent of asynchronous Docker command completion and races.
type observedModel struct {
	*Model
	ready, contentReady, statsReady chan struct{}
}

func (m *observedModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if reply, ok := message.(captureRequest); ok {
		content, zones := m.render()
		reply <- checkpoint{m.resource, m.screen, m.scopeKind, content, zones, m.confirm != nil, m.follow}
		return m, nil
	}
	_, command := m.Model.Update(message)
	switch message.(type) {
	case snapshotMsg:
		if m.connected {
			select {
			case m.ready <- struct{}{}:
			default:
			}
		}
	case contentMsg:
		select {
		case m.contentReady <- struct{}{}:
		default:
		}
	case statsMsg:
		select {
		case m.statsReady <- struct{}{}:
		default:
		}
	}
	return m, command
}

func TestDemoProgramEventLoop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	m := &observedModel{
		Model: New(ctx, docker.NewDemo(), Options{Demo: true, Mouse: true}),
		ready: make(chan struct{}, 1), contentReady: make(chan struct{}, 1), statsReady: make(chan struct{}, 2),
	}
	defer m.cancel()
	var terminal bytes.Buffer
	program := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(nil),
		tea.WithOutput(&terminal), tea.WithWindowSize(120, 36), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, err := program.Run(); done <- err }()
	wait := func(signal <-chan struct{}) {
		t.Helper()
		select {
		case <-signal:
		case err := <-done:
			t.Fatalf("program exited early: %v", err)
		case <-ctx.Done():
			t.Fatal("program timed out")
		}
	}
	capture := func() checkpoint {
		t.Helper()
		reply := make(captureRequest, 1)
		program.Send(reply)
		select {
		case state := <-reply:
			return state
		case <-ctx.Done():
			t.Fatal("capture timed out")
			return checkpoint{}
		}
	}
	key := func(code rune) { program.Send(tea.KeyPressMsg{Code: code, Text: string(code)}) }
	wait(m.ready)
	wait(m.statsReady)
	program.Send(tickMsg(time.Now().Add(3 * time.Second)))
	wait(m.statsReady)
	initial := capture()
	if !strings.Contains(ansi.Strip(initial.Content), "CONTAINERS / compose") {
		t.Fatal("initial resource view missing")
	}
	if strings.Contains(initial.Content, "waiting for rate") {
		t.Fatal("second metrics poll did not populate network/disk rates")
	}
	t.Log("wide pane:\n" + ansi.Strip(initial.Content))
	key('m')
	if state := capture(); state.Screen != "metrics" || !strings.Contains(ansi.Strip(state.Content), "METRICS / collector") {
		t.Fatal("selected-container metrics view did not open")
	}
	key('m')
	if capture().Screen != "resources" {
		t.Fatal("metrics toggle did not return to resources")
	}
	for _, target := range initial.Zones {
		if target.Action == "image" {
			program.Send(tea.MouseClickMsg{X: target.X + 1, Y: target.Y, Button: tea.MouseLeft})
			break
		}
	}
	if capture().Resource != "image" {
		t.Fatal("mouse tab navigation failed")
	}
	key('3')
	program.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	state := capture()
	if state.Resource != "container" || state.Scope != "volume" {
		t.Fatal("volume relationship drill-down failed")
	}
	program.Send(tea.KeyPressMsg{Code: tea.KeyEscape})
	key('l')
	wait(m.contentReady)
	state = capture()
	if state.Screen != "logs" || !state.Follow || !strings.Contains(ansi.Strip(state.Content), "request completed") {
		t.Fatal("live log command did not reach the view")
	}
	key('f')
	if capture().Follow {
		t.Fatal("log follow did not pause")
	}
	program.Send(tea.KeyPressMsg{Code: tea.KeyEscape})
	program.Send(tea.WindowSizeMsg{Width: 80, Height: 24})
	compact := capture()
	if len(strings.Split(compact.Content, "\n")) != 24 {
		t.Fatal("resize did not update the view")
	}
	t.Log("compact pane:\n" + ansi.Strip(compact.Content))
	key('D')
	if !capture().Confirm {
		t.Fatal("delete confirmation did not open")
	}
	program.Send(tea.KeyPressMsg{Code: tea.KeyEscape})
	if capture().Confirm {
		t.Fatal("delete confirmation did not cancel")
	}
	key('q')
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("program shutdown: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("program did not quit")
	}
	if terminal.Len() == 0 {
		t.Fatal("renderer produced no output")
	}
}
