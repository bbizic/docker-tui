package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"docker-tui/internal/docker"
)

const historyLimit = 240

type metric struct {
	Sample                    docker.Stats
	CPU, Memory               []float64
	RXHistory, TXHistory      []float64
	ReadHistory, WriteHistory []float64
	Times                     []time.Time
	RX, TX, Read, Write       float64
	RateReady                 bool
}

func push(values []float64, value float64) []float64 {
	if len(values) >= historyLimit {
		values = values[len(values)-historyLimit+1:]
	}
	return append(values, value)
}

func rate(current, previous, seconds float64) float64 {
	if seconds <= 0 || current < previous {
		return 0
	}
	return (current - previous) / seconds
}

func (m *metric) add(sample docker.Stats) {
	seconds := sample.At.Sub(m.Sample.At).Seconds()
	m.RateReady = !m.Sample.At.IsZero() && seconds > 0 &&
		sample.NetRX >= m.Sample.NetRX && sample.NetTX >= m.Sample.NetTX &&
		sample.BlockRead >= m.Sample.BlockRead && sample.BlockWrite >= m.Sample.BlockWrite
	if m.RateReady {
		m.RX, m.TX = rate(sample.NetRX, m.Sample.NetRX, seconds), rate(sample.NetTX, m.Sample.NetTX, seconds)
		m.Read, m.Write = rate(sample.BlockRead, m.Sample.BlockRead, seconds), rate(sample.BlockWrite, m.Sample.BlockWrite, seconds)
	} else {
		m.RX, m.TX, m.Read, m.Write = 0, 0, 0, 0
	}
	m.record(sample)
}

// record keeps the series aligned. A missing rate is a gap, never a zero sample.
func (m *metric) record(sample docker.Stats) {
	m.Sample = sample
	m.CPU = push(m.CPU, sample.CPU)
	m.Memory = push(m.Memory, sample.MemoryUsed)
	if len(m.Times) >= historyLimit {
		m.Times = m.Times[len(m.Times)-historyLimit+1:]
	}
	m.Times = append(m.Times, sample.At)
	rx, tx, read, write := math.NaN(), math.NaN(), math.NaN(), math.NaN()
	if m.RateReady {
		rx, tx, read, write = m.RX, m.TX, m.Read, m.Write
	}
	m.RXHistory = push(m.RXHistory, rx)
	m.TXHistory = push(m.TXHistory, tx)
	m.ReadHistory = push(m.ReadHistory, read)
	m.WriteHistory = push(m.WriteHistory, write)
}

func bytesLabel(n float64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	index := 0
	for n >= 1024 && index < len(units)-1 {
		n /= 1024
		index++
	}
	if index == 0 {
		return fmt.Sprintf("%.0f %s", n, units[index])
	}
	return fmt.Sprintf("%.1f %s", n, units[index])
}

func spark(values []float64, width int, ceiling float64) string {
	if width <= 0 {
		return ""
	}
	if len(values) == 0 {
		return strings.Repeat("·", width)
	}
	if len(values) > width {
		values = values[len(values)-width:]
	}
	if ceiling <= 0 {
		for _, value := range values {
			ceiling = math.Max(ceiling, value)
		}
	}
	ceiling = math.Max(ceiling, 1)
	bars := []rune("▁▂▃▄▅▆▇█")
	var result strings.Builder
	result.WriteString(strings.Repeat("·", width-len(values)))
	for _, value := range values {
		level := int(math.Round(math.Max(0, math.Min(1, value/ceiling)) * 7))
		result.WriteRune(bars[level])
	}
	return result.String()
}
