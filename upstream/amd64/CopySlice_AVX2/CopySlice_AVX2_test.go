package asmpkg

import (
	"math/rand"
	"testing"
)

// CopySlice_AVX2 copies in 32-byte chunks; len must be a multiple of 32 to
// stay in bounds (the asm loop copies ceil(len/32) chunks).
func TestCopySliceAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837216))
	for i := 0; i < 32; i++ {
		n := 32 * (1 + rng.Intn(8))
		src := make([]byte, n)
		rng.Read(src)
		dst := make([]byte, n)
		CopySlice_AVX2(dst, src, n)
		for j := 0; j < n; j++ {
			if dst[j] != src[j] {
				t.Fatalf("case %d byte %d: got %#x want %#x", i, j, dst[j], src[j])
			}
		}
	}
}

func BenchmarkCopySliceAVX2(b *testing.B) {
	src := make([]byte, 4096)
	dst := make([]byte, 4096)
	rng := rand.New(rand.NewSource(1))
	rng.Read(src)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CopySlice_AVX2(dst, src, 4096)
	}
}
