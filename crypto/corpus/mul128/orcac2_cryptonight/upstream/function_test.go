package cryptonight

import (
	"math/bits"
	"testing"
)

// mul128 returns the 128-bit product of x and y as (lo, hi).
func TestMul128(t *testing.T) {
	// Known vector: (2^64-1)^2 = 0xFFFFFFFFFFFFFFFE_0000000000000001.
	if lo, hi := mul128(^uint64(0), ^uint64(0)); lo != 1 || hi != 0xfffffffffffffffe {
		t.Errorf("mul128(2^64-1, 2^64-1) = (%#x, %#x), want (0x1, 0xfffffffffffffffe)", lo, hi)
	}
	// Known vector: 2^63 * 2 = 2^64.
	if lo, hi := mul128(1<<63, 2); lo != 0 || hi != 1 {
		t.Errorf("mul128(2^63, 2) = (%#x, %#x), want (0x0, 0x1)", lo, hi)
	}
	cases := []struct{ x, y uint64 }{
		{0, 0}, {0, 12345}, {1, 1}, {2, 3}, {3, 2},
		{0x123456789abcdef0, 0xfedcba9876543210},
		{^uint64(0), 2}, {2, ^uint64(0)}, {1 << 32, 1 << 32},
	}
	for _, c := range cases {
		lo, hi := mul128(c.x, c.y)
		whi, wlo := bits.Mul64(c.x, c.y)
		if lo != wlo || hi != whi {
			t.Errorf("mul128(%#x, %#x) = (%#x, %#x), want (%#x, %#x)", c.x, c.y, lo, hi, wlo, whi)
		}
	}
	// Differential against math/bits over a deterministic sweep.
	x := uint64(0x9e3779b97f4a7c15)
	for i := 0; i < 2000; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		a := x
		x = x*6364136223846793005 + 1442695040888963407
		b := x
		lo, hi := mul128(a, b)
		whi, wlo := bits.Mul64(a, b)
		if lo != wlo || hi != whi {
			t.Fatalf("mul128(%#x, %#x) = (%#x, %#x), want (%#x, %#x)", a, b, lo, hi, wlo, whi)
		}
	}
}

var mul128Sink uint64

func BenchmarkMul128(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, mul128Sink = mul128(uint64(i)|1<<40, 0x9e3779b97f4a7c15)
	}
}
