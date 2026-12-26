//go:build arm64 || plan9_record

package bls12381

import (
	"math/big"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

// The BLS12-381 base field modulus.
var portSweepP, _ = new(big.Int).SetString("1a0111ea397fe69a4b1ba7b6434bacd764774b84f38512bf6730d2a0f6b0f6241eabfffeb153ffffb9feffffffffaaab", 16)

var portSweepFull = new(big.Int).Lsh(big.NewInt(1), 384)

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

// portSweepPartner returns y such that x+y, x-y or y-x is special modulo 2^(64n).
func portSweepPartner(r *rand.Rand, n int, p, x *big.Int) *big.Int {
	y := portSweepEdge(r, n, p)
	switch r.IntN(4) {
	case 0:
		y.Sub(y, x)
	case 1:
		y.Add(y, x)
	case 2:
		y.Sub(x, y)
	}
	return y.Mod(y, new(big.Int).Lsh(big.NewInt(1), uint(64*n)))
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

// TestPortSweep compares sums and differences at the limits with math/big.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			x := portSweepEdge(r, 6, portSweepP)
			y := portSweepPartner(r, 6, portSweepP, x)
			w := new(big.Int)
			w.Add(x, y)
			if w.Mod(w, portSweepFull); w.Cmp(portSweepP) >= 0 {
				w.Sub(w, portSweepP)
			}
			w.Mod(w, portSweepFull)
			a, b, z := portSweepWords(i, 6, x), portSweepWords(i+1, 6, y), golden.Place[uint64](i, 6)
			im.Fn(portSweepAs[fe](z), portSweepAs[fe](a), portSweepAs[fe](b))
			if got := portSweepValue(z); got.Cmp(w) != 0 {
				t.Fatalf("%s: x=%x y=%x: got %x want %x", im.Name, x, y, got, w)
			}
		}
	})
}
