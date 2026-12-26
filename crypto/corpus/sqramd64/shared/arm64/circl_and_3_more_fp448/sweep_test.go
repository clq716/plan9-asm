//go:build arm64 || plan9_record

package fp448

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

// portSweepRoot returns a number below limit whose square is special: modulo p, times 2^-(64n) modulo p, in its
// low half, in the multiplier -x*x/p of a Montgomery reduction, or in its high half.
func portSweepRoot(r *rand.Rand, n int, p, limit *big.Int) *big.Int {
	full := new(big.Int).Lsh(big.NewInt(1), uint(64*n))
	t, x := portSweepEdge(r, n, p), new(big.Int)
	switch kind := r.IntN(5); kind {
	case 0, 1:
		if kind == 1 {
			t.Mul(t, full)
		}
		for big.Jacobi(t.Mod(t, p), p) == -1 {
			t.Add(t, big.NewInt(1))
		}
		x.ModSqrt(t, p)
		if r.IntN(2) == 0 {
			x.Sub(p, x)
		}
		if y := new(big.Int).Add(x, p); y.Cmp(limit) < 0 && r.IntN(2) == 0 {
			x = y
		}
	case 2, 3: // odd squares are 1 modulo 8; every other bit of t can be reached
		m := new(big.Int).Set(t)
		for low := int64(0); low < 8; low++ {
			t.Set(m.Xor(m, big.NewInt(low^max(low-1, 0))))
			if kind == 3 {
				t.Mul(t, p).Neg(t).Mod(t, full)
			}
			if t.Uint64()&7 == 1 {
				break
			}
		}
		x.SetInt64(1)
		for k := 3; k < 64*n; k++ {
			if new(big.Int).Sub(new(big.Int).Mul(x, x), t).Bit(k) == 1 {
				x.SetBit(x, k-1, 1)
			}
		}
	default:
		x.Sqrt(t.Lsh(t, uint(64*n))).Add(x, big.NewInt(r.Int64N(3)-1))
	}
	return x.Mod(x, limit)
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

// TestPortSweep compares squares at the limits with math/big modulo p and the exact words with the reference.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 1500 {
			x := portSweepEdge(r, 7, portSweepP)
			if i%3 != 0 {
				x = portSweepRoot(r, 7, portSweepP, portSweepFull)
			}
			a, z := portSweepWords(i, 7, x), golden.Place[uint64](i, 7)
			im.Fn(portSweepAs[Elt](z), portSweepAs[Elt](a))
			var ref Elt
			refReset()
			refStore(&ref, refMul(refLoad(portSweepAs[Elt](a)), refLoad(portSweepAs[Elt](a))))
			w := new(big.Int).Mul(x, x)
			if got := portSweepValue(z); *portSweepAs[Elt](z) != ref || new(big.Int).Mod(got, portSweepP).Cmp(w.Mod(w, portSweepP)) != 0 {
				t.Fatalf("%s: x=%x: got %x, reference %x, want %x modulo p", im.Name, x, got, portSweepValue(unsafe.Slice((*uint64)(unsafe.Pointer(&ref)), 7)), w)
			}
		}
	})
}
