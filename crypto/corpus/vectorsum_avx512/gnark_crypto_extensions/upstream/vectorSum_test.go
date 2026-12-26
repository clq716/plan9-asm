//go:build !purego

// Test of vectorSum_avx512(res, a, N): sums N E4 elements (N even) into res.
// Each iteration handles 32 bytes = two E4 elements = eight uint32 words;
// VPMOVZXDQ zero-extends the words to 64 bits, and the final horizontal fold
// pairs lane i with lane i+4, so res[i] is the sum of coefficient i over all
// N elements.
package extensions

import (
	"math/rand"
	"testing"
)

type E4 [4]uint32

func TestVectorSumAVX512(t *testing.T) {
	prng := rand.New(rand.NewSource(59))
	for _, N := range []uint64{2, 4, 8, 16} {
		words := make([]E4, N)
		for k := range words {
			for i := range words[k] {
				words[k][i] = prng.Uint32()
			}
		}
		var res [4]uint64
		vectorSum_avx512(&res, &words[0], N)
		var want [4]uint64
		for k := range words {
			for i := 0; i < 4; i++ {
				want[i] += uint64(words[k][i])
			}
		}
		if res != want {
			t.Fatalf("N=%d: got %v, want %v", N, res, want)
		}
	}
}

func BenchmarkVectorSumAVX512(b *testing.B) {
	words := make([]E4, 16)
	var res [4]uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		vectorSum_avx512(&res, &words[0], 16)
	}
}
