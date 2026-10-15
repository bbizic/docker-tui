// Package docker isolates Docker commands and their wire formats from the UI.
package docker

import (
	"context"
	"os/exec"
	"time"
)

type Container struct {
	ID, Name, Image, State, Status, Project, Service, Ports string
	Networks, Volumes                                       []string
}

type Image struct {
	ID, Size, Created string
	Tags              []string
}

type Volume struct {
	Name, Driver, Scope string
}

type Network struct {
	ID, Name, Driver, Scope string
}

type Context struct {
	Name, Description, Endpoint string
	Current                     bool
}

type Snapshot struct {
	Containers []Container
	Images     []Image
	Volumes    []Volume
	Networks   []Network
	At         time.Time
}

// Counters are cumulative bytes. The UI derives rates only between samples
// of the same container in the same context, never across a reset.
type Stats struct {
	ID                                          string
	CPU, MemoryPercent, MemoryUsed, MemoryLimit float64
	NetRX, NetTX, BlockRead, BlockWrite         float64
	At                                          time.Time
}

type Action struct {
	Kind, Verb, ID string
}

// DiskCategory contains Docker's rounded system-df summary for one resource type.
// Image and build-cache categories can share layers; their sum is not host usage.
type DiskCategory struct {
	Kind                        string
	Total, Active               int
	Size, Reclaimable           float64
	SizeKnown, ReclaimableKnown bool
}

type DiskUsage struct {
	Categories []DiskCategory
	At         time.Time
}

// Backend methods may run concurrently. Implementations must honor cancellation.
type Backend interface {
	Snapshot(context.Context, string) (Snapshot, error)
	Contexts(context.Context) ([]Context, error)
	Stats(context.Context, string) ([]Stats, error)
	DiskUsage(context.Context, string) (DiskUsage, error)
	Logs(context.Context, string, string) (string, error)
	Inspect(context.Context, string, string, string) (string, error)
	Act(context.Context, string, Action) error
	Shell(string, string, string) (*exec.Cmd, error)
}
