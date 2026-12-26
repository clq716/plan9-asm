//go:build amd64

// Differential test of bytesAVX2small / bytesSSE2small: dst[i] = src0[i] ^
// src1[i] for i < size (the kernel handles arbitrary sizes including 0).
package xor

import (
	"math/rand"
	"testing"
)

func TestXorBytesSmall(t *testing.T) {
	prng := rand.New(rand.NewSource(65))
	for _, n := range []int{0, 1, 2, 7, 8, 31, 32, 33, 64, 100, 4096} {
		src0 := make([]byte, n)
		src1 := make([]byte, n)
		for i := range src0 {
			src0[i] = byte(prng.Intn(256))
			src1[i] = byte(prng.Intn(256))
		}
		dst := make([]byte, n+8)
		for i := n; i < len(dst); i++ {
			dst[i] = 0xC3
		}
		s0, s1 := src0, src1
		if n == 0 {
			one := make([]byte, 1)
			s0, s1 = one, one
		}
		bytesAVX2small(dst, s0, s1, n)
		want := make([]byte, n)
		for i := 0; i < n; i++ {
			want[i] = src0[i] ^ src1[i]
		}
		for i := 0; i < n; i++ {
			if dst[i] != want[i] {
				t.Fatalf("AVX2 n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want[i])
			}
		}
		for i := n; i < len(dst); i++ {
			if dst[i] != 0xC3 {
				t.Fatalf("AVX2 n=%d: guard byte %d overwritten", n, i)
			}
		}
		bytesSSE2small(dst, s0, s1, n)
		for i := 0; i < n; i++ {
			if dst[i] != want[i] {
				t.Fatalf("SSE2 n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want[i])
			}
		}
	}
}

func BenchmarkXorBytesSmallAVX2(b *testing.B) {
	a := make([]byte, 4096)
	c := make([]byte, 4096)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bytesAVX2small(dst, a, c, 4096)
	}
}

func BenchmarkXorBytesSmallSSE2(b *testing.B) {
	a := make([]byte, 4096)
	c := make([]byte, 4096)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bytesSSE2small(dst, a, c, 4096)
	}
}
