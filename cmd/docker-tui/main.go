package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/bbizic/docker-tui/internal/docker"
	"github.com/bbizic/docker-tui/internal/ui"
)

var version = "dev"

func main() {
	demo := flag.Bool("demo", false, "use an animated, isolated demo engine")
	contextName := flag.String("context", "", "Docker context (default: Docker environment)")
	shell := flag.String("shell", "sh", "executable to run for container shell access")
	interval := flag.Duration("interval", time.Second, "metrics and log refresh interval (at least 1s)")
	noMouse := flag.Bool("no-mouse", false, "disable mouse capture for terminal text selection")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		if info, ok := debug.ReadBuildInfo(); ok && version == "dev" && info.Main.Version != "" && info.Main.Version != "(devel)" {
			version = info.Main.Version
		}
		fmt.Println("docker-tui", version)
		return
	}
	if *interval < time.Second {
		fmt.Fprintln(os.Stderr, "--interval must be at least 1s")
		os.Exit(2)
	}
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments; use --help")
		os.Exit(2)
	}
	var backend docker.Backend = docker.NewCLI()
	if *demo {
		backend = docker.NewDemo()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	model := ui.New(ctx, backend, ui.Options{Context: *contextName, Shell: *shell, Demo: *demo, Mouse: !*noMouse, Interval: *interval})
	_, err := tea.NewProgram(model, tea.WithContext(ctx)).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "docker-tui:", err)
		os.Exit(1)
	}
}
