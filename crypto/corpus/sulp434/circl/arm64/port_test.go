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

// refValue returns x-y, plus p*2^448 if that is negative.
func refValue(x, y *big.Int) *big.Int {
	d := new(big.Int).Sub(x, y)
	if d.Sign() < 0 {
		d.Add(d, new(big.Int).Lsh(portP, 448))
	}
	return d
}

// portOperands returns two 896-bit numbers. In some cases a borrow or the carry of the correction runs through all words.
func portOperands(r *rand.Rand, i int) (x, y []uint64) {
	x, y = portRand(r, 14, i%8 > 3), portRand(r, 14, i%8 > 5)
	if i%4 == 1 {
		v := portDelta(r, 14)
		if i&32 != 0 { // x-y + p*2^448 is about 0
			v.Add(v, new(big.Int).Lsh(portP, 448))
		}
		y = portSet(14, v.Add(v, portInt(x)))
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
	s0, b := bits.Sub64(x[0], y[0], 0)
	s1, b := bits.Sub64(x[1], y[1], b)
	s2, b := bits.Sub64(x[2], y[2], b)
	s3, b := bits.Sub64(x[3], y[3], b)
	s4, b := bits.Sub64(x[4], y[4], b)
	s5, b := bits.Sub64(x[5], y[5], b)
	s6, b := bits.Sub64(x[6], y[6], b)
	s7, b := bits.Sub64(x[7], y[7], b)
	s8, b := bits.Sub64(x[8], y[8], b)
	s9, b := bits.Sub64(x[9], y[9], b)
	s10, b := bits.Sub64(x[10], y[10], b)
	s11, b := bits.Sub64(x[11], y[11], b)
	s12, b := bits.Sub64(x[12], y[12], b)
	s13, b := bits.Sub64(x[13], y[13], b)
	m := -b
	var k uint64
	s7, k = bits.Add64(s7, 0xFFFFFFFFFFFFFFFF&m, 0)
	s8, k = bits.Add64(s8, 0xFFFFFFFFFFFFFFFF&m, k)
	s9, k = bits.Add64(s9, 0xFFFFFFFFFFFFFFFF&m, k)
	s10, k = bits.Add64(s10, 0xFDC1767AE2FFFFFF&m, k)
	s11, k = bits.Add64(s11, 0x7BC65C783158AEA3&m, k)
	s12, k = bits.Add64(s12, 0x6CFC5FD681C52056&m, k)
	s13, _ = bits.Add64(s13, 0x0002341F27177344&m, k)
	z[0] = s0
	z[1] = s1
	z[2] = s2
	z[3] = s3
	z[4] = s4
	z[5] = s5
	z[6] = s6
	z[7] = s7
	z[8] = s8
	z[9] = s9
	z[10] = s10
	z[11] = s11
	z[12] = s12
	z[13] = s13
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
