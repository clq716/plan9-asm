//go:build arm64 || plan9_record

package bls12381

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a, b *fe)

// portOperands returns the operands a (any value) and b (below portLimit).
func portOperands(r *rand.Rand, i int) (a, b []uint64) {
	a, b = portRand(r, 6, i%3 == 1), portRand(r, 6, i%3 == 2)
	switch i % 8 {
	case 0, 1, 2: // reduced
		a = portSet(6, new(big.Int).Mod(portInt(a), portP))
	case 3: // the multipliers of the reduction have many words 0 and all ones
		return a, portSolve(r, a, portRand(r, 6, true))
	case 4: // one multiplier is 0
		m := portRand(r, 6, false)
		m[r.IntN(6)] = 0
		return a, portSolve(r, a, m)
	case 5: // near multiples of p
		v := new(big.Int).Mul(portP, big.NewInt(int64(r.IntN(2))))
		v.Add(v, portDelta(r, 6))
		a = portSet(6, v.Abs(v))
	case 6: // near the largest values
		v := portDelta(r, 6)
		a = portSet(6, v.Sub(portPow(384), v.Abs(v).Add(v, big.NewInt(1))))
		v = portDelta(r, 6)
		return a, portSet(6, v.Sub(portLimit, v.Abs(v).Add(v, big.NewInt(1))))
	}
	m := portP
	if i%5 == 0 {
		m = portLimit
	}
	return a, portSet(6, new(big.Int).Mod(portInt(b), m))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			a, b := portOperands(rng, i)
			a, b = portCopy(i, a), portCopy(i+1, b)
			v := refMul(a, b)
			if v.Cmp(portP) >= 0 {
				v.Sub(v, portP)
			}
			want := portSet(6, v)
			z := golden.Place[uint64](i, 6)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), a, b)
			im.Fn(portArr[fe](z), portArr[fe](a), portArr[fe](b))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s i=%d %x * %x: %s", im.Name, i, b, a, d)
			}
			c.Out(z)
			if i%8 < 4 { // the result may replace either operand
				u, v := portCopy(i, a), portCopy(i, b)
				im.Fn(portArr[fe](u), portArr[fe](u), portArr[fe](b))
				im.Fn(portArr[fe](v), portArr[fe](a), portArr[fe](v))
				if golden.Diff(u, want) != "" || golden.Diff(v, want) != "" {
					t.Fatalf("%s i=%d: another result if it replaces an operand", im.Name, i)
				}
			}
		}
	})
}

// portMul is the best plain Go version found: one pass per word that adds b[i]*a and the multiple of the modulus with two carries.
func portMul(z, a, b *fe) {
	var t fe
	for i := 0; i < 6; i++ {
		w := b[i]
		c, lo := bits.Mul64(w, a[0])
		lo, k := bits.Add64(lo, t[0], 0)
		c += k
		m := lo * inp
		d, l := bits.Mul64(m, modulus[0])
		_, k = bits.Add64(l, lo, 0)
		d += k
		for j := 1; j < 6; j++ {
			hi, lo := bits.Mul64(w, a[j])
			lo, k := bits.Add64(lo, t[j], 0)
			hi += k
			lo, k = bits.Add64(lo, c, 0)
			c = hi + k
			hi, l := bits.Mul64(m, modulus[j])
			lo, k = bits.Add64(lo, l, 0)
			hi += k
			t[j-1], k = bits.Add64(lo, d, 0)
			d = hi + k
		}
		t[5] = c + d
	}
	var s fe
	var k uint64
	for j := range s {
		s[j], k = bits.Sub64(t[j], modulus[j], k)
	}
	mask := -k
	for j := range s {
		z[j] = s[j]&^mask | t[j]&mask
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y, z fe
	copy(x[:], portSet(6, new(big.Int).Mod(portInt(portRand(rng, 6, false)), portP)))
	copy(y[:], portSet(6, new(big.Int).Mod(portInt(portRand(rng, 6, false)), portP)))
	// chained: each product is a factor of the next one; stream: independent products
	golden.Bench(b, impls, "chained", 48, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 48, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&x, &x, &y)
		}
	})
	golden.Bench(b, impls, "stream", 48, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "stream", 48, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&z, &x, &y)
		}
	})
	portOther(b, &x, &y, &z)
}
