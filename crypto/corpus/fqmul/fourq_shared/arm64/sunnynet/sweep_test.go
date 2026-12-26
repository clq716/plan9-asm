//go:build arm64 || plan9_record

package fourq

import (
	"math/big"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

// p = 2^127 - 1
var portSweepP, _ = new(big.Int).SetString("7fffffffffffffffffffffffffffffff", 16)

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

// portSweepFactor returns y below limit such that x*y is special: modulo p or 2p, times 2^-(64n) modulo p, in
// its low half, in the multiplier -x*y/p of a Montgomery reduction, or in its high half.
func portSweepFactor(r *rand.Rand, n int, p, x, limit *big.Int) *big.Int {
	full := new(big.Int).Lsh(big.NewInt(1), uint(64*n))
	t, m := portSweepEdge(r, n, p), p
	switch r.IntN(6) {
	case 0:
		m = new(big.Int).Lsh(p, 1)
	case 1:
		t.Mul(t, full)
	case 2:
		m = full
	case 3:
		m = full
		t.Mul(t, p).Neg(t)
	case 4:
		if x.Sign() > 0 {
			t.Lsh(t, uint(64*n)).Div(t, x).Add(t, big.NewInt(r.Int64N(3)-1))
			return t.Mod(t, limit)
		}
	}
	y := new(big.Int).ModInverse(x, m)
	if y == nil {
		return t.Mod(t, limit)
	}
	y.Mul(y, t).Mod(y, m)
	if room := new(big.Int).Sub(limit, y); room.Cmp(m) > 0 {
		y.Add(y, new(big.Int).Mul(m, portSweepBelow(r, room.Div(room.Sub(room, big.NewInt(1)), m))))
	}
	return y.Mod(y, limit)
}

// portSweepFp returns a special number from 0 to p. With x it is solved so that the product with x is special.
func portSweepFp(r *rand.Rand, x *big.Int) *big.Int {
	limit := new(big.Int).Add(portSweepP, big.NewInt(1))
	if x != nil {
		return portSweepFactor(r, 2, portSweepP, x, limit)
	}
	v := portSweepEdge(r, 2, portSweepP)
	return v.Mod(v, limit)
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

// TestPortSweep compares results at the limits with math/big and, where 0 and p are possible, the reference.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		if im.Name == "legacy" {
			return // wrong for some of these inputs, see port.json
		}
		r := golden.NewRand(2024)
		for i := range 3000 {
			var x, y [2]*big.Int
			for j := range x {
				x[j], y[j] = portSweepFp(r, nil), portSweepFp(r, nil)
				if i%3 != 0 {
					y[j] = portSweepFp(r, x[r.IntN(j+1)])
					y[j].And(y[j], portSweepP)
				}
			}
			switch i % 16 {
			case 0:
				x[1] = x[0]
				y[1] = new(big.Int).Sub(portSweepP, y[0])
			case 1:
				x[1] = new(big.Int).Sub(portSweepP, x[0])
				y[1] = y[0]
			case 2:
				y[0], y[1] = x[1], x[0]
			case 3:
				y[0], y[1] = x[0], new(big.Int).Sub(portSweepP, x[1])
			}
			a, b, c := portSweepWords(i, 4, new(big.Int).Add(x[0], new(big.Int).Lsh(x[1], 128))), portSweepWords(i+1, 4, new(big.Int).Add(y[0], new(big.Int).Lsh(y[1], 128))), golden.Place[uint64](i, 4)
			im.Fn(portSweepAs[Fq](c), portSweepAs[Fq](a), portSweepAs[Fq](b))
			want := [2]*big.Int{new(big.Int).Sub(new(big.Int).Mul(x[0], y[0]), new(big.Int).Mul(x[1], y[1])), new(big.Int).Add(new(big.Int).Mul(x[0], y[1]), new(big.Int).Mul(x[1], y[0]))}
			for j, w := range want {
				got := portSweepValue(c[2*j : 2*j+2])
				w.Mod(w, portSweepP)
				if got.Cmp(portSweepP) > 0 || new(big.Int).Mod(got, portSweepP).Cmp(w) != 0 {
					t.Fatalf("%s: x=%x y=%x: component %d is %x, want %x", im.Name, x, y, j, got, w)
				}
			}
		}
	})
}
