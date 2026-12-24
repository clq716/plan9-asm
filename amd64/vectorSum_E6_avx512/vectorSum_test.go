//go:build !purego

// Test of vectorSum_E6_avx512(res, a, N): processes N E6 elements (N a
// multiple of 8) in blocks of 8. Each 192-byte block is 48 little-endian
// uint32 words; VPMOVZXDQ zero-extends them to 64 bits and accumulates
// dword[j] + dword[j+24] into res[j] for j in [0, 24). With E6 = [6]uint32,
// res[6*s+c] is the sum over blocks of a[8k+s][c] + a[8k+s+4][c].
package extensions

import (
	"math/rand"
	"testing"
)

type E6 [6]uint32

func TestVectorSumE6AVX512(t *testing.T) {
	prng := rand.New(rand.NewSource(60))
	for _, N := range []uint64{8, 16, 24} {
		words := make([]E6, N)
		for k := range words {
			for i := range words[k] {
				words[k][i] = prng.Uint32()
			}
		}
		var res [24]uint64
		vectorSum_E6_avx512(&res, &words[0], N)
		var want [24]uint64
		for k := uint64(0); k < N; k += 8 {
			for s := uint64(0); s < 4; s++ {
				for c := 0; c < 6; c++ {
					want[6*s+uint64(c)] += uint64(words[k+s][c]) + uint64(words[k+s+4][c])
				}
			}
		}
		if res != want {
			t.Fatalf("N=%d: got %v, want %v", N, res, want)
		}
	}
}

func BenchmarkVectorSumE6AVX512(b *testing.B) {
	words := make([]E6, 8)
	var res [24]uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		vectorSum_E6_avx512(&res, &words[0], 8)
	}
}
