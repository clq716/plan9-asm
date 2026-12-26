//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, sign/internal/dilithium/poly.go (BSD-3-Clause).

package dilithium

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p, q *[256]uint32)

// refOp is mulBy2toDGeneric of circl.
func refOp(p, q *[256]uint32) {
	for i := range p {
		p[i] = q[i] << 13
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 48; k++ {
			q, p := golden.Place[uint32](k, 256), golden.Place[uint32](k/2, 256)
			switch k % 3 {
			case 0: // no bits are lost
				for i := range q {
					q[i] = rng.Uint32N(1 << 19)
				}
			case 1:
				golden.Fill(rng, q)
			default:
				golden.FillEdge(rng, q)
			}
			group := "separate"
			if k/4%2 == 1 {
				group, p = "in place", q
			}
			var want [256]uint32
			x, y := (*[256]uint32)(p), (*[256]uint32)(q)
			refOp(&want, y)
			c := rec.Case(im.Name, group, q)
			im.Fn(x, y)
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(p)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y := new([256]uint32), new([256]uint32)
	golden.Fill(rng, y[:])
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x, y)
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refOp(x, y)
		}
	})
}
