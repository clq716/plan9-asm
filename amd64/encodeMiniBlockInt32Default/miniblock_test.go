//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of encodeMiniBlockInt32Default against the upstream
// parquet-go pure Go packer (binary_packed_purego.go): values are OR-packed
// LSB-first at bitWidth-bit strides into dst (the caller pre-zeroes the
// region; the kernel reads the previous content and ORs into it).
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func refMiniBlockInt32(dst []byte, src *[miniBlockSize]int32, bitWidth uint) {
	bitMask := uint32(1<<bitWidth) - 1
	bitOffset := uint(0)
	for _, value := range src {
		i := bitOffset / 32
		j := bitOffset % 32
		lo := binary.LittleEndian.Uint32(dst[(i+0)*4:])
		hi := binary.LittleEndian.Uint32(dst[(i+1)*4:])
		lo |= (uint32(value) & bitMask) << j
		hi |= (uint32(value) >> (32 - j))
		binary.LittleEndian.PutUint32(dst[(i+0)*4:], lo)
		binary.LittleEndian.PutUint32(dst[(i+1)*4:], hi)
		bitOffset += bitWidth
	}
}

func TestEncodeMiniBlockInt32Default(t *testing.T) {
	prng := rand.New(rand.NewSource(5))
	for w := uint(1); w <= 32; w++ {
		var src [miniBlockSize]int32
		for i := range src {
			src[i] = int32(uint32(prng.Uint32()) & uint32((uint64(1)<<w)-1))
		}
		dst := make([]byte, w*miniBlockSize+16)
		ref := make([]byte, len(dst))
		refMiniBlockInt32(ref, &src, w)
		encodeMiniBlockInt32Default(&dst[0], &src, w)
		for i := 0; i < int(w)*miniBlockSize; i++ {
			if dst[i] != ref[i] {
				t.Fatalf("w=%d: byte %d = %#x, want %#x", w, i, dst[i], ref[i])
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt32Default(b *testing.B) {
	var src [miniBlockSize]int32
	dst := make([]byte, 32*4+16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt32Default(&dst[0], &src, 4)
	}
}
