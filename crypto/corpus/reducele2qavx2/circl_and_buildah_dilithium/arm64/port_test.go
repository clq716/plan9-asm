//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, sign/internal/dilithium/field.go (BSD-3-Clause).

package dilithium

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]uint32)

const refQ = 8380417

// refOp is ReduceLe2Q of circl.
func refOp(p *[256]uint32) {
	for i, x := range p {
		x1 := x >> 23
		x2 := x & 0x7fffff
		p[i] = x2 + x1<<13 - x1
	}
}

const portMax = 1<<32 - 1 // largest valid coefficient

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []uint32{0, 1, 1<<13 - 1, 1 << 13, 1<<23 - 1, 1 << 23, 1<<23 + 1, refQ - 1, refQ, refQ + 1, 2 * refQ, 1<<31 - 1, 1 << 31, 511 << 23, 511<<23 - 1, 1<<32 - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 64; k++ {
			p := golden.Place[uint32](k, 256)
			group := "random"
			switch {
			case k < len(edges): // one value everywhere
				group = "constant"
				for i := range p {
					p[i] = edges[k]
				}
			case k%2 == 0:
				group = "edges"
				for i := range p {
					p[i] = edges[rng.IntN(len(edges))]
				}
			default:
				for i := range p {
					p[i] = uint32(rng.Uint64N(portMax + 1))
				}
			}
			x := (*[256]uint32)(p)
			want := *x
			refOp(&want)
			c := rec.Case(im.Name, group, p)
			im.Fn(x)
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(p)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := new([256]uint32)
	for i := range x {
		x[i] = uint32(rng.Uint64N(portMax + 1))
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x)
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refOp(x)
		}
	})
}
