package docker

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseBytes(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{"0B", 0}, {"2.5kB", 2500}, {"1.5MiB", 1572864}, {"2 GiB", 2147483648},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ParseBytes(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"--", "NaNB", "-1B", "12XB", "1.2.3MB"} {
		if _, err := ParseBytes(input); err == nil {
			t.Errorf("accepted invalid quantity %q", input)
		}
	}
}

func TestStatsParsing(t *testing.T) {
	input := `{"ID":"abc","CPUPerc":"123.45%","MemPerc":"2.50%","MemUsage":"2.5MiB / 100MiB","NetIO":"2kB / 1kB","BlockIO":"1MB / 0B"}`
	at := time.Now()
	stats, err := parseStats([]byte(input), at)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].CPU != 123.45 || stats[0].NetRX != 2000 || stats[0].MemoryUsed != 2621440 || !stats[0].At.Equal(at) {
		t.Fatalf("unexpected sample: %+v", stats)
	}
	if _, err := parseStats([]byte(strings.ReplaceAll(input, "2kB / 1kB", "invalid")), at); err == nil {
		t.Fatal("malformed counters accepted")
	}
	if _, err := parseStats([]byte(strings.ReplaceAll(input, "123.45%", "NaN%")), at); err == nil {
		t.Fatal("non-finite CPU accepted")
	}
}

func TestSnapshotUsesComposeLabelsAndMergesImageTags(t *testing.T) {
	client := &CLI{Timeout: time.Second, run: func(ctx context.Context, args ...string) ([]byte, error) {
		if !reflect.DeepEqual(args[:2], []string{"--context", "remote"}) {
			t.Fatalf("missing context: %v", args)
		}
		switch args[2] {
		case "container":
			if !strings.Contains(args[len(args)-1], "com.docker.compose.project") {
				t.Fatal("missing Compose label")
			}
			return []byte(`{"ID":"abc","Name":"api","Image":"app:dev","State":"running","Project":"shop","Networks":"front,back","Mounts":"db_data"}`), nil
		case "image":
			return []byte("{\"ID\":\"sha256:123\",\"Repository\":\"app\",\"Tag\":\"dev\",\"Size\":\"10MB\"}\n{\"ID\":\"sha256:123\",\"Repository\":\"app\",\"Tag\":\"latest\",\"Size\":\"10MB\"}"), nil
		case "volume":
			return []byte(`{"Name":"db_data","Driver":"local","Scope":"local"}`), nil
		case "network":
			return []byte(`{"ID":"network-id","Name":"front","Driver":"bridge"}`), nil
		}
		return nil, errors.New("unexpected command")
	}}
	snapshot, err := client.Snapshot(context.Background(), "remote")
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Containers) != 1 || len(snapshot.Containers[0].Networks) != 2 || snapshot.Containers[0].Project != "shop" {
		t.Fatalf("bad containers: %+v", snapshot.Containers)
	}
	if len(snapshot.Images) != 1 || len(snapshot.Images[0].Tags) != 2 {
		t.Fatalf("bad image aggregation: %+v", snapshot.Images)
	}
}

func TestActionArgumentsAndEnvironmentContext(t *testing.T) {
	var got []string
	client := &CLI{Timeout: time.Second, run: func(ctx context.Context, args ...string) ([]byte, error) { got = args; return nil, nil }}
	if err := client.Act(context.Background(), "ssh-engine", Action{"container", "rm", "abc"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"--context", "ssh-engine", "container", "rm", "abc"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if err := client.Act(context.Background(), "", Action{"volume", "prune", ""}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"volume", "prune", "--force"}) {
		t.Fatalf("default environment overridden: %v", got)
	}
	for _, action := range []Action{{"context", "rm", "abc"}, {"volume", "start", "abc"}, {"container", "rm", ""}, {"container", "run", "abc"}} {
		if err := client.Act(context.Background(), "", action); err == nil {
			t.Errorf("invalid action accepted: %+v", action)
		}
	}
}

func TestReadTimeoutIsPassedToRunner(t *testing.T) {
	client := &CLI{Timeout: time.Millisecond, run: func(ctx context.Context, args ...string) ([]byte, error) { <-ctx.Done(); return nil, ctx.Err() }}
	_, err := client.Stats(context.Background(), "")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}

func TestShellArgumentsAreNotEvaluatedByHostShell(t *testing.T) {
	command, err := NewCLI().Shell("remote", "abc", "/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"docker", "--context", "remote", "exec", "-it", "abc", "/bin/sh"}
	if !reflect.DeepEqual(command.Args, want) {
		t.Fatalf("got %v", command.Args)
	}
}
