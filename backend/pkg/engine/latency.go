package engine

import (
	"slices"
	"sync"
	"time"

	"nexus-feed/backend/pkg/types"
)

// latencyWindowSize is how many recent updates the percentiles describe.
const latencyWindowSize = 1000

type latencySample struct {
	at      time.Time
	elapsed time.Duration
}

// latencyWindow keeps the most recent samples in a ring, so old ones stop affecting the result.
type latencyWindow struct {
	mu      sync.Mutex
	samples []latencySample
	next    int
}

func (w *latencyWindow) record(sample latencySample) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.samples) < latencyWindowSize {
		w.samples = append(w.samples, sample)
		return
	}
	w.samples[w.next] = sample
	w.next = (w.next + 1) % latencyWindowSize
}

// stats returns the update rate and latency percentiles of the window.
func (w *latencyWindow) stats(now time.Time) types.LatencyStats {
	w.mu.Lock()
	samples := slices.Clone(w.samples)
	w.mu.Unlock()
	if len(samples) == 0 {
		return types.LatencyStats{}
	}

	oldest := samples[0].at
	for _, sample := range samples {
		if sample.at.Before(oldest) {
			oldest = sample.at
		}
	}
	slices.SortFunc(samples, func(a, b latencySample) int { return int(a.elapsed - b.elapsed) })
	percentile := func(p int) float64 {
		return float64(samples[(len(samples)-1)*p/100].elapsed.Nanoseconds()) / 1000
	}

	stats := types.LatencyStats{P50Micros: percentile(50), P99Micros: percentile(99)}
	if seconds := now.Sub(oldest).Seconds(); seconds > 0 {
		stats.UpdatesPerSec = float64(len(samples)) / seconds
	}
	return stats
}
