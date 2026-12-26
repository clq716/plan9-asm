//go:build arm64 || plan9_record

package runtime

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func()

// portVar keeps a variable away from its neighbours' cache lines.
type portVar struct {
	_ [256]byte
	v uint64
	_ [256]byte
}

var portX, portY portVar

var portSeen atomic.Uint64 // keeps the loads of portPrep alive

func portPrep() uint64 { return portX.v + portY.v }

// portPair runs a and b on two threads, once per round 1..rounds. Before each
// round prep loads the variables into both caches as shared lines: a store then
// waits in the store buffer while a load hits, which makes reordering visible.
// The varying delay lets the two threads meet at different distances.
func portPair(rounds int, prep func() uint64, a, b func(i uint64)) {
	var at [2]struct {
		n atomic.Uint64
		_ [256]byte
	}
	var wg sync.WaitGroup
	for id, f := range []func(uint64){a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			meet := func(n uint64) {
				at[id].n.Store(n)
				for spin := 1; at[1-id].n.Load() < n; spin++ {
					if spin%10000 == 0 {
						runtime.Gosched()
					}
				}
			}
			seen := uint64(0)
			for i := uint64(1); i <= uint64(rounds); i++ {
				meet(2*i - 1)
				seen += prep()
				meet(2 * i)
				delay := i / 2 % 128
				if i&1 == uint64(id) {
					delay = 0
				}
				for ; delay > 0; delay-- {
				}
				f(i)
			}
			portSeen.Add(seen)
		}()
	}
	wg.Wait()
}

// TestPort runs two litmus tests. The plain accesses around the barrier are
// ordered by nothing else, so a missing or weaker barrier shows up as an outcome
// that a full fence forbids.
func TestPort(t *testing.T) {
	rounds := 40000
	if testing.Short() {
		rounds = 20000
	}
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		fence := im.Fn
		r1, r2 := make([]uint64, rounds+1), make([]uint64, rounds+1)

		// Store buffering: both threads store, then load the other variable.
		// At least one of them must see the other's store.
		portX.v, portY.v = 0, 0
		c := rec.Case(im.Name, "store-load")
		portPair(rounds, portPrep,
			func(i uint64) { portX.v = i; fence(); r1[i] = portY.v },
			func(i uint64) { portY.v = i; fence(); r2[i] = portX.v })
		bad := 0
		for i := 1; i <= rounds; i++ {
			if r1[i] < uint64(i) && r2[i] < uint64(i) {
				bad++
			}
		}
		if bad != 0 {
			t.Errorf("%s: store-load order violated in %d of %d rounds", im.Name, bad, rounds)
		}
		c.Out(bad, portX.v == uint64(rounds), portY.v == uint64(rounds))

		// Message passing: whoever sees the second store must see the first.
		portX.v, portY.v = 0, 0
		c = rec.Case(im.Name, "store-store load-load")
		portPair(rounds, portPrep,
			func(i uint64) { portX.v = i; fence(); portY.v = i },
			func(i uint64) { r1[i] = portY.v; fence(); r2[i] = portX.v })
		bad = 0
		for i := 1; i <= rounds; i++ {
			if r2[i] < r1[i] {
				bad++
			}
		}
		if bad != 0 {
			t.Errorf("%s: message passing violated in %d of %d rounds", im.Name, bad, rounds)
		}
		c.Out(bad, portX.v == uint64(rounds), portY.v == uint64(rounds))
	})
}

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "idle", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn()
		}
	})
	golden.Bench(b, impls, "after-store", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portX.v = uint64(i)
			fn()
		}
	})
}
