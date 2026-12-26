//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt64x2bitsAVX2: the low 2 bits of each of the 32
// values are packed LSB-first into the 8 byte output.
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func TestEncodeMiniBlockInt64x2bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(12))
	for iter := 0; iter < 32; iter++ {
		var src [miniBlockSize]int64
		for i := range src {
			src[i] = int64(uint64(prng.Uint64()) & 0xf)
		}
		dst := make([]byte, 16)
		for i := 8; i < len(dst); i++ {
			dst[i] = 0xA5
		}
		encodeMiniBlockInt64x2bitsAVX2(&dst[0], &src)
		var want uint64
		for k, v := range src {
			want |= uint64(uint64(v)&3) << uint(2*k)
		}
		if got := binary.LittleEndian.Uint64(dst); got != want {
			t.Fatalf("iter %d: got %#x, want %#x", iter, got, want)
		}
		for i := 8; i < len(dst); i++ {
			if dst[i] != 0xA5 {
				t.Fatalf("iter %d: guard byte %d overwritten", iter, i)
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt64x2bitsAVX2(b *testing.B) {
	var src [miniBlockSize]int64
	dst := make([]byte, 16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt64x2bitsAVX2(&dst[0], &src)
	}
}
