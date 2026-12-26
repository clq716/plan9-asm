//go:build arm64 || plan9_record

package p434

import (
	"math/big"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

// p = 2^216 * 3^137 - 1
var portSweepP, _ = new(big.Int).SetString("2341f271773446cfc5fd681c520567bc65c783158aea3fdc1767ae2ffffffffffffffffffffffffffffffffffffffffffffffffffffff", 16)

var portSweepFull = new(big.Int).Lsh(big.NewInt(1), 448)

// portSweepRedc returns (v + m*p) / 2^(64n) with the only m from 0 to 2^(64n)-1 that makes the division exact.
func portSweepRedc(v *big.Int) *big.Int {
	m := new(big.Int).ModInverse(portSweepP, portSweepFull)
	m.Mul(m, v).Neg(m).Mod(m, portSweepFull)
	return v.Add(v, m.Mul(m, portSweepP)).Rsh(v, uint(portSweepFull.BitLen()-1))
}

// portSweepEdge returns a number below 2^(64n) at the limits of the arithmetic modulo p: words 0, 1, 2^k,
// 2^k-1, -2^k, all ones and the words of p and its neighbours in every combination, sums of a few powers of
// two, multiples of p/2, p/3 and p/4 plus or minus little in one word, and the distance of all these from p and 2^(64n).
func portSweepEdge(r *rand.Rand, n int, p *big.Int) *big.Int {
	one, full, v := big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), uint(64*n)), new(big.Int)
	switch r.IntN(6) {
	case 0:
		return v.Sub(full, v.Add(portSweepEdge(r, n, p), one))
	case 1:
		v.Sub(p, portSweepEdge(r, n, p))
	case 2:
		d := big.NewInt(1 + r.Int64N(4))
		v.Mul(p, portSweepBelow(r, new(big.Int).Div(new(big.Int).Mul(full, d), p))).Div(v, d)
		v.Add(v, new(big.Int).Lsh(big.NewInt(r.Int64N(9)-4), uint(64*r.IntN(n))))
	case 3:
		for range 1 + r.IntN(4) {
			k := uint(r.IntN(64*n + 1))
			if r.IntN(2) == 0 {
				k &^= 31
			}
			v.Add(v, new(big.Int).Lsh(big.NewInt(int64(r.IntN(2)*2-1)), k))
		}
	default:
		for i := n - 1; i >= 0; i-- {
			k, q := uint(r.IntN(64)), new(big.Int).Rsh(p, uint(64*i)).Uint64()
			w := []uint64{0, 1, ^uint64(0), ^uint64(0), 1 << k, 1<<k - 1, -(1 << k), q + uint64(r.IntN(3)) - 1, ^q, r.Uint64()}[r.IntN(10)]
			v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w))
		}
	}
	return v.Mod(v, full)
}

// portSweepBelow returns a random number from 0 to m.
func portSweepBelow(r *rand.Rand, m *big.Int) *big.Int {
	v := new(big.Int)
	for i := 0; i <= m.BitLen()/64; i++ {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(r.Uint64()))
	}
	return v.Mod(v, new(big.Int).Add(m, big.NewInt(1)))
}

// portSweepAs returns the words w as the argument type of the function.
func portSweepAs[T any](w []uint64) *T { return (*T)(unsafe.Pointer(&w[0])) }

// portSweepWords returns v as n little-endian words in a guarded buffer.
func portSweepWords(k, n int, v *big.Int) []uint64 {
	w := golden.Place[uint64](k, n)
	for i := range w {
		w[i] = new(big.Int).Rsh(v, uint(64*i)).Uint64()
	}
	return w
}

func portSweepValue(w []uint64) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w[i]))
	}
	return v
}

// TestPortSweep compares reductions at the limits with math/big.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			x := portSweepEdge(r, 14, new(big.Int).Lsh(portSweepP, 448))
			if i%2 == 0 { // choose the multiplier m and the high half or the result
				m := portSweepEdge(r, 7, portSweepP)
				x = portSweepEdge(r, 7, portSweepP)
				x.Lsh(x, 448).Sub(x, m.Mul(m, portSweepP))
				if i%4 == 0 {
					x.And(x, new(big.Int).Sub(portSweepFull, big.NewInt(1)))
					x.Add(x, new(big.Int).Lsh(portSweepEdge(r, 7, portSweepP), 448))
				}
				x.Mod(x, new(big.Int).Lsh(big.NewInt(1), 896))
			}
			w := portSweepRedc(new(big.Int).Set(x))
			w.Mod(w, portSweepFull)
			a, z := portSweepWords(i, 14, x), golden.Place[uint64](i, 7)
			im.Fn(portSweepAs[Fp](z), portSweepAs[FpX2](a))
			if got := portSweepValue(z); got.Cmp(w) != 0 {
				t.Fatalf("%s: x=%x: got %x want %x", im.Name, x, got, w)
			}
		}
	})
}
