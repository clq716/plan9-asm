//go:build arm64 || plan9_record

package cryptonight

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, y uint64) (lo, hi uint64)

// refMul128 adds the four products of 32-bit halves.
func refMul128(x, y uint64) (lo, hi uint64) {
	const m = 1<<32 - 1
	x0, x1, y0, y1 := x&m, x>>32, y&m, y>>32
	a := x0 * y0
	b := x1*y0 + a>>32
	c := x0*y1 + b&m
	return c<<32 | a&m, x1*y1 + b>>32 + c>>32
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 400; k++ {
			var v [2]uint64
			if k < 200 {
				golden.FillEdge(rng, v[:])
			} else {
				v[0], v[1] = rng.Uint64()>>(rng.Uint32()%64), rng.Uint64()>>(rng.Uint32()%64)
			}
			wlo, whi := refMul128(v[0], v[1])
			c := rec.Case(im.Name, fmt.Sprint("k", k/20), v[0], v[1])
			lo, hi := im.Fn(v[0], v[1])
			if lo != wlo || hi != whi {
				t.Fatalf("%s %#x * %#x: got %#x %#x want %#x %#x", im.Name, v[0], v[1], lo, hi, wlo, whi)
			}
			c.Out(lo, hi)
		}
	})
}

var sink uint64

func BenchmarkPort(b *testing.B) {
	const m = 0x9e3779b97f4a7c15
	golden.Bench(b, impls, "independent", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			lo, hi := fn(uint64(i), m)
			sink += lo ^ hi
		}
	})
	golden.Ref(b, "go", "independent", 16, func(N int) {
		for i := 0; i < N; i++ {
			hi, lo := bits.Mul64(uint64(i), m)
			sink += lo ^ hi
		}
	})
	golden.Bench(b, impls, "chain", 16, func(fn portFn, N int) {
		x := uint64(3)
		for i := 0; i < N; i++ {
			lo, hi := fn(x, m)
			x = lo ^ hi
		}
		sink += x
	})
	golden.Ref(b, "go", "chain", 16, func(N int) {
		x := uint64(3)
		for i := 0; i < N; i++ {
			hi, lo := bits.Mul64(x, m)
			x = lo ^ hi
		}
		sink += x
	})
}
