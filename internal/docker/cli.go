package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type Runner func(context.Context, ...string) ([]byte, error)

type CLI struct {
	run     Runner
	Timeout time.Duration
}

func NewCLI() *CLI {
	return &CLI{run: runDocker, Timeout: 15 * time.Second}
}

// boundedBuffer keeps a pathological log line or inspect result from consuming
// unlimited memory. Return an explicit error rather than silently truncate JSON.
type boundedBuffer struct {
	bytes.Buffer
	overflow bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	const limit = 8 * 1024 * 1024
	n := len(p)
	remaining := limit - b.Len()
	if n > remaining {
		b.overflow = true
		p = p[:remaining]
	}
	_, _ = b.Buffer.Write(p)
	return n, nil
}

func runDocker(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.WaitDelay = 2 * time.Second
	var output boundedBuffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		message := strings.TrimSpace(output.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("docker: %s", message)
	}
	if output.overflow {
		return nil, fmt.Errorf("Docker output exceeds the 8 MiB display limit")
	}
	return output.Bytes(), nil
}

func contextArgs(name string, args ...string) []string {
	if name == "" {
		return args // Preserve Docker's DOCKER_HOST / DOCKER_CONTEXT precedence.
	}
	return append([]string{"--context", name}, args...)
}

func (c *CLI) call(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	return c.run(ctx, contextArgs(name, args...)...)
}

const containerFormat = `{"ID":{{json .ID}},"Name":{{json .Names}},"Image":{{json .Image}},"State":{{json .State}},"Status":{{json .Status}},"Project":{{json (.Label "com.docker.compose.project")}},"Service":{{json (.Label "com.docker.compose.service")}},"Ports":{{json .Ports}},"Networks":{{json .Networks}},"Mounts":{{json .Mounts}}}`

func (c *CLI) Snapshot(ctx context.Context, name string) (Snapshot, error) {
	var snapshot Snapshot
	data, err := c.call(ctx, name, "container", "ls", "--all", "--no-trunc", "--format", containerFormat)
	if err != nil {
		return snapshot, err
	}
	type wireContainer struct {
		ID, Name, Image, State, Status, Project, Service, Ports, Networks, Mounts string
	}
	containers, err := decodeLines[wireContainer](data)
	if err != nil {
		return snapshot, err
	}
	for _, item := range containers {
		snapshot.Containers = append(snapshot.Containers, Container{
			ID: item.ID, Name: item.Name, Image: item.Image, State: item.State,
			Status: item.Status, Project: item.Project, Service: item.Service,
			Ports: item.Ports, Networks: csv(item.Networks), Volumes: csv(item.Mounts),
		})
	}
	data, err = c.call(ctx, name, "image", "ls", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return snapshot, err
	}
	type wireImage struct{ ID, Repository, Tag, Size, CreatedSince string }
	images, err := decodeLines[wireImage](data)
	if err != nil {
		return snapshot, err
	}
	byID := make(map[string]int)
	for _, item := range images {
		index, exists := byID[item.ID]
		if !exists {
			index = len(snapshot.Images)
			byID[item.ID] = index
			snapshot.Images = append(snapshot.Images, Image{ID: item.ID, Size: item.Size, Created: item.CreatedSince})
		}
		snapshot.Images[index].Tags = append(snapshot.Images[index].Tags, item.Repository+":"+item.Tag)
	}
	data, err = c.call(ctx, name, "volume", "ls", "--format", "{{json .}}")
	if err != nil {
		return snapshot, err
	}
	snapshot.Volumes, err = decodeLines[Volume](data)
	if err != nil {
		return snapshot, err
	}
	data, err = c.call(ctx, name, "network", "ls", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return snapshot, err
	}
	snapshot.Networks, err = decodeLines[Network](data)
	if err != nil {
		return snapshot, err
	}
	sort.Slice(snapshot.Containers, func(i, j int) bool { return snapshot.Containers[i].Name < snapshot.Containers[j].Name })
	snapshot.At = time.Now()
	return snapshot, nil
}

func (c *CLI) Contexts(ctx context.Context) ([]Context, error) {
	data, err := c.call(ctx, "", "context", "ls", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	type wireContext struct {
		Name, Description, DockerEndpoint string
		Current                           bool
	}
	items, err := decodeLines[wireContext](data)
	var result []Context
	for _, item := range items {
		result = append(result, Context{item.Name, item.Description, item.DockerEndpoint, item.Current})
	}
	return result, err
}

func (c *CLI) Stats(ctx context.Context, name string) ([]Stats, error) {
	data, err := c.call(ctx, name, "stats", "--no-stream", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	return parseStats(data, time.Now())
}

func (c *CLI) Logs(ctx context.Context, name, id string) (string, error) {
	data, err := c.call(ctx, name, "logs", "--tail", "300", "--timestamps", id)
	return string(data), err
}

func validKind(kind string) bool {
	switch kind {
	case "container", "image", "volume", "network":
		return true
	}
	return false
}

func (c *CLI) Inspect(ctx context.Context, name, kind, id string) (string, error) {
	if !validKind(kind) || id == "" {
		return "", fmt.Errorf("invalid inspection target")
	}
	data, err := c.call(ctx, name, "inspect", "--type", kind, id)
	if err != nil {
		return "", err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, data, "", "  "); err != nil {
		return "", err
	}
	return pretty.String(), nil
}

func (c *CLI) Act(ctx context.Context, name string, action Action) error {
	if !validKind(action.Kind) {
		return fmt.Errorf("unsupported resource %q", action.Kind)
	}
	args := []string{action.Kind}
	switch action.Verb {
	case "start", "stop", "restart":
		if action.Kind != "container" || action.ID == "" {
			return fmt.Errorf("container action requires a target")
		}
		args = append(args, action.Verb, action.ID)
	case "rm":
		if action.ID == "" {
			return fmt.Errorf("remove requires a target")
		}
		args = append(args, "rm", action.ID) // Let Docker reject in-use resources.
	case "prune":
		args = append(args, "prune", "--force") // UI requires typed confirmation.
	default:
		return fmt.Errorf("unsupported action %q", action.Verb)
	}
	// Stopping several processes can legitimately exceed a read request timeout.
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	_, err := c.run(ctx, contextArgs(name, args...)...)
	return err
}

func (c *CLI) Shell(name, id, shell string) (*exec.Cmd, error) {
	if id == "" || shell == "" {
		return nil, fmt.Errorf("shell requires a container and executable")
	}
	return exec.Command("docker", contextArgs(name, "exec", "-it", id, shell)...), nil
}
