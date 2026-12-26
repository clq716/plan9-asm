//go:build arm64 || plan9_record

package bls12381

import (
	"math/big"
	"math/rand/v2"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

// The functions use only the first words of their arrays. Here every operand is a buffer of exactly that
// many words next to an inaccessible page, so that touching more is noticed.
func portArr[T any](w []uint64) *T { return (*T)(unsafe.Pointer(&w[0])) }

// portCopy returns a copy of w in a guarded buffer.
func portCopy(k int, w []uint64) []uint64 {
	s := golden.Place[uint64](k, len(w))
	copy(s, w)
	return s
}

func portPow(n uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), n) }

// portInt returns the value of little-endian 64-bit words.
func portInt(w []uint64) *big.Int {
	b := make([]byte, 8*len(w))
	for i, v := range w {
		for j := 0; j < 8; j++ {
			b[len(b)-1-8*i-j] = byte(v >> (8 * j))
		}
	}
	return new(big.Int).SetBytes(b)
}

// portSet returns v mod 2^(64n) as n words.
func portSet(n int, v *big.Int) []uint64 {
	v = new(big.Int).Mod(v, portPow(uint(64*n)))
	b := v.FillBytes(make([]byte, 8*n))
	w := make([]uint64, n)
	for i := range w {
		for j := 0; j < 8; j++ {
			w[i] |= uint64(b[len(b)-1-8*i-j]) << (8 * j)
		}
	}
	return w
}

// portRand returns n random words; with edge most of them are 0, 1, 2^63 or all ones, so that carries run through many limbs.
func portRand(r *rand.Rand, n int, edge bool) []uint64 {
	w := make([]uint64, n)
	for i := range w {
		w[i] = r.Uint64()
		if edge && r.IntN(5) > 0 {
			w[i] = []uint64{0, ^uint64(0), 1, 1 << 63, ^uint64(0)}[r.IntN(5)]
		}
	}
	return w
}

// portDelta returns 0 or a small number at a random limb below n, with random sign.
func portDelta(r *rand.Rand, n int) *big.Int {
	d := new(big.Int).Lsh(big.NewInt(int64(r.IntN(5)-2)), uint(64*r.IntN(n)))
	return d.Add(d, big.NewInt(int64(r.IntN(3)-1)))
}

var portP = portInt(modulus[:])

var portInv = new(big.Int).ModInverse(portP, portPow(384))

// refMul returns (x*y + m*p) / 2^384 with the only m in [0, 2^384) that makes the division exact.
func refMul(x, y []uint64) *big.Int {
	v := new(big.Int).Mul(portInt(x), portInt(y))
	m := new(big.Int).Mul(v, portInv)
	m.Mod(m.Neg(m), portPow(384))
	v.Add(v, m.Mul(m, portP))
	q, r := new(big.Int).DivMod(v, portPow(384), new(big.Int))
	if r.Sign() != 0 {
		panic("wrong multiplier")
	}
	return q
}

// portLimit is the first value that is too large for the operand b.
var portLimit = new(big.Int).Sub(portPow(384), portP)

// portSolve returns y < portLimit with x*y = -m*p mod 2^384, that is, a pair of operands with the multipliers m.
// x is made odd. If no such y is small enough, m is changed in its highest word.
func portSolve(r *rand.Rand, x, m []uint64) []uint64 {
	x[0] |= 1
	inv := new(big.Int).ModInverse(portInt(x), portPow(384))
	for {
		y := portInt(m)
		y.Mul(y, portP).Mul(y, inv)
		y.Neg(y).Mod(y, portPow(384))
		if y.Cmp(portLimit) < 0 {
			return portSet(6, y)
		}
		m[r.IntN(2)*5] = r.Uint64()
		x[r.IntN(5)+1] = r.Uint64()
		inv.ModInverse(portInt(x), portPow(384))
	}
}
