//go:build amd64

// Differential test of xorSrc1 against a pure Go reference. The kernel works on
// len(src1) bytes, so dst and src0 must be at least that long.
//
// Precondition: xorSrc1_amd64.s uses XORPD (SRC1)(POS*1), X0 in its 16-byte
// loop, so the start of src1 must be 16-byte aligned. Every test and the
// benchmark pass a 16-byte-aligned src1; dst and src0 are accessed with
// unaligned loads/stores and are deliberately exercised at both aligned and
// misaligned offsets.
package xor

import (
	"math/rand"
	"testing"
	"unsafe"
)

const (
	guardBytes = 16
	guardValue = 0xC3
)

var src1Sizes = []int{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 23, 24, 31, 32, 33,
	63, 64, 65, 127, 128, 129, 255, 256, 257, 1024}

// makeAligned16 allocates n bytes whose first address is 16-byte aligned.
func makeAligned16(n int) []byte {
	raw := make([]byte, n+16)
	off := 16 - int(uintptr(unsafe.Pointer(&raw[0]))&15)
	if off == 16 {
		off = 0
	}
	return raw[off : off+n]
}

func src1Inputs(n int, seed int64) (src0, src1 []byte) {
	prng := rand.New(rand.NewSource(seed))
	src0, src1 = make([]byte, n), makeAligned16(n)
	for i := range src0 {
		src0[i] = byte(prng.Intn(256))
		src1[i] = byte(prng.Intn(256))
	}
	return src0, src1
}

func TestXorSrc1(t *testing.T) {
	for _, n := range src1Sizes {
		src0, src1 := src1Inputs(n, int64(n))
		for _, off := range []int{0, 1} {
			src0s := makeAligned16(n + off)[off : off+n]
			copy(src0s, src0)
			buf := makeAligned16(n + guardBytes + off)
			for i := range buf {
				buf[i] = guardValue
			}
			dst := buf[off : off+n]
			xorSrc1(dst, src0s, src1)
			for i := 0; i < n; i++ {
				if want := src0[i] ^ src1[i]; dst[i] != want {
					t.Fatalf("n=%d off=%d: dst[%d] = %#x, want %#x", n, off, i, dst[i], want)
				}
			}
			for i := range buf {
				if i >= off && i < off+n {
					continue
				}
				if buf[i] != guardValue {
					t.Fatalf("n=%d off=%d: wrote %#x outside dst at index %d", n, off, buf[i], i)
				}
			}
		}
	}
}

func TestXorSrc1ShorterSources(t *testing.T) {
	// BytesSrc1 contract: dst and src0 may be longer than src1, only len(src1)
	// bytes are written.
	src0 := []byte{0x0f, 0xf0, 0xaa, 0x55, 0x11, 0x22}
	src1 := makeAligned16(2)
	copy(src1, []byte{0xf0, 0x0f})
	dst := make([]byte, len(src0))
	for i := range dst {
		dst[i] = guardValue
	}
	xorSrc1(dst, src0, src1)
	want := []byte{0xff, 0xff, guardValue, guardValue, guardValue, guardValue}
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, dst[i], want[i])
		}
	}
}

func TestXorSrc1Alias(t *testing.T) {
	for _, n := range src1Sizes {
		src0, src1 := src1Inputs(n, int64(n)+1000)
		want := make([]byte, n)
		for i := range want {
			want[i] = src0[i] ^ src1[i]
		}

		// dst == src0
		x := append([]byte(nil), src0...)
		xorSrc1(x, x, src1)
		for i := range want {
			if x[i] != want[i] {
				t.Fatalf("n=%d dst==src0: dst[%d] = %#x, want %#x", n, i, x[i], want[i])
			}
		}

		// dst == src1 (the aliased slice keeps src1's 16-byte alignment)
		y := makeAligned16(n)
		copy(y, src1)
		xorSrc1(y, src0, y)
		for i := range want {
			if y[i] != want[i] {
				t.Fatalf("n=%d dst==src1: dst[%d] = %#x, want %#x", n, i, y[i], want[i])
			}
		}
	}
}

func TestXorSrc1KnownBytes(t *testing.T) {
	src0 := []byte{0x00, 0x01, 0xf2, 0x03, 0xf4, 0xf5, 0xf6, 0xf7, 0xaa, 0x55}
	src1 := makeAligned16(10)
	copy(src1, []byte{0xff, 0xfe, 0x0d, 0xfc, 0x0b, 0x0a, 0x09, 0x08, 0x55, 0xaa})
	want := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	dst := make([]byte, len(want))
	xorSrc1(dst, src0, src1)
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, dst[i], want[i])
		}
	}
}

var benchSrc0, benchSrc1 = src1Inputs(1024, 7)
var benchDst1 = make([]byte, 1024)

func BenchmarkXorSrc1(b *testing.B) {
	b.SetBytes(1024)
	for i := 0; i < b.N; i++ {
		xorSrc1(benchDst1, benchSrc0, benchSrc1)
	}
}
