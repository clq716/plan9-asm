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

type portFn = func(z, x, y *Fp)

// refValue returns (x+y mod 2^448) - 2p, or without the subtraction if that is negative.
func refValue(x, y *big.Int) *big.Int {
	s := new(big.Int).Add(x, y)
	s.Mod(s, portPow(448))
	if s.Cmp(port2P) >= 0 {
		s.Sub(s, port2P)
	}
	return s
}

// portOperands returns two 448-bit numbers. Upstream only passes values below 2p.
func portOperands(r *rand.Rand, i int) (x, y []uint64) {
	x, y = portRand(r, 7, i%16 > 11), portRand(r, 7, i%16 > 13)
	if i%4 < 2 {
		x = portSet(7, new(big.Int).Mod(portInt(x), port2P))
		y = portSet(7, new(big.Int).Mod(portInt(y), port2P))
	}
	if i%4 > 0 && i%16 < 12 { // the interesting value is x+y = 2p plus or minus very little
		v := new(big.Int).Set(port2P)
		y = portSet(7, v.Sub(v, portInt(x)).Add(v, portDelta(r, 7)))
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
			want := portSet(7, refValue(portInt(x), portInt(y)))
			z := golden.Place[uint64](i, 7)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y)
			im.Fn(portArr[Fp](z), portArr[Fp](x), portArr[Fp](y))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s i=%d x=%x y=%x: %s", im.Name, i, x, y, d)
			}
			c.Out(z)
			if i%8 == 3 { // the same operand twice, as in the squaring of an extension field element
				want := portSet(7, refValue(portInt(x), portInt(x)))
				im.Fn(portArr[Fp](z), portArr[Fp](x), portArr[Fp](x))
				if d := golden.Diff(z, want); d != "" {
					t.Fatalf("%s i=%d x=y=%x: %s", im.Name, i, x, d)
				}
			}
			if i%4 == 0 { // z may be x or y
				u, v := portCopy(i, x), portCopy(i, y)
				im.Fn(portArr[Fp](u), portArr[Fp](u), portArr[Fp](y))
				im.Fn(portArr[Fp](v), portArr[Fp](x), portArr[Fp](v))
				if golden.Diff(u, want) != "" || golden.Diff(v, want) != "" {
					t.Fatalf("%s i=%d: another result if it replaces an operand", im.Name, i)
				}
			}
		}
	})
}

// The plain Go code below follows the generic code of cloudflare/circl (BSD-3-Clause), with the loops unrolled.
func portGo(z, x, y *Fp) {
	s0, k := bits.Add64(x[0], y[0], 0)
	s1, k := bits.Add64(x[1], y[1], k)
	s2, k := bits.Add64(x[2], y[2], k)
	s3, k := bits.Add64(x[3], y[3], k)
	s4, k := bits.Add64(x[4], y[4], k)
	s5, k := bits.Add64(x[5], y[5], k)
	s6, _ := bits.Add64(x[6], y[6], k)
	d0, b := bits.Sub64(s0, 0xFFFFFFFFFFFFFFFE, 0)
	d1, b := bits.Sub64(s1, 0xFFFFFFFFFFFFFFFF, b)
	d2, b := bits.Sub64(s2, 0xFFFFFFFFFFFFFFFF, b)
	d3, b := bits.Sub64(s3, 0xFB82ECF5C5FFFFFF, b)
	d4, b := bits.Sub64(s4, 0xF78CB8F062B15D47, b)
	d5, b := bits.Sub64(s5, 0xD9F8BFAD038A40AC, b)
	d6, b := bits.Sub64(s6, 0x0004683E4E2EE688, b)
	m := -b
	z[0] = s0&m | d0&^m
	z[1] = s1&m | d1&^m
	z[2] = s2&m | d2&^m
	z[3] = s3&m | d3&^m
	z[4] = s4&m | d4&^m
	z[5] = s5&m | d5&^m
	z[6] = s6&m | d6&^m
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y, z Fp
	copy(x[:7], portRand(rng, 7, false))
	copy(y[:7], portRand(rng, 7, false))
	x[6] >>= 14
	y[6] >>= 14
	// chained: each result is an operand of the next call; stream: independent calls
	golden.Bench(b, impls, "chained", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 56, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x, &x, &y)
		}
	})
	golden.Bench(b, impls, "stream", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "stream", 56, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&z, &x, &y)
		}
	})
}
