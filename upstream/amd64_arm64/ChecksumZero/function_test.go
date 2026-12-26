// Adapted from pierrec/lz4/src/internal/xxh32/xxh32zero_diff_test.go for the isolated assembly entry.
package xxh32

import (
	"math/rand"
	"testing"
)

func TestChecksumZeroVsGo(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	backing := make([]byte, 1024)
	rng.Read(backing)

	for align := range 8 {
		for n := 0; n <= 512; n++ {
			in := backing[align : align+n]
			if got, want := ChecksumZero(in), checksumZeroGo(in); got != want {
				t.Fatalf("align=%d len=%d: asm %08x != go %08x", align, n, got, want)
			}
		}
	}
}

func BenchmarkChecksumZero(b *testing.B) {
	input := make([]byte, 64<<10)
	rand.New(rand.NewSource(3)).Read(input)
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		ChecksumZero(input)
	}
}
