//go:build arm64 || plan9_record

package p434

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

// p = 2^216 * 3^137 - 1
var portP = func() *big.Int {
	v := new(big.Int).Exp(big.NewInt(3), big.NewInt(137), nil)
	v.Lsh(v, 216)
	return v.Sub(v, big.NewInt(1))
}()

var port2P = new(big.Int).Lsh(portP, 1)
