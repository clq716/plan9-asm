//go:build arm64 || plan9_record

package fourq

import (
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
