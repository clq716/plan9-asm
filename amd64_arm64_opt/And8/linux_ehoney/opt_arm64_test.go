package atomic

import (
	"fmt"
	satomic "sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/And8/linux_ehoney/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(ptr *uint8, val uint8)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: atomic.OfficialAnd8},
	{Name: "opt", Fn: And8},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 800 {
			m, v := check.Place[uint8](k, 8), make([]uint8, 1)
			check.FillEdge(rng, m)
			check.FillEdge(rng, v)
			at := k % 8
			want := append([]uint8(nil), m...)
			want[at] &= v[0]
			c := rec.Case(im.Name, "all", m, at, v[0])
			im.Fn(&m[at], v[0])
			if d := check.Diff(m, want); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(m)
		}
	})
}

var x, y, word [2]check.Var

func prep(int) uint64 { return x[0].V[0] + y[0].V[0] }

// TestOrder: two threads change different bytes, then different bits of one byte, and no
// change may be lost; a change publishes the writes before it.
func TestOrder(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		c := rec.Case(im.Name, "lost updates")
		p := (*[4]uint8)(unsafe.Pointer(&word[0].V[0]))
		w := (*uint32)(unsafe.Pointer(p))
		*w = ^uint32(0)
		lost := [2]int{}
		change := func(id int) func(uint64) {
			return func(i uint64) {
				at := uint64(id) * (i & 1) * 3 // the same byte in every second round
				bit := uint8(1) << (id + 1)
				for range 4 {
					im.Fn(&p[at], ^bit)
					if v := satomic.LoadUint32(w) >> (8 * at); v&uint32(bit) != 0 {
						lost[id]++
					}
					satomic.OrUint32(w, uint32(bit)<<(8*at))
				}
			}
		}
		check.Pair(1500, prep, change(0), change(1))
		if lost != [2]int{} || *w != ^uint32(0) {
			t.Errorf("%s: %v changes were lost, the word ends as %#x", im.Name, lost, *w)
		}
		c.Out(lost[:], *w)

		c = rec.Case(im.Name, "message passing")
		flag := (*[4]uint8)(unsafe.Pointer(&y[0].V[0]))
		early := 0
		x[0].V[0], y[0].V[0] = 0, 0
		check.Pair(3000, func(id int) uint64 {
			if id == 0 {
				*(*uint32)(unsafe.Pointer(flag)) = ^uint32(0)
			}
			return x[0].V[0]
		}, func(i uint64) {
			x[0].V[0] = i
			im.Fn(&flag[2], 0xfe)
		}, func(i uint64) {
			for range 4 {
				if v := satomic.LoadUint32((*uint32)(unsafe.Pointer(flag))); v != ^uint32(0) && x[0].V[0] != i {
					early++
				}
			}
		})
		if early != 0 {
			t.Errorf("%s: %d messages seen too early", im.Name, early)
		}
		c.Out(early)
	})
}

var bytes [262144]uint8

func BenchmarkOpt(b *testing.B) {
	check.Bench(b, impls, "same-byte", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&bytes[1], uint8(i))
		}
	})
	for _, n := range []int{4096, len(bytes)} {
		check.Bench(b, impls, fmt.Sprint(n/1024, "KB-walk"), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&bytes[i*61%n], uint8(i))
			}
		})
	}
	check.Bench(b, impls, "4-threads", 0, func(fn optFn, N int) {
		check.Threads(4, func(id int) {
			for i := 0; i < N; i++ {
				fn(&bytes[id], uint8(i))
			}
		})
	})
}
