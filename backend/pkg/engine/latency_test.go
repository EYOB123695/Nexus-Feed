package engine

import (
	"testing"
	"time"
)

func TestLatencyWindow(t *testing.T) {
	var w latencyWindow
	now := time.Now()
	if stats := w.stats(now); stats.P99Micros != 0 || stats.UpdatesPerSec != 0 {
		t.Errorf("empty window = %+v, want zeros", stats)
	}

	// Slow start-up samples must leave the window once enough new ones arrive.
	for i := 0; i < latencyWindowSize; i++ {
		w.record(latencySample{at: now.Add(-time.Hour), elapsed: time.Second})
	}
	for i := 1; i <= latencyWindowSize; i++ {
		w.record(latencySample{at: now.Add(-10 * time.Second), elapsed: time.Duration(i) * time.Microsecond})
	}
	stats := w.stats(now)
	if stats.P50Micros != 500 || stats.P99Micros != 990 {
		t.Errorf("p50 = %v, p99 = %v, want 500 and 990", stats.P50Micros, stats.P99Micros)
	}
	if stats.UpdatesPerSec != 100 {
		t.Errorf("rate = %v, want 100 per second", stats.UpdatesPerSec)
	}
}
