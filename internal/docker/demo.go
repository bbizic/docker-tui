package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"slices"
	"sync"
	"time"
)

// Demo is an isolated in-memory engine; it never invokes Docker.
type Demo struct {
	mu      sync.Mutex
	data    Snapshot
	started time.Time
}

func NewDemo() *Demo {
	d := &Demo{started: time.Now()}
	names := []string{"api", "web", "worker", "postgres", "redis", "prometheus", "grafana", "collector", "migration", "playground"}
	images := []string{"acme/api:dev", "acme/web:dev", "acme/worker:dev", "postgres:17", "redis:7", "prom/prometheus:latest", "grafana/grafana:latest", "otel/collector:latest", "acme/api:dev", "alpine:3"}
	for i, name := range names {
		project, network := "storefront", "storefront_default"
		if i >= 5 && i <= 7 {
			project, network = "observability", "telemetry"
		}
		if i == 9 {
			project, network = "", "bridge"
		}
		state, status := "running", "Up 2 hours (healthy)"
		if i == 8 {
			state, status = "exited", "Exited (0) 25 minutes ago"
		}
		container := Container{ID: fmt.Sprintf("%064x", i+1), Name: name, Image: images[i],
			State: state, Status: status, Project: project, Service: name, Networks: []string{network}}
		if i == 0 {
			container.Networks = append(container.Networks, "telemetry")
			container.Ports = "0.0.0.0:8080->8080/tcp"
		}
		if i == 1 {
			container.Ports = "0.0.0.0:3000->3000/tcp"
		}
		if i == 3 || i == 5 || i == 6 {
			container.Volumes = []string{project + "_" + name + "_data"}
			d.data.Volumes = append(d.data.Volumes, Volume{Name: container.Volumes[0], Driver: "local", Scope: "local"})
		}
		d.data.Containers = append(d.data.Containers, container)
		if i != 8 {
			d.data.Images = append(d.data.Images, Image{ID: fmt.Sprintf("sha256:%064x", i+100), Tags: []string{images[i]}, Size: fmt.Sprintf("%d MB", 18+i*41), Created: "2 days ago"})
		}
	}
	for _, name := range []string{"storefront_default", "telemetry", "bridge", "host", "none"} {
		d.data.Networks = append(d.data.Networks, Network{ID: "demo-" + name, Name: name, Driver: "bridge", Scope: "local"})
	}
	return d
}

func (d *Demo) Snapshot(ctx context.Context, _ string) (Snapshot, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	copy := d.data
	copy.Containers = slices.Clone(d.data.Containers)
	copy.Images = slices.Clone(d.data.Images)
	copy.Volumes = slices.Clone(d.data.Volumes)
	copy.Networks = slices.Clone(d.data.Networks)
	copy.At = time.Now()
	return copy, ctx.Err()
}

func (d *Demo) Contexts(ctx context.Context) ([]Context, error) {
	return []Context{{Name: "demo", Description: "Simulated local engine", Endpoint: "in-memory", Current: true}}, ctx.Err()
}

func (d *Demo) Stats(ctx context.Context, _ string) ([]Stats, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(d.started).Seconds()
	var result []Stats
	for i, item := range d.data.Containers {
		if item.State != "running" {
			continue
		}
		phase := elapsed/4 + float64(i)
		used := (80 + float64(i)*22 + 25*(1+math.Sin(elapsed/9+float64(i)/5))) * 1024 * 1024
		result = append(result, Stats{ID: item.ID, At: now,
			CPU:        2 + float64(i)*1.3 + 12*(1+math.Sin(phase)) + 16*(1+math.Sin(elapsed/3)),
			MemoryUsed: used, MemoryLimit: 1024 * 1024 * 1024, MemoryPercent: used / (1024 * 1024 * 1024) * 100,
			NetRX: demoCounter(elapsed, float64(i+1)*11800, float64(i)/4), NetTX: demoCounter(elapsed, float64(i+1)*4300, 2+float64(i)/4),
			BlockRead: demoCounter(elapsed, float64(i+1)*2100, 1), BlockWrite: demoCounter(elapsed, float64(i+1)*3500, 3)})
	}
	return result, ctx.Err()
}

// Integral of a strictly positive, varying rate: traffic bursts remain
// cumulative counters, so the same rate calculation is exercised as live data.
func demoCounter(seconds, base, phase float64) float64 {
	return base * (seconds + 0.65*4*(math.Cos(phase)-math.Cos(seconds/4+phase)) + 0.2*(math.Cos(phase)-math.Cos(seconds+phase)))
}

func (d *Demo) Logs(ctx context.Context, _, id string) (string, error) {
	var logs string
	now := time.Now().Truncate(time.Second)
	for i := 40; i >= 0; i-- {
		at := now.Add(-time.Duration(i) * time.Second)
		logs += fmt.Sprintf("%s INFO request completed method=GET path=/health status=200 duration=%dms\n", at.Format(time.RFC3339), (at.Second()%13)+2)
	}
	return logs, ctx.Err()
}

func (d *Demo) Inspect(ctx context.Context, _, kind, id string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var value any = map[string]string{"kind": kind, "id": id, "mode": "demo"}
	if kind == "container" {
		for _, item := range d.data.Containers {
			if item.ID == id {
				value = item
			}
		}
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return string(data), err
}

func (d *Demo) Act(ctx context.Context, _ string, action Action) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if action.Kind == "container" {
		if action.Verb == "prune" {
			d.data.Containers = slices.DeleteFunc(d.data.Containers, func(c Container) bool { return c.State != "running" })
			return nil
		}
		for i := range d.data.Containers {
			item := &d.data.Containers[i]
			if item.ID != action.ID {
				continue
			}
			switch action.Verb {
			case "start", "restart":
				item.State, item.Status = "running", "Up just now"
			case "stop":
				item.State, item.Status = "exited", "Exited (0) just now"
			case "rm":
				if item.State == "running" {
					return fmt.Errorf("stop the container before deleting it")
				}
				d.data.Containers = slices.Delete(d.data.Containers, i, i+1)
			}
			return nil
		}
		return fmt.Errorf("container no longer exists")
	}
	return fmt.Errorf("demo only simulates container actions; no real resources were changed")
}

func (d *Demo) Shell(_, _, _ string) (*exec.Cmd, error) {
	return nil, fmt.Errorf("shell access requires a real Docker container; demo is isolated")
}
