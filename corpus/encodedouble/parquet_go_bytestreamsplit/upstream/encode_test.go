//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of encodeDouble against the pure Go reference from the
// upstream parquet-go bytestreamsplit package: byte i of value k goes to
// dst[8*i+k] (byte-stream transposition of little-endian doubles).
package bytestreamsplit

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// encodeDoubleHasAVX512 mirrors the package-level dispatch flag read by the
// kernel; the verification host supports AVX-512 (see the AVX-512 kernels of
// batch B02 passing on the same host).
var encodeDoubleHasAVX512 = true

func refEncodeDouble(dst, src []byte) {
	n := len(src) / 8
	for k := 0; k < 8; k++ {
		for i := 0; i < n; i++ {
			dst[k*n+i] = src[8*i+k]
		}
	}
}

func TestEncodeDouble(t *testing.T) {
	prng := rand.New(rand.NewSource(1))
	for _, n := range []int{0, 1, 2, 3, 5, 8, 16, 64, 257} {
		src := make([]byte, 8*n)
		for i := range src {
			src[i] = byte(prng.Intn(256))
		}
		dst := make([]byte, 8*n+8)
		for i := 8 * n; i < len(dst); i++ {
			dst[i] = 0xC3
		}
		encodeDouble(dst[:8*n], src)
		want := make([]byte, 8*n)
		refEncodeDouble(want, src)
		for i := range want {
			if dst[i] != want[i] {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want[i])
			}
		}
		for i := 8 * n; i < len(dst); i++ {
			if dst[i] != 0xC3 {
				t.Fatalf("n=%d: guard byte %d overwritten", n, i)
			}
		}
	}
}

func TestEncodeDoubleKnownValue(t *testing.T) {
	src := make([]byte, 8)
	binary.LittleEndian.PutUint64(src, 0x0123456789abcdef)
	want := make([]byte, 8)
	refEncodeDouble(want, src)
	got := make([]byte, 8)
	encodeDouble(got, src)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, got[i], want[i])
		}
	}
}

func BenchmarkEncodeDouble(b *testing.B) {
	src := make([]byte, 8*256)
	dst := make([]byte, 8*256)
	for i := 0; i < b.N; i++ {
		encodeDouble(dst, src)
	}
}
