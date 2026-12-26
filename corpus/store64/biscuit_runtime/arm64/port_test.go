//go:build arm64 || plan9_record

package runtime

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*uint64, uint64)

func refStore64(p *uint64, v uint64) { atomic.StoreUint64(p, v) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(9, 64) {
			for at := 0; at < n; at++ {
				got, v := golden.Place[uint64](at, n), make([]uint64, 1)
				golden.FillEdge(rng, got)
				golden.FillEdge(rng, v)
				want := append([]uint64(nil), got...)
				refStore64(&want[at], v[0])
				c := rec.Case(im.Name, fmt.Sprint("n", n), got, at, v[0])
				im.Fn(&got[at], v[0])
				if d := golden.Diff(got, want); d != "" {
					t.Fatalf("%s n=%d at=%d: %s", im.Name, n, at, d)
				}
				c.Out(got)
			}
		}
	})
}

// portVar keeps a variable away from its neighbours' cache lines.
type portVar struct {
	_ [256]byte
	v uint64
	_ [256]byte
}

var portData, portFlag portVar

var portSeen atomic.Uint64 // keeps the loads of portPrep alive

// portPrep leaves the flag in the cache of the writer (thread 0) and the data in
// the cache of the reader. If the two stores were not ordered, the flag could
// then become visible at once while the reader still hits the old data.
func portPrep(id int) uint64 {
	if id == 0 {
		return atomic.AddUint64(&portFlag.v, 0)
	}
	return portData.v
}

// portPair runs a and b on two threads, once per round 1..rounds, after prep has
// put the variables into the wanted caches. The varying delay lets the two
// threads meet at different distances.
func portPair(rounds int, prep func(id int) uint64, a, b func(i uint64)) {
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
				seen += prep(id)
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

// TestPortOrder checks what other threads may see: the store publishes the plain
// store before it, and a reader never sees half of a value.
func TestPortOrder(t *testing.T) {
	rounds := 60000
	if testing.Short() {
		rounds = 20000
	}
	rec := golden.Open(t, "order")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portData.v, portFlag.v = 0, 0
		late, torn := 0, 0
		c := rec.Case(im.Name, "publish")
		portPair(rounds, portPrep,
			func(i uint64) { portData.v = i; im.Fn(&portFlag.v, i<<32|i) },
			func(i uint64) {
				f := atomic.LoadUint64(&portFlag.v)
				d := portData.v
				if f>>32 != f&0xffffffff {
					torn++
				}
				if d < f>>32 {
					late++
				}
			})
		if late != 0 || torn != 0 {
			t.Errorf("%s: of %d rounds, data older than the flag in %d, torn value in %d", im.Name, rounds, late, torn)
		}
		c.Out(late, torn, portData.v == uint64(rounds), portFlag.v == uint64(rounds)<<32|uint64(rounds))
	})
}

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "store", 8, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&portFlag.v, uint64(i))
		}
	})
	golden.Ref(b, "go", "store", 8, func(N int) {
		for i := 0; i < N; i++ {
			atomic.StoreUint64(&portFlag.v, uint64(i))
		}
	})
}
