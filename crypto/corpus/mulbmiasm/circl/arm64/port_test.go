//go:build arm64 || plan9_record

package csidh

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(res, x, y *fp)

// portOperands returns the operands x (any value) and y (below portLimit).
func portOperands(r *rand.Rand, i int) (x, y []uint64) {
	x, y = portRand(r, 8, i%3 == 1), portRand(r, 8, i%3 == 2)
	switch i % 8 {
	case 0, 1, 2: // reduced
		x = portSet(8, new(big.Int).Mod(portInt(x), portP))
	case 3: // the multipliers of the reduction have many words 0 and all ones
		return x, portSolve(r, x, portRand(r, 8, true))
	case 4: // one multiplier is 0
		m := portRand(r, 8, false)
		m[r.IntN(8)] = 0
		return x, portSolve(r, x, m)
	case 5: // near multiples of p
		v := new(big.Int).Mul(portP, big.NewInt(int64(r.IntN(2))))
		v.Add(v, portDelta(r, 8))
		x = portSet(8, v.Abs(v))
	case 6: // near the largest values
		v := portDelta(r, 8)
		x = portSet(8, v.Sub(portPow(512), v.Abs(v).Add(v, big.NewInt(1))))
		v = portDelta(r, 8)
		return x, portSet(8, v.Sub(portLimit, v.Abs(v).Add(v, big.NewInt(1))))
	}
	m := portP
	if i%5 == 0 {
		m = portLimit
	}
	return x, portSet(8, new(big.Int).Mod(portInt(y), m))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			x, y := portOperands(rng, i)
			x, y = portCopy(i, x), portCopy(i+1, y)
			want := portSet(8, refMul(x, y))
			z := golden.Place[uint64](i, 8)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y)
			im.Fn(portArr[fp](z), portArr[fp](x), portArr[fp](y))
			if d := golden.Diff(z, want); d != "" {
				t.Fatalf("%s i=%d %x * %x: %s", im.Name, i, x, y, d)
			}
			c.Out(z)
			if i%8 < 4 { // the result may replace either operand
				u, v := portCopy(i, x), portCopy(i, y)
				im.Fn(portArr[fp](u), portArr[fp](u), portArr[fp](y))
				im.Fn(portArr[fp](v), portArr[fp](x), portArr[fp](v))
				if golden.Diff(u, want) != "" || golden.Diff(v, want) != "" {
					t.Fatalf("%s i=%d: another result if it replaces an operand", im.Name, i)
				}
			}
		}
	})
}

// portMul is the best plain Go version found: one pass per word that adds x[i]*y and the multiple of the modulus with two carries.
func portMul(z, x, y *fp) {
	var t fp
	for i := 0; i < 8; i++ {
		w := x[i]
		c, lo := bits.Mul64(w, y[0])
		lo, k := bits.Add64(lo, t[0], 0)
		c += k
		m := lo * pNegInv[0]
		d, l := bits.Mul64(m, p[0])
		_, k = bits.Add64(l, lo, 0)
		d += k
		for j := 1; j < 8; j++ {
			hi, lo := bits.Mul64(w, y[j])
			lo, k := bits.Add64(lo, t[j], 0)
			hi += k
			lo, k = bits.Add64(lo, c, 0)
			c = hi + k
			hi, l := bits.Mul64(m, p[j])
			lo, k = bits.Add64(lo, l, 0)
			hi += k
			t[j-1], k = bits.Add64(lo, d, 0)
			d = hi + k
		}
		t[7] = c + d
	}
	*z = t
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y, z fp
	copy(x[:], portSet(8, new(big.Int).Mod(portInt(portRand(rng, 8, false)), portP)))
	copy(y[:], portSet(8, new(big.Int).Mod(portInt(portRand(rng, 8, false)), portP)))
	// chained: each product is a factor of the next one; stream: independent products
	golden.Bench(b, impls, "chained", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 64, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&x, &x, &y)
		}
	})
	golden.Bench(b, impls, "stream", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "stream", 64, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&z, &x, &y)
		}
	})
}
