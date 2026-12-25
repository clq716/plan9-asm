package atomic

import (
	"fmt"
	satomic "sync/atomic"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/Casp1/linux_biscuit_and_golang_runtime_reading/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

// All versions are tested through the same function: did it swap, and which value did it find.
type casFn = func(p *uint64, old, new uint64) (swapped bool, found uint64, known bool)

var impls = []check.Impl[casFn]{
	{Name: "official", Need: "atomics", Fn: wrap(upstream.OfficialCasp1)},
	{Name: "opt", Need: "atomics", Fn: wrap(Casp1)},
}

// The values are arbitrary bits, not pointers that could be followed.
func bits(v *uint64) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(v)) }

func wrap(f func(*unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) bool) casFn {
	return func(p *uint64, old, new uint64) (bool, uint64, bool) {
		return f((*unsafe.Pointer)(unsafe.Pointer(p)), bits(&old), bits(&new)), 0, false
	}
}

// Reference: the definition.
func ref(p *uint64, old, new uint64) bool {
	if *p != old {
		return false
	}
	*p = new
	return true
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[casFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 600 {
			m, x := check.Place[uint64](k, 3), make([]uint64, 2)
			check.FillEdge(rng, m)
			check.FillEdge(rng, x)
			at := k % 3
			switch k % 4 {
			case 0, 1:
				x[0] = m[at]
			case 2: // one bit differs
				x[0] = m[at] ^ 1<<rng.IntN(64)
			}
			want := append([]uint64(nil), m...)
			ok, was := ref(&want[at], x[0], x[1]), m[at]
			c := rec.Case(im.Name, fmt.Sprint("swap=", ok), m, at, x)
			got, found, known := im.Fn(&m[at], x[0], x[1])
			if d := check.Diff(m, want); d != "" || got != ok || known && found != was {
				t.Fatalf("%s k=%d: %s swapped=%v found %#x", im.Name, k, d, got, found)
			}
			c.Out(m, got, found)
		}
	})
}

var x, y, word, own [2]check.Var

func prep(int) uint64 { return x[0].V[0] + y[0].V[0] }

// TestOrder checks what other threads may see: no update is lost, a swap publishes earlier
// writes, and a thread that finds the new value sees what was written before it, also when
// its compare-and-swap fails.
func TestOrder(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[casFn]) {
		const rounds = 1000
		p := func(v *check.Var) *uint64 { return (*uint64)(unsafe.Pointer(&v.V[0])) }
		c := rec.Case(im.Name, "lost updates")
		word[0].V[0] = 0
		add := func(uint64) {
			for {
				o := satomic.LoadUint64(p(&word[0]))
				if ok, _, _ := im.Fn(p(&word[0]), o, o+1); ok {
					return
				}
			}
		}
		last := check.Pair(rounds, prep, add, add)
		if n := uint64(*p(&word[0])); n != 2*last {
			t.Errorf("%s: %d of %d updates were lost", im.Name, 2*last-n, 2*last)
		}
		c.Out(*p(&word[0]))

		c = rec.Case(im.Name, "message passing")
		x[0].V[0], y[0].V[0] = 0, 0
		bad := [2]int{}
		check.Pair(rounds, prep,
			func(i uint64) {
				x[0].V[0] = i
				if ok, _, _ := im.Fn(p(&y[0]), uint64(i-1), uint64(i)); !ok {
					bad[0]++
				}
			},
			func(i uint64) {
				old := uint64(i) // succeeds without a change if the message is there
				if i%2 == 0 {
					old = uint64(i - 1) // fails if it is there
				}
				ok, _, _ := im.Fn(p(&y[0]), old, old)
				if ok == (i%2 == 1) && x[0].V[0] != i {
					bad[1]++
				}
			})
		if bad != [2]int{} {
			t.Errorf("%s: %d failed swaps, %d messages seen too early", im.Name, bad[0], bad[1])
		}
		c.Out(bad[:])

		c = rec.Case(im.Name, "store buffering")
		x[0].V[0], y[0].V[0], own[0].V[0], own[1].V[0] = 0, 0, 0, 0
		r := [2][]uint64{make([]uint64, rounds*32), make([]uint64, rounds*32)}
		last = check.Pair(rounds, prep,
			func(i uint64) {
				im.Fn(p(&x[0]), uint64(i-1), uint64(i))
				r[0][i] = uint64(satomic.LoadUint64(p(&y[0])))
			},
			func(i uint64) {
				im.Fn(p(&y[0]), uint64(i-1), uint64(i))
				r[1][i] = uint64(satomic.LoadUint64(p(&x[0])))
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
	p := (*uint64)(unsafe.Pointer(&word[0].V[0]))
	check.Bench(b, impls, "succeeds", 0, func(fn casFn, N int) {
		for i := 0; i < N; i++ {
			o := *p
			fn(p, o, o+1)
		}
	})
	check.Bench(b, impls, "fails", 0, func(fn casFn, N int) {
		for i := 0; i < N; i++ {
			fn(p, ^*p, 1)
		}
	})
	// Several threads count with a load, compare-and-swap loop and do about 150 ns of work in
	// between. The time is per thread and count, work included.
	check.Bench(b, impls, "loop+work/4-threads", 0, func(fn casFn, N int) {
		check.Threads(4, func(id int) {
			z := uint64(id)
			for i := 0; i < N; {
				o := satomic.LoadUint64(p)
				if ok, _, _ := fn(p, o, o+1); ok {
					i++
					for range 200 {
						z += z >> 3
					}
				}
			}
			own[id&1].V[1] = z
		})
	})
}
