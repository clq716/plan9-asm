//go:build !purego && (!goexperiment.simd || go1.27)

// Test of encodeMiniBlockInt32x3to16bitsAVX2 against the standard DELTA
// mini block packing: group g of 8 values (< 2^bitWidth) is packed LSB-first
// and stored at byte offset g*bitWidth with a 16 byte store whose tail
// zeroes the next group's future window; the canonical output region is the
// first 32*bitWidth bytes, identical to the scalar packer.
package delta

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

const miniBlockSize = 32

func packGroup8(v *[8]int32, w uint) (q0, q1 uint64) {
	for k := 0; k < 4; k++ {
		q0 |= uint64(uint32(v[k])) << (uint(k) * w)
	}
	for k := 4; k < 8; k++ {
		q1 |= uint64(uint32(v[k])) << (uint(k-4) * w)
	}
	return q0, q1
}

// refMiniBlockPacked32 mirrors the kernel's store pattern: each group writes
// a full 16 byte window at its offset, so overlapping windows interact and
// the last writer of each canonical byte is its own group.
func refMiniBlockPacked32(dst []byte, src *[miniBlockSize]int32, w uint) {
	for g := 0; g < miniBlockSize; g += 8 {
		off := uint(g/8) * w
		var grp [8]int32
		copy(grp[:], src[g:g+8])
		q0, q1 := packGroup8(&grp, w)
		binary.LittleEndian.PutUint64(dst[off:], q0|q1<<(4*w))
		binary.LittleEndian.PutUint64(dst[off+8:], q1>>(64-4*w))
	}
}

func TestEncodeMiniBlockInt32x3to16bitsAVX2(t *testing.T) {
	prng := rand.New(rand.NewSource(9))
	for w := uint(3); w <= 16; w++ {
		var src [miniBlockSize]int32
		for i := range src {
			src[i] = int32(uint32(prng.Uint32()) & uint32((uint64(1)<<w)-1))
		}
		canonical := int(w) * miniBlockSize
		buf := make([]byte, canonical+16)
		for i := range buf {
			buf[i] = 0xA5
		}
		encodeMiniBlockInt32x3to16bitsAVX2(&buf[0], &src, w)
		want := make([]byte, len(buf))
		for i := range want {
			want[i] = 0xA5
		}
		refMiniBlockPacked32(want, &src, w)
		for i := 0; i < canonical; i++ {
			if buf[i] != want[i] {
				t.Fatalf("w=%d: byte %d = %#x, want %#x", w, i, buf[i], want[i])
			}
		}
		for i := canonical; i < len(want); i++ {
			if buf[i] != want[i] {
				t.Fatalf("w=%d: tail/guard byte %d = %#x, want %#x", w, i, buf[i], want[i])
			}
		}
	}
}

func BenchmarkEncodeMiniBlockInt32x3to16bitsAVX2(b *testing.B) {
	var src [miniBlockSize]int32
	dst := make([]byte, 32*8+16)
	for i := 0; i < b.N; i++ {
		encodeMiniBlockInt32x3to16bitsAVX2(&dst[0], &src, 9)
	}
}
