package atomicbitops

import (
	"fmt"
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/corpus/anduint32/atomicbitops_shared/arm64/upstream"
	"plan9asm/internal/check"
)

type optFn = func(addr *uint32, val uint32)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "atomics", Enable: func() { atomicbitops.SetLSE(true) }, Fn: atomicbitops.OfficialAndUint32},
	{Name: "official-llsc", Enable: func() { atomicbitops.SetLSE(false) }, Fn: atomicbitops.OfficialAndUint32},
	{Name: "opt", Need: "atomics", Fn: andUint32},
}

func ref(p *uint32, v uint32) { *p &= v }

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 400 {
			m, v := check.Place[uint32](k, 3), make([]uint32, 1)
			if k%2 == 0 {
				check.FillEdge(rng, m)
				check.FillEdge(rng, v)
			} else {
				check.Fill(rng, m)
				check.Fill(rng, v)
			}
			want := append([]uint32(nil), m...)
			ref(&want[k%3], v[0])
			c := rec.Case(im.Name, "all", m, k%3, v[0])
			im.Fn(&m[k%3], v[0])
			if d := check.Diff(m, want); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(m)
		}
	})
}

var x, y, word, own [2]check.Var

var words [32768 / 4 * 8]uint32

func prep(int) uint64 { return x[0].V[0] + y[0].V[0] }

// TestOrder checks what other threads may see: no update is lost, and the operation is a
// full barrier, as the single LSE instruction with acquire and release is.
func TestOrder(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		const rounds = 1500
		if im.Name == "official-llsc" {
			return // two instructions: a later load may pass the store
		}
		c := rec.Case(im.Name, "lost updates")
		p := (*uint32)(unsafe.Pointer(&word[0].V[0]))
		*p = ^uint32(0)
		lost := [2]int{}
		change := func(id int) func(uint64) {
			bit := uint32(1) << (20 * id)
			return func(uint64) {
				for range 4 {
					im.Fn(p, ^bit)
					if atomic.LoadUint32(p)&bit != 0 {
						lost[id]++
					}
					atomic.OrUint32(p, bit)
				}
			}
		}
		check.Pair(rounds, prep, change(0), change(1))
		if lost != [2]int{} || *p != ^uint32(0) {
			t.Errorf("%s: %v updates were lost, the word ends as %#x", im.Name, lost, *p)
		}
		c.Out(lost[:], *p)

		c = rec.Case(im.Name, "store buffering")
		x[0].V[0], y[0].V[0] = 0, 0
		r := [2][]uint64{make([]uint64, rounds*32), make([]uint64, rounds*32)}
		last := check.Pair(rounds, prep,
			func(i uint64) {
				x[0].V[0] = i
				im.Fn((*uint32)(unsafe.Pointer(&own[0].V[0])), uint32(i))
				r[0][i] = y[0].V[0]
			},
			func(i uint64) {
				y[0].V[0] = i
				im.Fn((*uint32)(unsafe.Pointer(&own[1].V[0])), uint32(i))
				r[1][i] = x[0].V[0]
			})
		n := 0
		for i := uint64(1); i <= last; i++ {
			if r[0][i] < i && r[1][i] < i {
				n++
			}
		}
		if n != 0 {
			t.Errorf("%s: store-load order violated in %d of %d rounds", im.Name, n, last)
		}
		c.Out(n)
	})
}

func BenchmarkOpt(b *testing.B) {
	check.Bench(b, impls, "same-word", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&words[0], uint32(i))
		}
	})
	for _, n := range []int{1024, len(words)} {
		check.Bench(b, impls, fmt.Sprint(n*4/1024, "KB-walk"), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&words[i%n], uint32(i))
			}
		})
	}
	check.Bench(b, impls, "2-threads", 0, func(fn optFn, N int) {
		check.Threads(2, func(int) {
			for i := 0; i < N; i++ {
				fn(&words[0], uint32(i))
			}
		})
	})
}
