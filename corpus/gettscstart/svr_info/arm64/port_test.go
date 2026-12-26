//go:build arm64 || plan9_record

package tscinfo

import (
	"testing"
	"time"

	"plan9asm/internal/golden"
)

type portFn = func() uint64

// portRate measures ticks per nanosecond over d and returns bounds that hold even
// if the thread is interrupted between two readings.
func portRate(fn portFn, d time.Duration) (lo, hi float64) {
	t0 := time.Now()
	c0 := fn()
	t1 := time.Now()
	time.Sleep(d)
	t2 := time.Now()
	c1 := fn()
	t3 := time.Now()
	ticks := float64(c1 - c0)
	return (ticks - 1) / float64(t3.Sub(t0)), (ticks + 1) / float64(t2.Sub(t1))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		// The counter never runs backwards and does advance.
		c := rec.Case(im.Name, "monotonic")
		first := im.Fn()
		prev, back := first, 0
		for i := 0; i < 5000; i++ {
			next := im.Fn()
			if next < prev {
				back++
			}
			prev = next
		}
		if back != 0 || prev == first {
			t.Errorf("%s: %d steps backwards, from %d to %d", im.Name, back, first, prev)
		}
		c.Out(back, prev > first)

		// It advances with the wall clock, always at the same rate.
		c = rec.Case(im.Name, "rate")
		lo, hi := portRate(im.Fn, 5*time.Millisecond)
		same := true
		for i := 0; i < 3; i++ {
			l, h := portRate(im.Fn, 2*time.Millisecond)
			if l > hi*1.001 || h < lo*0.999 {
				t.Errorf("%s: between %.5f and %.5f ticks/ns, before %.5f to %.5f", im.Name, l, h, lo, hi)
				same = false
			}
		}
		if hi < 0.001 || lo > 10 {
			t.Errorf("%s: %.5f ticks/ns is not a time counter", im.Name, lo)
		}
		c.Out(same)
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn()
		}
	})
	golden.Ref(b, "std", "call", 0, func(N int) {
		start := time.Now()
		for i := 0; i < N; i++ {
			portSink = uint64(time.Since(start))
		}
	})
}
