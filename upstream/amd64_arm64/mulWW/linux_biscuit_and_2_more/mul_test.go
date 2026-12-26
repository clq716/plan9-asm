//go:build (amd64 || arm64) && !math_big_pure_go

// Differential test of mulWW against bits.Mul64: the kernel computes the
// 128-bit product (z1 high, z0 low) of two 64-bit words. big.Word is a
// uintptr alias defined here because only the func declaration ships with
// the corpus entry.
package big

import (
	"math/bits"
	"math/rand"
	"testing"
)

type Word = uintptr

func TestMulWW(t *testing.T) {
	prng := rand.New(rand.NewSource(21))
	for i := 0; i < 512; i++ {
		x := uint64(prng.Uint64())
		y := uint64(prng.Uint64())
		if i == 0 {
			x, y = ^uint64(0), ^uint64(0)
		}
		hi, lo := bits.Mul64(x, y)
		g1, g0 := mulWW(Word(x), Word(y))
		if uint64(g1) != hi || uint64(g0) != lo {
			t.Fatalf("mulWW(%#x,%#x) = (%#x,%#x), want (%#x,%#x)", x, y, uint64(g1), uint64(g0), hi, lo)
		}
	}
}

func BenchmarkMulWW(b *testing.B) {
	for i := 0; i < b.N; i++ {
		mulWW(Word(i), Word(i)|1)
	}
}
