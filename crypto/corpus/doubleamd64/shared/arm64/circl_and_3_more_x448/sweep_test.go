//go:build arm64 || plan9_record

package x448

import (
	"math/big"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

// p = 2^448 - 2^224 - 1
var portSweepP, _ = new(big.Int).SetString("fffffffffffffffffffffffffffffffffffffffffffffffffffffffeffffffffffffffffffffffffffffffffffffffffffffffffffffffff", 16)

var portSweepFull = new(big.Int).Lsh(big.NewInt(1), 448)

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

// portSweepPoint fills x and z so that one of them, their sum or their difference is special.
func portSweepPoint(r *rand.Rand, x, z *Elt) {
	u := portSweepEdge(r, 7, portSweepP)
	v := portSweepPartner(r, 7, portSweepP, u)
	*x, *z = *portSweepAs[Elt](portSweepWords(0, 7, u)), *portSweepAs[Elt](portSweepWords(0, 7, v))
}

func portSweepElt(e *Elt) *big.Int {
	return portSweepValue(unsafe.Slice((*uint64)(unsafe.Pointer(e)), 7))
}

func portSweepMul(x, y *big.Int) *big.Int {
	v := new(big.Int).Mul(x, y)
	return v.Mod(v, portSweepP)
}

func portSweepAdd(x, y *big.Int) *big.Int { return new(big.Int).Add(x, y) }

func portSweepSub(x, y *big.Int) *big.Int { return new(big.Int).Sub(x, y) }

// portSweepDouble returns the coordinates of twice the point (x:z), from the usual formulas.
func portSweepDouble(x, z *big.Int) (*big.Int, *big.Int) {
	a, b := portSweepAdd(x, z), portSweepSub(x, z)
	a, b = portSweepMul(a, a), portSweepMul(b, b)
	e := portSweepSub(a, b)
	return portSweepMul(a, b), portSweepMul(e, portSweepAdd(b, portSweepMul(e, big.NewInt(39082))))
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

// TestPortSweep compares doublings at the limits with math/big modulo p and the exact words with the reference.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 1500 {
			x, z := golden.New[Elt](i), golden.New[Elt](i+1)
			portSweepPoint(r, x, z)
			x0, z0 := *x, *z
			wx, wz := portSweepDouble(portSweepElt(x), portSweepElt(z))
			im.Fn(x, z)
			rx, rz := x0, z0
			refDouble(&rx, &rz)
			gx, gz := portSweepElt(x), portSweepElt(z)
			if *x != rx || *z != rz || gx.Mod(gx, portSweepP).Cmp(wx) != 0 || gz.Mod(gz, portSweepP).Cmp(wz) != 0 {
				t.Fatalf("%s: x=%x z=%x: got %x %x, reference %x %x", im.Name, x0, z0, *x, *z, rx, rz)
			}
		}
	})
}
