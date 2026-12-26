//go:build arm64 || plan9_record

// Origin: the plain Go code from cloudflare/circl, dh/sidh/internal/p434/arith_generic.go (BSD-3-Clause).

package p434

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z, x, y *FpX2)

func refValue(x, y *big.Int) *big.Int { return new(big.Int).Add(x, y) } // portSet drops the carry

// portOperands returns two 896-bit numbers. In some cases a carry runs through all words.
func portOperands(r *rand.Rand, i int) (x, y []uint64) {
	x, y = portRand(r, 14, i%8 > 3), portRand(r, 14, i%8 > 5)
	if i%4 == 1 {
		v := portDelta(r, 14)
		y = portSet(14, v.Sub(v, portInt(x)))
	}
	return x, y
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1600; i++ {
			x, y := portOperands(rng, i)
			x, y = portCopy(i, x), portCopy(i+1, y)
			want := portSet(14, refValue(portInt(x), portInt(y)))
			z := golden.Place[uint64](i, 14)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y)
			im.Fn(portArr[FpX2](z), portArr[FpX2](x), portArr[FpX2](y))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s i=%d x=%x y=%x: %s", im.Name, i, x, y, d)
			}
			c.Out(z)
			if i%4 == 0 { // z may be x or y
				u, v := portCopy(i, x), portCopy(i, y)
				im.Fn(portArr[FpX2](u), portArr[FpX2](u), portArr[FpX2](y))
				im.Fn(portArr[FpX2](v), portArr[FpX2](x), portArr[FpX2](v))
				if golden.Diff(u, want) != "" || golden.Diff(v, want) != "" {
					t.Fatalf("%s i=%d: another result if it replaces an operand", im.Name, i)
				}
			}
		}
	})
}

// The plain Go code below follows the generic code of cloudflare/circl (BSD-3-Clause), with the loops unrolled.
func portGo(z, x, y *FpX2) {
	var k uint64
	z[0], k = bits.Add64(x[0], y[0], 0)
	z[1], k = bits.Add64(x[1], y[1], k)
	z[2], k = bits.Add64(x[2], y[2], k)
	z[3], k = bits.Add64(x[3], y[3], k)
	z[4], k = bits.Add64(x[4], y[4], k)
	z[5], k = bits.Add64(x[5], y[5], k)
	z[6], k = bits.Add64(x[6], y[6], k)
	z[7], k = bits.Add64(x[7], y[7], k)
	z[8], k = bits.Add64(x[8], y[8], k)
	z[9], k = bits.Add64(x[9], y[9], k)
	z[10], k = bits.Add64(x[10], y[10], k)
	z[11], k = bits.Add64(x[11], y[11], k)
	z[12], k = bits.Add64(x[12], y[12], k)
	z[13], _ = bits.Add64(x[13], y[13], k)
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y, z FpX2
	copy(x[:14], portRand(rng, 14, false))
	copy(y[:14], portRand(rng, 14, false))
	x[13] >>= 14
	y[13] >>= 14
	// chained: each result is an operand of the next call; stream: independent calls
	golden.Bench(b, impls, "chained", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 112, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x, &x, &y)
		}
	})
	golden.Bench(b, impls, "stream", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "stream", 112, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&z, &x, &y)
		}
	})
}
