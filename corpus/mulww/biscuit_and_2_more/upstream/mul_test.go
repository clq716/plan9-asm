//go:build (amd64 || arm64) && !math_big_pure_go

// Differential test of mulWW against bits.Mul64: the kernel computes the
// 128-bit product (z1 high, z0 low) of two 64-bit words.
package big

import (
	"math/bits"
	"math/rand"
	"testing"
)

func TestMulWW(t *testing.T) {
	prng := rand.New(rand.NewSource(21))
	for i := 0; i < 512; i++ {
		x := uint64(prng.Uint64())
		y := uint64(prng.Uint64())
		if i == 0 {
			x, y = ^uint64(0), ^uint64(0)
		}
		hi, lo := bits.Mul64(x, y)
		g1, g0 := mulWW(x, y)
		if g1 != hi || g0 != lo {
			t.Fatalf("mulWW(%#x,%#x) = (%#x,%#x), want (%#x,%#x)", x, y, g1, g0, hi, lo)
		}
	}
}

func BenchmarkMulWW(b *testing.B) {
	for i := 0; i < b.N; i++ {
		mulWW(uint64(i), uint64(i)|1)
	}
}
