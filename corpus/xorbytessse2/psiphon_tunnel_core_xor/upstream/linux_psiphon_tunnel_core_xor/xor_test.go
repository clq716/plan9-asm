//go:build !gccgo

// Differential test of xorBytesSSE2 against a pure Go byte loop. Kernel
// contract: n must be a positive multiple of 16 (the backward scalar tail of
// the kernel re-enters the aligned 16-byte forward loop, which writes past
// dst for other lengths; the upstream caller only passes multiples of 16 and
// the first vector store is unconditional).
package xor

import (
	"math/rand"
	"testing"
)

func refXorBytes(dst, a, b []byte) {
	for i := range dst {
		dst[i] = a[i] ^ b[i]
	}
}

func TestXorBytesSSE2(t *testing.T) {
	prng := rand.New(rand.NewSource(21))
	for _, n := range []int{16, 32, 48, 64, 256, 4096} {
		a := make([]byte, n)
		b := make([]byte, n)
		for i := range a {
			a[i] = byte(prng.Intn(256))
			b[i] = byte(prng.Intn(256))
		}
		dst := make([]byte, n+16)
		for i := n; i < len(dst); i++ {
			dst[i] = 0xC3 // guard
		}
		xorBytesSSE2(&dst[0], &a[0], &b[0], n)
		want := make([]byte, n)
		refXorBytes(want, a, b)
		for i := 0; i < n; i++ {
			if dst[i] != want[i] {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want[i])
			}
		}
		for i := n; i < len(dst); i++ {
			if dst[i] != 0xC3 {
				t.Fatalf("n=%d: guard byte %d overwritten", n, i)
			}
		}
	}
}

func BenchmarkXorBytesSSE2(b *testing.B) {
	n := 4096
	a := make([]byte, n)
	c := make([]byte, n)
	dst := make([]byte, n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorBytesSSE2(&dst[0], &a[0], &c[0], n)
	}
}
