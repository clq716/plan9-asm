//go:build arm64 || plan9_record

package bigmod

import (
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortSweep compares products with special limbs, special multipliers and results next to the modulus with math/big.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			n := 1 + r.IntN(20)
			full := new(big.Int).Lsh(big.NewInt(1), uint(63*n))
			edge := func() *big.Int { // like portSweepEdge of the other ports, in 63-bit limbs
				v := new(big.Int)
				same, k := r.IntN(6) == 0, uint(0)
				var l uint64
				for i := range n {
					if i == 0 || !same {
						k = uint(r.IntN(63))
						l = []uint64{0, 1, portMask, portMask, portMask - 1, 1 << k, 1<<k - 1, portMask + 1 - 1<<k, r.Uint64() & portMask}[r.IntN(9)]
					}
					v.Lsh(v, 63).Or(v, new(big.Int).SetUint64(l))
				}
				return v
			}
			limbs := func(k int, v *big.Int) []uint {
				w := golden.Place[uint](k, n)
				for i := range w {
					w[i] = uint(new(big.Int).Rsh(v, uint(63*i)).Uint64()) & portMask
				}
				return w
			}
			x, y, m, s := edge(), edge(), edge(), edge()
			m.SetBit(m, 0, 1)
			switch i % 4 {
			case 0: // as bigmod calls it: x and y below m, d is 0; the result is often close to m
				x.Mod(x, m)
				y.Mod(y, m)
				s.SetInt64(0)
			case 1: // the multipliers f of the reduction are special: s = -f*m - x*y modulo 2^(63n)
				s.Mul(s, m).Add(s, new(big.Int).Mul(x, y)).Neg(s).Mod(s, full)
			case 2: // the same with d = 0
				if y.SetBit(y, 0, 1); true {
					x.Mul(x, m).Neg(x).Mul(x, new(big.Int).ModInverse(y, full)).Mod(x, full)
				}
				s.SetInt64(0)
			}
			inv := new(big.Int).ModInverse(m, new(big.Int).Lsh(big.NewInt(1), 63))
			m0inv := uint(-inv.Uint64() & portMask)
			f := new(big.Int).ModInverse(m, full)
			w := new(big.Int).Add(new(big.Int).Mul(x, y), s)
			f.Mul(f, w).Neg(f).Mod(f, full)
			w.Add(w, f.Mul(f, m)).Rsh(w, uint(63*n))
			d := limbs(i, s)
			over := im.Fn(d, limbs(i+1, x), limbs(i+2, y), limbs(i+3, m), m0inv)
			got := new(big.Int).SetUint64(uint64(over))
			for i := n - 1; i >= 0; i-- {
				got.Lsh(got, 63).Add(got, new(big.Int).SetUint64(uint64(d[i])))
			}
			if got.Cmp(w) != 0 {
				t.Fatalf("%s: n=%d d=%x a=%x b=%x m=%x: got %x want %x", im.Name, n, s, x, y, m, got, w)
			}
		}
	})
}
