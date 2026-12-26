//go:build arm64 || plan9_record

// Origin: the plain Go code from cloudflare/circl, dh/sidh/internal/p434/arith_generic.go (BSD-3-Clause).

package p434

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x *Fp)

// refValue returns v-p, or v if that is negative.
func refValue(v *big.Int) *big.Int {
	if v.Cmp(portP) < 0 {
		return v
	}
	return new(big.Int).Sub(v, portP)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1600; i++ {
			w := portRand(rng, 7, i%8 > 5) // upstream only passes values below 2p
			switch i % 4 {
			case 0:
				w = portSet(7, new(big.Int).Mod(portInt(w), port2P))
			case 1: // x is close to 0, p or 2p
				v := new(big.Int).Mul(portP, big.NewInt(int64(rng.IntN(3))))
				w = portSet(7, v.Add(v, portDelta(rng, 7)))
			}
			want := portSet(7, refValue(portInt(w)))
			x := portCopy(i, w)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x)
			im.Fn(portArr[Fp](x))
			if d := golden.Diff(x, want); d != "" {
				t.Fatalf("%s i=%d x=%x: %s", im.Name, i, w, d)
			}
			c.Out(x)
		}
	})
}

// The plain Go code below follows the generic code of cloudflare/circl (BSD-3-Clause), with the loops unrolled.
func portGo(x *Fp) {
	d0, b := bits.Sub64(x[0], 0xFFFFFFFFFFFFFFFF, 0)
	d1, b := bits.Sub64(x[1], 0xFFFFFFFFFFFFFFFF, b)
	d2, b := bits.Sub64(x[2], 0xFFFFFFFFFFFFFFFF, b)
	d3, b := bits.Sub64(x[3], 0xFDC1767AE2FFFFFF, b)
	d4, b := bits.Sub64(x[4], 0x7BC65C783158AEA3, b)
	d5, b := bits.Sub64(x[5], 0x6CFC5FD681C52056, b)
	d6, b := bits.Sub64(x[6], 0x0002341F27177344, b)
	m := -b
	x[0] = x[0]&m | d0&^m
	x[1] = x[1]&m | d1&^m
	x[2] = x[2]&m | d2&^m
	x[3] = x[3]&m | d3&^m
	x[4] = x[4]&m | d4&^m
	x[5] = x[5]&m | d5&^m
	x[6] = x[6]&m | d6&^m
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x Fp
	copy(x[:7], portRand(rng, 7, false))
	x[6] >>= 14
	golden.Bench(b, impls, "chained", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x)
		}
	})
	golden.Ref(b, "go", "chained", 56, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x)
		}
	})
	var s [16]Fp // independent calls
	golden.Bench(b, impls, "stream", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&s[i&15])
		}
	})
	golden.Ref(b, "go", "stream", 56, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&s[i&15])
		}
	})
}
