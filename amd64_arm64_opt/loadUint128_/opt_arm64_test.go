package atomic2

import (
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/loadUint128_/upstream"
)

// pair has the layout of the 16 bytes that are read.
type pair struct{ a, b uint64 }

type optFn = func(p *pair) pair

func wrap(f func(*unsafe.Pointer) (unsafe.Pointer, uint64)) optFn {
	g := check.Cast[func(*pair) (uint64, uint64)](f) // any 64-bit value, not only valid pointers
	return func(p *pair) pair {
		a, b := g(p)
		return pair{a, b}
	}
}

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: wrap(upstream.OfficialLoadUint128_)},
	{Name: "opt", Need: "uscat", Fn: wrap(loadUint128_)},
}

// store writes 16 bytes in one access with release semantics.
func store(p *pair, v pair)

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 200 {
			m := check.Place[pair](k, 3) // 48 bytes that touch an inaccessible page
			check.Fill(rng, unsafe.Slice(&m[0].a, 6))
			c := rec.Case(im.Name, "all", unsafe.Slice(&m[0].a, 6), k%3)
			got := im.Fn(&m[k%3])
			if got != m[k%3] {
				t.Fatalf("%s k=%d: got %x, want %x", im.Name, k, got, m[k%3])
			}
			c.Out(got.a, got.b)
		}
	})
}

var x, y [2]check.Var // y[0].V is 16-byte aligned

var shared = (*pair)(unsafe.Pointer(&y[0].V))

func prep(int) uint64 { return x[0].V[0] + y[0].V[0] }

// TestOrder checks that both halves always belong together, that a load which sees a new
// value also sees everything written before it, and that the load does not pass an
// earlier atomic store.
func TestOrder(t *testing.T) {
	if uintptr(unsafe.Pointer(shared))%16 != 0 {
		t.Fatal("not aligned")
	}
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		const rounds = 3000
		c := rec.Case(im.Name, "message passing")
		x[0].V[0], *shared = 0, pair{}
		torn, early := 0, 0
		check.Pair(rounds, prep,
			func(i uint64) {
				x[0].V[0] = i
				store(shared, pair{i, i})
			},
			func(i uint64) {
				for range 4 {
					v := im.Fn(shared)
					if v.a != v.b {
						torn++
					}
					if v.a == i && x[0].V[0] != i {
						early++
					}
				}
			})
		if torn != 0 || early != 0 {
			t.Errorf("%s: %d torn reads, %d messages seen too early", im.Name, torn, early)
		}
		c.Out(torn, early)

		c = rec.Case(im.Name, "store buffering")
		x[0].V[0], *shared = 0, pair{}
		r := [2][]uint64{make([]uint64, rounds*32), make([]uint64, rounds*32)}
		last := check.Pair(rounds, prep,
			func(i uint64) { atomic.StoreUint64(&x[0].V[0], i); r[0][i] = im.Fn(shared).a },
			func(i uint64) { atomic.StoreUint64(&y[0].V[0], i); r[1][i] = atomic.LoadUint64(&x[0].V[0]) })
		n := 0
		for i := uint64(1); i <= last; i++ {
			if r[0][i] < i && r[1][i] < i {
				n++
			}
		}
		if n != 0 {
			t.Errorf("%s: the load passed the store in %d of %d rounds", im.Name, n, last)
		}
		c.Out(n)
	})
}

var sink [8]check.Var

func BenchmarkOpt(b *testing.B) {
	loop := func(id int, fn optFn, N int) {
		s := uint64(0)
		for i := 0; i < N; i++ {
			v := fn(shared)
			s += v.a ^ v.b
		}
		sink[id].V[0] = s
	}
	check.Bench(b, impls, "1-reader", 0, func(fn optFn, N int) { loop(0, fn, N) })
	check.Bench(b, impls, "4-readers", 0, func(fn optFn, N int) { check.Threads(4, func(id int) { loop(id, fn, N) }) })
	big := make([]pair, 1<<18) // 4 MB
	check.Bench(b, impls, "4MB-walk", 0, func(fn optFn, N int) {
		s := uint64(0)
		for i := 0; i < N; i++ {
			v := fn(&big[i*4%len(big)])
			s += v.a ^ v.b
		}
		sink[0].V[0] = s
	})
}
