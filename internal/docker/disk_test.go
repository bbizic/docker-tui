package docker

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

const diskFixture = `{"Type":"Images","TotalCount":"12","Active":"5","Size":"2.5GB","Reclaimable":"1.2GB (48%)"}
{"Type":"Containers","TotalCount":"8","Active":"6","Size":"160MB","Reclaimable":"40MB (25%)"}
{"Type":"Local Volumes","TotalCount":"4","Active":"3","Size":"8GB","Reclaimable":"2GB (25%)"}
{"Type":"Build Cache","TotalCount":"32","Active":"2","Size":"1.5GB","Reclaimable":"1.1GB"}`

func TestDiskUsageUsesContextAndParsesDockerSummary(t *testing.T) {
	client := &CLI{Timeout: time.Second, run: func(ctx context.Context, args ...string) ([]byte, error) {
		want := []string{"--context", "remote", "system", "df", "--format", "{{json .}}"}
		if !reflect.DeepEqual(args, want) {
			t.Fatalf("arguments: %v", args)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("disk query has no timeout")
		}
		return []byte(diskFixture), nil
	}}
	usage, err := client.DiskUsage(context.Background(), "remote")
	if err != nil {
		t.Fatal(err)
	}
	if usage.At.IsZero() || len(usage.Categories) != 4 {
		t.Fatalf("incomplete report: %+v", usage)
	}
	images, cache := usage.Categories[0], usage.Categories[3]
	if images.Size != 2.5e9 || images.Reclaimable != 1.2e9 || images.Total != 12 || images.Active != 5 || !images.SizeKnown || !images.ReclaimableKnown {
		t.Fatalf("incorrect image summary: %+v", images)
	}
	if cache.Kind != "cache" || cache.Reclaimable != 1.1e9 {
		t.Fatalf("cache without percentage not parsed: %+v", cache)
	}
}

func TestDiskUsageDistinguishesUnknownFromEmpty(t *testing.T) {
	for _, size := range []string{"N/A", "-1B", "", "0B"} {
		input := `{"Type":"Local Volumes","TotalCount":"0","Active":"0","Size":"` + size + `","Reclaimable":"N/A"}`
		usage, err := parseDiskUsage([]byte(input), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		item := usage.Categories[0]
		if item.SizeKnown != (size == "0B") || item.ReclaimableKnown {
			t.Fatalf("unknown size presented as zero: %+v", item)
		}
	}
}

func TestDiskUsageRejectsMalformedReportsAndHonorsCancellation(t *testing.T) {
	for _, input := range []string{"", "not json",
		strings.Replace(diskFixture, "2.5GB", "garbage", 1),
		strings.Replace(diskFixture, `"Active":"5"`, `"Active":"99"`, 1),
		strings.Replace(diskFixture, `"TotalCount":"12"`, `"TotalCount":"-1"`, 1),
		diskFixture + "\n" + diskFixture,
	} {
		if _, err := parseDiskUsage([]byte(input), time.Now()); err == nil {
			t.Fatalf("accepted invalid report %q", input)
		}
	}
	client := &CLI{Timeout: time.Millisecond, run: func(ctx context.Context, args ...string) ([]byte, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	if _, err := client.DiskUsage(context.Background(), ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation not propagated: %v", err)
	}
}
