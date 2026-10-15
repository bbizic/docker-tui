package docker

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

func decodeLines[T any](data []byte) ([]T, error) {
	var result []T
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var item T
		if err := json.Unmarshal(scanner.Bytes(), &item); err != nil {
			return nil, fmt.Errorf("decode Docker output: %w", err)
		}
		result = append(result, item)
	}
	return result, scanner.Err()
}

func csv(value string) []string {
	var parts []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

// ParseBytes accepts Docker's SI and binary units, including fractional values.
func ParseBytes(value string) (float64, error) {
	value = strings.TrimSpace(value)
	end := 0
	for end < len(value) && ((value[end] >= '0' && value[end] <= '9') || value[end] == '.') {
		end++
	}
	if end == 0 {
		return 0, fmt.Errorf("invalid byte quantity %q", value)
	}
	n, err := strconv.ParseFloat(value[:end], 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("invalid byte quantity %q", value)
	}
	units := map[string]float64{
		"": 1, "b": 1, "kb": 1e3, "mb": 1e6, "gb": 1e9, "tb": 1e12, "pb": 1e15,
		"kib": 1024, "mib": 1024 * 1024, "gib": 1024 * 1024 * 1024,
		"tib": 1024 * 1024 * 1024 * 1024, "pib": 1024 * 1024 * 1024 * 1024 * 1024,
	}
	multiplier, ok := units[strings.ToLower(strings.TrimSpace(value[end:]))]
	if !ok {
		return 0, fmt.Errorf("unknown byte unit in %q", value)
	}
	return n * multiplier, nil
}

func bytePair(value string) (float64, float64, error) {
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid Docker counter %q", value)
	}
	a, err := ParseBytes(parts[0])
	if err != nil {
		return 0, 0, err
	}
	b, err := ParseBytes(parts[1])
	return a, b, err
}

type statsWire struct {
	ID, CPUPerc, MemPerc, MemUsage, NetIO, BlockIO string
}

func percentage(value string) (float64, error) {
	n, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return 0, fmt.Errorf("invalid percentage %q", value)
	}
	return n, nil
}

func parseStats(data []byte, at time.Time) ([]Stats, error) {
	items, err := decodeLines[statsWire](data)
	if err != nil {
		return nil, err
	}
	var result []Stats
	for _, item := range items {
		// Docker emits placeholders for containers disappearing during a sample.
		if item.CPUPerc == "--" || item.CPUPerc == "" {
			continue
		}
		cpu, err := percentage(item.CPUPerc)
		if err != nil {
			return nil, fmt.Errorf("invalid CPU sample: %w", err)
		}
		mem, err := percentage(item.MemPerc)
		if err != nil {
			return nil, fmt.Errorf("invalid memory sample: %w", err)
		}
		used, limit, err := bytePair(item.MemUsage)
		if err != nil {
			return nil, err
		}
		rx, tx, err := bytePair(item.NetIO)
		if err != nil {
			return nil, err
		}
		read, write, err := bytePair(item.BlockIO)
		if err != nil {
			return nil, err
		}
		result = append(result, Stats{ID: item.ID, CPU: cpu, MemoryPercent: mem,
			MemoryUsed: used, MemoryLimit: limit, NetRX: rx, NetTX: tx,
			BlockRead: read, BlockWrite: write, At: at})
	}
	return result, nil
}
