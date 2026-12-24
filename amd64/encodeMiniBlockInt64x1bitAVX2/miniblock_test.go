//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt64x1bitAVX2: the kernel extracts the LSB of each
// value, so dst bit k is set iff src[k]&1 != 0 (k = 0..31).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func TestEncodeMiniBlockInt64x1bitAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(11))
	for iter := 0; iter < 32; iter++ {
		var src [miniBlockSize]int64
		for i := range src {
			src[i] = int64(uint64(prng.Uint64()) & 7)
		}
		if iter == 0 {
			for i := range src {
				src[i] = 1
			}
		}
		dst := make([]byte, 8)
		for i := 4; i < len(dst); i++ {
			dst[i] = 0xA5
		}
		encodeMiniBlockInt64x1bitAVX2(&dst[0], &src)
		var want uint32
		for i, v := range src {
			if v&1 != 0 {
				want |= 1 << uint(i)
			}
		}
		if got := binary.LittleEndian.Uint32(dst); got != want {
			t.Fatalf("iter %d: got %#x, want %#x", iter, got, want)
		}
		for i := 4; i < len(dst); i++ {
			if dst[i] != 0xA5 {
				t.Fatalf("iter %d: guard byte %d overwritten", iter, i)
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt64x1bitAVX2(b *testing.B) {
	var src [miniBlockSize]int64
	dst := make([]byte, 8)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt64x1bitAVX2(&dst[0], &src)
	}
}
