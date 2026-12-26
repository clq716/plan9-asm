//go:build arm64 || plan9_record

package p434

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z *Fp, x *FpX2)

var portInv = new(big.Int).ModInverse(portP, portPow(448))

func refRdc(x []uint64) []uint64 {
	v := portInt(x)
	m := new(big.Int).Mul(v, portInv)
	m.Mod(m.Neg(m), portPow(448)) // m*p = -x mod 2^448
	v.Add(v, m.Mul(m, portP))
	if v.TrailingZeroBits() < 448 && v.Sign() != 0 {
		panic("wrong multiplier")
	}
	return portSet(7, v.Rsh(v, 448))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			w := portRand(rng, 14, i%4 == 1)
			switch i % 4 {
			case 2: // m consists of edge values: x = -m*p mod 2^448
				m := portInt(portRand(rng, 7, true))
				copy(w[:7], portSet(7, m.Neg(m.Mul(m, portP))))
				copy(w[7:], portRand(rng, 7, true))
			case 3: // the result is near 0 or 2^448, the last carry is lost in some of them
				m := portInt(portRand(rng, 7, i%8 == 3))
				v := new(big.Int).Lsh(portDelta(rng, 7), 448)
				w = portSet(14, v.Sub(v, m.Mul(m, portP)))
			}
			// one amd64 path overwrites x, so that gets a second copy
			in, x := portCopy(i, w), portCopy(i+1, w)
			want := refRdc(in)
			z := golden.Place[uint64](i, 7)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), in)
			im.Fn(portArr[Fp](z), portArr[FpX2](x))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s i=%d x=%x: %s", im.Name, i, in, d)
			}
			c.Out(z)
		}
	})
}

// portRdc is the best plain Go version found: one row per multiplier, using the three zero words of p+1.
func portRdc(z *Fp, x *FpX2) {
	t := *(*[14]uint64)(x[:14])
	var top uint64
	for i := 0; i < 7; i++ {
		var c, k uint64
		m, r := t[i], (*[5]uint64)(t[i+3:i+8])
		for j := 0; j < 4; j++ {
			hi, lo := bits.Mul64(m, P434p1[3+j])
			lo, k = bits.Add64(lo, r[j], 0)
			hi += k
			r[j], k = bits.Add64(lo, c, 0)
			c = hi + k
		}
		r[4], k = bits.Add64(r[4], c, top)
		top = k
	}
	copy(z[:7], t[7:])
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x FpX2
	copy(x[:], portRand(rng, 14, false))
	x[13] >>= 16
	var z Fp
	golden.Bench(b, impls, "call", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x)
		}
	})
	golden.Ref(b, "go", "call", 112, func(N int) {
		for i := 0; i < N; i++ {
			portRdc(&z, &x)
		}
	})
}
