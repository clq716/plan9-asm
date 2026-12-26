//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt32x32bitsAVX2: copies the 32 little-endian
// int32 values to dst (128 bytes).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func TestEncodeMiniBlockInt32x32bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(8))
	for iter := 0; iter < 8; iter++ {
		var src [miniBlockSize]int32
		for i := range src {
			src[i] = int32(prng.Uint32())
		}
		dst := make([]byte, 128+16)
		for i := 128; i < len(dst); i++ {
			dst[i] = 0xA5
		}
		encodeMiniBlockInt32x32bitsAVX2(&dst[0], &src)
		for i, v := range src {
			if got := binary.LittleEndian.Uint32(dst[4*i:]); got != uint32(v) {
				t.Fatalf("iter %d: word %d = %#x, want %#x", iter, i, got, uint32(v))
			}
		}
		for i := 128; i < len(dst); i++ {
			if dst[i] != 0xA5 {
				t.Fatalf("iter %d: guard byte %d overwritten", iter, i)
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt32x32bitsAVX2(b *testing.B) {
	var src [miniBlockSize]int32
	dst := make([]byte, 128+16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt32x32bitsAVX2(&dst[0], &src)
	}
}
