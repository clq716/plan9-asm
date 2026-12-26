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

// refValue returns x-y, plus 2p if that is negative.
func refValue(x, y *big.Int) *big.Int {
	d := new(big.Int).Sub(x, y)
	if d.Sign() < 0 {
		d.Add(d, port2P)
	}
	return d
}

// portOperands returns two 448-bit numbers. Upstream only passes values below 2p.
func portOperands(r *rand.Rand, i int) (x, y []uint64) {
	x, y = portRand(r, 7, i%16 > 11), portRand(r, 7, i%16 > 13)
	if i%4 < 2 {
		x = portSet(7, new(big.Int).Mod(portInt(x), port2P))
		y = portSet(7, new(big.Int).Mod(portInt(y), port2P))
	}
	if i%4 > 0 && i%16 < 12 { // the interesting value is x-y = 0 or -2p plus or minus very little
		v := new(big.Int).Mul(port2P, big.NewInt(int64(-(i>>4)&1)))
		y = portSet(7, v.Sub(portInt(x), v).Add(v, portDelta(r, 7)))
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
	s0, b := bits.Sub64(x[0], y[0], 0)
	s1, b := bits.Sub64(x[1], y[1], b)
	s2, b := bits.Sub64(x[2], y[2], b)
	s3, b := bits.Sub64(x[3], y[3], b)
	s4, b := bits.Sub64(x[4], y[4], b)
	s5, b := bits.Sub64(x[5], y[5], b)
	s6, b := bits.Sub64(x[6], y[6], b)
	m := -b
	var k uint64
	z[0], k = bits.Add64(s0, 0xFFFFFFFFFFFFFFFE&m, 0)
	z[1], k = bits.Add64(s1, 0xFFFFFFFFFFFFFFFF&m, k)
	z[2], k = bits.Add64(s2, 0xFFFFFFFFFFFFFFFF&m, k)
	z[3], k = bits.Add64(s3, 0xFB82ECF5C5FFFFFF&m, k)
	z[4], k = bits.Add64(s4, 0xF78CB8F062B15D47&m, k)
	z[5], k = bits.Add64(s5, 0xD9F8BFAD038A40AC&m, k)
	z[6], _ = bits.Add64(s6, 0x0004683E4E2EE688&m, k)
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
