package docker

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (c *CLI) DiskUsage(ctx context.Context, name string) (DiskUsage, error) {
	data, err := c.call(ctx, name, "system", "df", "--format", "{{json .}}")
	if err != nil {
		return DiskUsage{}, err
	}
	return parseDiskUsage(data, time.Now())
}

func diskBytes(value string) (float64, bool, error) {
	value, _, _ = strings.Cut(value, "(")
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "", "n/a", "--", "-1", "-1b", "-1 b":
		return 0, false, nil
	}
	n, err := ParseBytes(value)
	return n, err == nil, err
}

func parseDiskUsage(data []byte, at time.Time) (DiskUsage, error) {
	type wireCategory struct {
		Type, TotalCount, Active, Size, Reclaimable string
	}
	rows, err := decodeLines[wireCategory](data)
	if err != nil {
		return DiskUsage{}, err
	}
	result := DiskUsage{At: at}
	seen := make(map[string]bool)
	for _, row := range rows {
		kind := map[string]string{"Images": "image", "Containers": "container", "Local Volumes": "volume", "Build Cache": "cache"}[row.Type]
		if kind == "" {
			continue
		}
		if seen[kind] {
			return DiskUsage{}, fmt.Errorf("duplicate disk-usage category %q", row.Type)
		}
		seen[kind] = true
		item := DiskCategory{Kind: kind}
		item.Total, err = strconv.Atoi(row.TotalCount)
		if err != nil || item.Total < 0 {
			return DiskUsage{}, fmt.Errorf("invalid disk-usage count for %s", row.Type)
		}
		item.Active, err = strconv.Atoi(row.Active)
		if err != nil || item.Active < 0 || item.Active > item.Total {
			return DiskUsage{}, fmt.Errorf("invalid active count for %s", row.Type)
		}
		item.Size, item.SizeKnown, err = diskBytes(row.Size)
		if err != nil {
			return DiskUsage{}, fmt.Errorf("%s size: %w", row.Type, err)
		}
		item.Reclaimable, item.ReclaimableKnown, err = diskBytes(row.Reclaimable)
		if err != nil {
			return DiskUsage{}, fmt.Errorf("%s reclaimable size: %w", row.Type, err)
		}
		result.Categories = append(result.Categories, item)
	}
	if len(result.Categories) == 0 {
		return DiskUsage{}, fmt.Errorf("Docker returned no disk-usage categories")
	}
	return result, nil
}

func (d *Demo) DiskUsage(ctx context.Context, _ string) (DiskUsage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	images := DiskCategory{Kind: "image", Total: len(d.data.Images), SizeKnown: true, ReclaimableKnown: true}
	for _, item := range d.data.Images {
		size, _ := ParseBytes(item.Size)
		images.Size += size
		used := false
		for _, container := range d.data.Containers {
			for _, tag := range item.Tags {
				used = used || container.Image == tag
			}
		}
		if used {
			images.Active++
		} else {
			images.Reclaimable += size
		}
	}
	containers := DiskCategory{Kind: "container", Total: len(d.data.Containers), SizeKnown: true, ReclaimableKnown: true}
	for _, item := range d.data.Containers {
		containers.Size += 24e6
		if item.State == "running" {
			containers.Active++
		} else {
			containers.Reclaimable += 24e6
		}
	}
	volumes := DiskCategory{Kind: "volume", Total: len(d.data.Volumes), SizeKnown: true, ReclaimableKnown: true}
	for _, volume := range d.data.Volumes {
		volumes.Size += 2.4e9
		used := false
		for _, container := range d.data.Containers {
			for _, name := range container.Volumes {
				used = used || name == volume.Name
			}
		}
		if used {
			volumes.Active++
		} else {
			volumes.Reclaimable += 2.4e9
		}
	}
	return DiskUsage{At: time.Now(), Categories: []DiskCategory{images, containers, volumes,
		{Kind: "cache", Total: 42, Active: 6, Size: 3.2e9, Reclaimable: 2.8e9, SizeKnown: true, ReclaimableKnown: true},
	}}, ctx.Err()
}
