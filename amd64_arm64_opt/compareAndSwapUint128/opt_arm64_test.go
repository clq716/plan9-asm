package lscq

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/compareAndSwapUint128/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(p *[2]uint64, old1, old2, new1, new2 uint64) bool

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "atomics", Enable: func() { lscq.SetLSE(true) }, Fn: check.Cast[optFn](lscq.OfficialCompareAndSwapUint128)},
	{Name: "official-llsc", Enable: func() { lscq.SetLSE(false) }, Fn: check.Cast[optFn](lscq.OfficialCompareAndSwapUint128)},
	{Name: "opt", Need: "atomics uscat", Fn: check.Cast[optFn](compareAndSwapUint128)},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 600 {
			m := check.Place[[2]uint64](k, 3)
			flat, v := unsafe.Slice(&m[0][0], 6), make([]uint64, 4)
			check.FillEdge(rng, flat)
			check.FillEdge(rng, v)
			at := k % 3
			if k%8 != 0 {
				v[0], v[1] = m[at][0], m[at][1]
			}
			switch k % 8 { // only one half differs, in one bit
			case 1:
				v[0] ^= 1 << rng.IntN(64)
			case 2:
				v[1] ^= 1 << rng.IntN(64)
			}
			want := append([]uint64(nil), flat...)
			ok := v[0] == m[at][0] && v[1] == m[at][1]
			if ok {
				copy(want[2*at:], v[2:])
			}
			c := rec.Case(im.Name, fmt.Sprint("swap=", ok), flat, at, v)
			got := im.Fn(&m[at], v[0], v[1], v[2], v[3])
			if d := check.Diff(flat, want); d != "" || got != ok {
				t.Fatalf("%s k=%d: %s swapped=%v", im.Name, k, d, got)
			}
			c.Out(flat, got)
		}
	})
}

var x, y, word [2]check.Var

func prep(int) uint64 { return x[0].V[0] + y[0].V[0] }

// TestOrder checks that no update is lost, that both halves change together, that a swap
// publishes earlier writes and that a thread which finds the new value sees them, also when
// its compare-and-swap fails.
func TestOrder(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		if im.Name == "official" {
			return // CASP without acquire and release: nothing is promised
		}
		const rounds = 1500
		c := rec.Case(im.Name, "lost updates")
		word[0].V = [2]uint64{}
		add := func(uint64) {
			for {
				o := word[0].V
				if im.Fn(&word[0].V, o[0], o[1], o[0]+1, o[1]+3) {
					return
				}
			}
		}
		last := check.Pair(rounds, prep, add, add)
		if word[0].V != [2]uint64{2 * last, 6 * last} {
			t.Errorf("%s: %v after %d updates", im.Name, word[0].V, 2*last)
		}
		c.Out(word[0].V[:])

		c = rec.Case(im.Name, "message passing")
		x[0].V[0], y[0].V = 0, [2]uint64{}
		bad := [2]int{}
		check.Pair(rounds, prep,
			func(i uint64) {
				x[0].V[0] = i
				if !im.Fn(&y[0].V, i-1, i-1, i, i) {
					bad[0]++
				}
			},
			func(i uint64) {
				old := i // succeeds without a change if the message is there
				if i%2 == 0 {
					old = i - 1 // fails if it is there
				}
				if im.Fn(&y[0].V, old, old, old, old) == (i%2 == 1) && x[0].V[0] != i {
					bad[1]++
				}
			})
		if bad != [2]int{} {
			t.Errorf("%s: %d failed swaps, %d messages seen too early", im.Name, bad[0], bad[1])
		}
		c.Out(bad[:])
	})
}

func BenchmarkOpt(b *testing.B) {
	p := &word[0].V
	check.Bench(b, impls, "succeeds", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(p, p[0], p[1], p[0]+1, p[1]+1)
		}
	})
	check.Bench(b, impls, "fails", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(p, p[0], ^p[1], 1, 1)
		}
	})
	check.Bench(b, impls, "loop+work/4-threads", 0, func(fn optFn, N int) {
		check.Threads(4, func(id int) {
			z := uint64(id)
			for i := 0; i < N; {
				o := *p
				if fn(p, o[0], o[1], o[0]+1, o[1]+1) {
					i++
					for range 200 {
						z += z >> 3
					}
				}
			}
			x[id&1].V[1] = z
		})
	})
}
