//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt32x2bitsAVX2 against the upstream multiply-add
// pairs packer (binary_packed_simd_amd64.go encodeMiniBlockInt32x2bits): the
// low 2 bits of each of the 32 values are packed LSB-first into the 8 byte
// output (dst = sum (src[k]&3) << (2k)).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func refPack2x32(src *[miniBlockSize]int32) uint64 {
	var q uint64
	for k, v := range src {
		q |= uint64(uint32(v)&3) << uint(2*k)
	}
	return q
}

func TestEncodeMiniBlockInt32x2bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(7))
	for iter := 0; iter < 32; iter++ {
		var src [miniBlockSize]int32
		for i := range src {
			src[i] = int32(uint32(prng.Uint32()) & 0xf)
		}
		dst := make([]byte, 16)
		for i := 8; i < len(dst); i++ {
			dst[i] = 0xA5
		}
		encodeMiniBlockInt32x2bitsAVX2(&dst[0], &src)
		want := refPack2x32(&src)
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

func BenchmarkEncodeMiniBlockInt32x2bitsAVX2(b *testing.B) {
	var src [miniBlockSize]int32
	dst := make([]byte, 16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt32x2bitsAVX2(&dst[0], &src)
	}
}
