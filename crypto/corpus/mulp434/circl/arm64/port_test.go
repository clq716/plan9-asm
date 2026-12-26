//go:build arm64 || plan9_record

package p434

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z *FpX2, x, y *Fp)

func refMul(x, y []uint64) []uint64 { return portSet(14, new(big.Int).Mul(portInt(x), portInt(y))) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			x := portCopy(i, portRand(rng, 7, i%4 >= 2))
			y := portCopy(i+1, portRand(rng, 7, i%8 >= 3))
			if i%16 == 15 {
				y = x
			}
			want := refMul(x, y)
			z := golden.Place[uint64](i, 14)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y)
			im.Fn(portArr[FpX2](z), portArr[Fp](x), portArr[Fp](y))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s x=%x y=%x: %s", im.Name, x, y, d)
			}
			c.Out(z)
		}
	})
}

// portMul is the best plain Go version found: one row per word of x, the high half of each product carried along.
func portMul(z *FpX2, x, y *Fp) {
	var c uint64
	for j := 0; j < 7; j++ {
		hi, lo := bits.Mul64(x[0], y[j])
		var k uint64
		z[j], k = bits.Add64(lo, c, 0)
		c = hi + k
	}
	z[7] = c
	for i := 1; i < 7; i++ {
		c = 0
		m, r := x[i], (*[8]uint64)(z[i:i+8])
		for j := 0; j < 7; j++ {
			hi, lo := bits.Mul64(m, y[j])
			lo, k := bits.Add64(lo, r[j], 0)
			hi += k
			r[j], k = bits.Add64(lo, c, 0)
			c = hi + k
		}
		r[7] = c
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y Fp
	copy(x[:], portRand(rng, 7, false))
	copy(y[:], portRand(rng, 7, false))
	var z FpX2
	w := [2]FpX2{{1, 2, 3, 4, 5, 6, 7}, {1, 2, 3, 4, 5, 6, 7}}
	// chained: the low half of each product is a factor of the next one; stream: independent products
	golden.Bench(b, impls, "chained", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w[i&1], (*Fp)(w[^i&1][:]), &y)
		}
	})
	golden.Ref(b, "go", "chained", 56, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&w[i&1], (*Fp)(w[^i&1][:]), &y)
		}
	})
	golden.Bench(b, impls, "stream", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "stream", 56, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&z, &x, &y)
		}
	})
}
