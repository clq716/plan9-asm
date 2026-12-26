//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt64x64bitsAVX2: copies the 32 little-endian int64
// values to dst (256 bytes).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func TestEncodeMiniBlockInt64x64bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(13))
	for iter := 0; iter < 8; iter++ {
		var src [miniBlockSize]int64
		for i := range src {
			src[i] = int64(prng.Uint64())
		}
		dst := make([]byte, 256+16)
		for i := 256; i < len(dst); i++ {
			dst[i] = 0xA5
		}
		encodeMiniBlockInt64x64bitsAVX2(&dst[0], &src)
		for i, v := range src {
			if got := binary.LittleEndian.Uint64(dst[8*i:]); got != uint64(v) {
				t.Fatalf("iter %d: word %d = %#x, want %#x", iter, i, got, uint64(v))
			}
		}
		for i := 256; i < len(dst); i++ {
			if dst[i] != 0xA5 {
				t.Fatalf("iter %d: guard byte %d overwritten", iter, i)
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt64x64bitsAVX2(b *testing.B) {
	var src [miniBlockSize]int64
	dst := make([]byte, 256+16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt64x64bitsAVX2(&dst[0], &src)
	}
}
