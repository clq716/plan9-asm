package tscinfo

import (
	"testing"
	"time"
)

// GetTSCStart runs CPUID (which serialises the pipeline) and then RDTSC, so
// consecutive calls must return strictly increasing tick counts.
func TestGetTSCStartMonotonic(t *testing.T) {
	prev := GetTSCStart()
	if prev == 0 {
		t.Fatal("GetTSCStart() = 0, want a non-zero tick count")
	}
	for i := 0; i < 2000; i++ {
		next := GetTSCStart()
		if next <= prev {
			t.Fatalf("call %d returned %d after %d, want a strictly larger value", i, next, prev)
		}
		prev = next
	}
}

// The counter must advance at a fixed rate that tracks the wall clock: the
// ticks of a second window have to match the rate measured over a first one.
func TestGetTSCStartRateMatchesWallClock(t *testing.T) {
	measure := func(d time.Duration) (uint64, time.Duration) {
		c0 := GetTSCStart()
		start := time.Now()
		time.Sleep(d)
		c1 := GetTSCStart()
		return c1 - c0, time.Since(start)
	}

	ticks1, wall1 := measure(80 * time.Millisecond)
	ticks2, wall2 := measure(80 * time.Millisecond)
	if ticks1 == 0 || ticks2 == 0 {
		t.Fatalf("tick deltas %d and %d over %v and %v, want non-zero values", ticks1, ticks2, wall1, wall2)
	}
	rate := float64(ticks1) / float64(wall1)
	// 0.1 ticks/ns is 100 MHz and 20 ticks/ns is 20 GHz.
	if rate < 0.1 || rate > 20 {
		t.Fatalf("tick rate %.3f ticks/ns is outside the 0.1..20 range", rate)
	}
	want := rate * float64(wall2)
	got := float64(ticks2)
	if got < want*0.9 || got > want*1.1 {
		t.Fatalf("second window: %d ticks in %v, want %.0f +-10%% (rate %.3f ticks/ns)", ticks2, wall2, want, rate)
	}
}

func BenchmarkGetTSCStart(b *testing.B) {
	var last uint64
	for i := 0; i < b.N; i++ {
		last = GetTSCStart()
	}
	if last == 0 {
		b.Fatal("GetTSCStart() = 0")
	}
}
