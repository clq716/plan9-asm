//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt32x1bitAVX2: the kernel extracts the LSB of each
// value with VPSLLD $31 + VMOVMSKPS, so dst bit k is set iff src[k]&1 != 0
// (k = 0..31).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func refMask1x32(src *[miniBlockSize]int32) uint32 {
	var m uint32
	for i, v := range src {
		if v&1 != 0 {
			m |= 1 << uint(i)
		}
	}
	return m
}

func TestEncodeMiniBlockInt32x1bitAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(6))
	for iter := 0; iter < 32; iter++ {
		var src [miniBlockSize]int32
		for i := range src {
			src[i] = int32(uint32(prng.Uint32()) & 7)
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
		encodeMiniBlockInt32x1bitAVX2(&dst[0], &src)
		want := refMask1x32(&src)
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

func BenchmarkEncodeMiniBlockInt32x1bitAVX2(b *testing.B) {
	var src [miniBlockSize]int32
	dst := make([]byte, 8)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt32x1bitAVX2(&dst[0], &src)
	}
}
