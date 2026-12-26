//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeInt32Bitpack1to16bitsAVX2 against the DELTA_BINARY_PACKED
// mini block packing semantics of the upstream parquet-go SIMD reference
// (rle_simd_amd64.go encodeInt32Bitpack1to16bitsSIMD): group g of 8 values
// (each value < 2^bitWidth) is packed LSB-first and written at byte offset
// g*bitWidth, with a 16 byte store per group zeroing the tail; the function
// returns bitWidth*len(src).
package rle

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

func packGroup8(v *[8]int32, w uint) (q0, q1 uint64) {
	for k := 0; k < 4; k++ {
		q0 |= uint64(uint32(v[k])) << (uint(k) * w)
	}
	for k := 4; k < 8; k++ {
		q1 |= uint64(uint32(v[k])) << (uint(k-4) * w)
	}
	return q0, q1
}

func refBitpack(dst []byte, src [][8]int32, w uint) {
	for g, word := range src {
		off := uint(g) * w
		q0, q1 := packGroup8(&word, w)
		binary.LittleEndian.PutUint64(dst[off:], q0|q1<<(4*w))
		binary.LittleEndian.PutUint64(dst[off+8:], q1>>(64-4*w))
	}
}

func TestEncodeInt32Bitpack1to16bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(3))
	for w := uint(1); w <= 16; w++ {
		for _, groups := range []int{0, 1, 2, 3, 4, 5, 16} {
			src := make([][8]int32, groups)
			mask := int32(1)<<w - 1
			for g := range src {
				for k := 0; k < 8; k++ {
					src[g][k] = int32(uint32(prng.Uint32()) & uint32(mask))
				}
			}
			buf := make([]byte, uint(groups)*w+16)
			for i := range buf {
				buf[i] = 0xA5
			}
			n := encodeInt32Bitpack1to16bitsAVX2(buf, src, w)
			if want := w * uint(groups); n != int(want) {
				t.Fatalf("w=%d groups=%d: return %d, want %d", w, groups, n, want)
			}
			canonical := uint(groups) * w
			want := make([]byte, canonical+16+16)
			for i := range want {
				want[i] = 0xA5
			}
			refBitpack(want[:canonical+16], src, w)
			for i := 0; i < int(canonical)+16; i++ {
				if buf[i] != want[i] {
					t.Fatalf("w=%d groups=%d: byte %d = %#x, want %#x", w, groups, i, buf[i], want[i])
				}
			}
			for i := int(canonical) + 16; i < len(buf); i++ {
				if buf[i] != want[i] {
					t.Fatalf("w=%d groups=%d: guard byte %d = %#x, want %#x", w, groups, i, buf[i], want[i])
				}
			}
		}
	}
}

func BenchmarkEncodeInt32Bitpack1to16bitsAVX2(b *testing.B) {
	src := make([][8]int32, 128)
	dst := make([]byte, 128*16+16)
	for i := 0; i < b.N; i++ {
		encodeInt32Bitpack1to16bitsAVX2(dst, src, 7)
	}
}
