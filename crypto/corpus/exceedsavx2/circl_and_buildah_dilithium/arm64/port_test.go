//go:build arm64 || plan9_record

package dilithium

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]uint32, bound uint32) uint8

const refQ = 8380417

// refOp is the definition.
func refOp(p *[256]uint32, bound uint32) uint8 {
	for _, x := range p {
		if min(x, refQ-x) >= bound {
			return 1
		}
	}
	return 0
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		hits := [2]int{}
		run := func(group string, bound uint32, set func(i int) uint32) {
			t.Helper()
			p := golden.Place[uint32](k, 256)
			k++
			for i := range p {
				p[i] = set(i)
			}
			x := (*[256]uint32)(p)
			want := refOp(x, bound)
			hits[want]++
			c := rec.Case(im.Name, group, p, bound)
			got := im.Fn(x, bound)
			if got != want {
				t.Fatalf("%s %s k=%d bound=%d: got %d want %d", im.Name, group, k, bound, got, want)
			}
			c.Out(got)
		}
		// below returns a coefficient of absolute value less than bound
		below := func(bound uint32) uint32 {
			x := rng.Uint32N(bound)
			if x > 0 && rng.IntN(2) == 0 {
				x = refQ - x
			}
			return x
		}
		for pos := range 256 { // a single coefficient at the bound or just below it, on both sides
			bound := 1 + rng.Uint32N(refQ/2)
			for v, x := range []uint32{bound, refQ - bound, bound - 1, refQ - bound + 1} {
				run(fmt.Sprint("single", v), bound, func(i int) uint32 {
					if i == pos {
						return x % refQ
					}
					return below(bound)
				})
			}
		}
		for _, bound := range []uint32{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ - 1, refQ, 1<<31 - 1} {
			for _, x := range []uint32{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ - 2, refQ - 1} {
				run("constant", bound, func(int) uint32 { return x })
			}
			run("any", bound, func(int) uint32 { return rng.Uint32N(refQ) })
		}
		// the bounds of Dilithium: gamma1 - beta, gamma2 - beta, gamma2
		for _, bound := range []uint32{1<<17 - 78, 1<<19 - 196, (refQ-1)/88 - 78, (refQ-1)/32 - 196, (refQ - 1) / 32} {
			run("within", bound, func(int) uint32 { return below(bound) })
			run("any", bound, func(int) uint32 { return rng.Uint32N(refQ) })
		}
		if hits[0] < 500 || hits[1] < 500 {
			t.Fatal("unbalanced results ", hits)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	const bound = 1<<19 - 196
	x, y := new([256]uint32), new([256]uint32)
	for i := range x {
		x[i] = rng.Uint32N(bound)
		y[i] = refQ / 2
	}
	for _, in := range []struct {
		label string
		p     *[256]uint32
	}{{"within bound", x}, {"first exceeds", y}} {
		golden.Bench(b, impls, in.label, 1024, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(in.p, bound)
			}
		})
		golden.Ref(b, "go", in.label, 1024, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refOp(in.p, bound)
			}
		})
	}
}

var portSink uint8
