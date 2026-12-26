//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of encodeMiniBlockInt64Default against the upstream pure
// Go 64-bit packer (binary_packed_purego.go): values OR-packed LSB-first at
// bitWidth-bit strides into dst.
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func refMiniBlockInt64(dst []byte, src *[miniBlockSize]int64, bitWidth uint) {
	bitMask := uint64(1<<bitWidth) - 1
	bitOffset := uint(0)
	for _, value := range src {
		i := bitOffset / 64
		j := bitOffset % 64
		lo := binary.LittleEndian.Uint64(dst[(i+0)*8:])
		hi := binary.LittleEndian.Uint64(dst[(i+1)*8:])
		lo |= (uint64(value) & bitMask) << j
		hi |= (uint64(value) >> (64 - j))
		binary.LittleEndian.PutUint64(dst[(i+0)*8:], lo)
		binary.LittleEndian.PutUint64(dst[(i+1)*8:], hi)
		bitOffset += bitWidth
	}
}

func TestEncodeMiniBlockInt64Default(t *testing.T) {
	prng := rand.New(rand.NewSource(10))
	for w := uint(1); w <= 64; w++ {
		var src [miniBlockSize]int64
		for i := range src {
			src[i] = int64(prng.Uint64() & ((uint64(1)<<w)-1))
		}
		dst := make([]byte, w*miniBlockSize+16)
		ref := make([]byte, len(dst))
		refMiniBlockInt64(ref, &src, w)
		encodeMiniBlockInt64Default(&dst[0], &src, w)
		for i := 0; i < int(w)*miniBlockSize; i++ {
			if dst[i] != ref[i] {
				t.Fatalf("w=%d: byte %d = %#x, want %#x", w, i, dst[i], ref[i])
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt64Default(b *testing.B) {
	var src [miniBlockSize]int64
	dst := make([]byte, 64*4+16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt64Default(&dst[0], &src, 5)
	}
}
