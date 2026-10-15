package ui

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// brailleGraph uses two samples per character and four vertical dots per row.
// Every dot belongs to an observed sample; missing history remains empty.
func brailleGraph(values []float64, width, height int, ceiling float64, inverted bool) []string {
	if width < 1 || height < 1 {
		return nil
	}
	ceiling = max(ceiling, 1)
	values = visibleHistory(values, width)
	cells := make([][]rune, height)
	for y := range cells {
		cells[y] = make([]rune, width)
	}
	dots := [4][2]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}
	start := width*2 - len(values)
	for index, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			continue
		}
		x := start + index
		pixels := int(math.Ceil(min(value/ceiling, 1) * float64(height*4)))
		for p := 0; p < pixels; p++ {
			y := height*4 - 1 - p
			if inverted {
				y = p
			}
			cells[y/4][x/2] |= dots[y%4][x%2]
		}
	}
	rows := make([]string, height)
	for y, cells := range cells {
		var line strings.Builder
		baseline := height - 1
		if inverted {
			baseline = 0
		}
		for x, bits := range cells {
			switch {
			case bits != 0:
				line.WriteRune(0x2800 + bits)
			case (y == baseline || y == height/2) && x%4 == 0:
				line.WriteRune('·')
			default:
				line.WriteByte(' ')
			}
		}
		rows[y] = line.String()
	}
	return rows
}

func visibleHistory(values []float64, columns int) []float64 {
	return values[max(0, len(values)-max(0, columns)*2):]
}

func summary(values []float64) (average, peak float64) {
	count := 0
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		average += value
		peak = max(peak, value)
		count++
	}
	if count > 0 {
		average /= float64(count)
	}
	return average, peak
}

// Round up to stable, readable 1/2/5 decade scales instead of stretching every
// new sample to the top of the plot. CPU can exceed 100% on multiple cores.
func graphCeiling(peak, minimum float64) float64 {
	peak = max(peak, minimum, 1)
	magnitude := math.Pow(10, math.Floor(math.Log10(peak)))
	for _, step := range []float64{1, 2, 5, 10} {
		if step*magnitude >= peak {
			return step * magnitude
		}
	}
	return peak
}

func byteCeiling(peak float64) float64 {
	return math.Pow(2, math.Ceil(math.Log2(max(peak, 1024))))
}

func shortBytes(value float64) string {
	result := bytesLabel(value)
	result = strings.ReplaceAll(result, " ", "")
	result = strings.ReplaceAll(result, ".0", "")
	result = strings.ReplaceAll(result, "iB", "")
	return result
}

func historySpan(times []time.Time, columns int) string {
	if len(times) < 2 {
		return "collecting"
	}
	columns = max(1, columns)
	start := max(0, len(times)-columns*2)
	seconds := max(0, int(times[len(times)-1].Sub(times[start]).Seconds()))
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	return fmt.Sprintf("%dm%02ds", seconds/60, seconds%60)
}
