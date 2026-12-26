//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of encodeFloat against the pure Go reference from the
// upstream parquet-go bytestreamsplit package: byte i of value k goes to
// dst[4*i+k].
package bytestreamsplit

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// encodeFloatHasAVX512 mirrors the package-level dispatch flag read by the
// kernel; the verification host supports AVX-512.
var encodeFloatHasAVX512 = true

func refEncodeFloat(dst, src []byte) {
	n := len(src) / 4
	for k := 0; k < 4; k++ {
		for i := 0; i < n; i++ {
			dst[k*n+i] = src[4*i+k]
		}
	}
}

func TestEncodeFloat(t *testing.T) {
	prng := rand.New(rand.NewSource(2))
	for _, n := range []int{0, 1, 2, 3, 5, 8, 16, 64, 257} {
		src := make([]byte, 4*n)
		for i := range src {
			src[i] = byte(prng.Intn(256))
		}
		dst := make([]byte, 4*n+8)
		for i := 4 * n; i < len(dst); i++ {
			dst[i] = 0xC3
		}
		encodeFloat(dst[:4*n], src)
		want := make([]byte, 4*n)
		refEncodeFloat(want, src)
		for i := range want {
			if dst[i] != want[i] {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want[i])
			}
		}
		for i := 4 * n; i < len(dst); i++ {
			if dst[i] != 0xC3 {
				t.Fatalf("n=%d: guard byte %d overwritten", n, i)
			}
		}
	}
}

func TestEncodeFloatKnownValue(t *testing.T) {
	src := make([]byte, 4)
	binary.LittleEndian.PutUint32(src, 0x01234567)
	got := make([]byte, 4)
	encodeFloat(got, src)
	want := make([]byte, 4)
	refEncodeFloat(want, src)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, got[i], want[i])
		}
	}
}

func BenchmarkEncodeFloat(b *testing.B) {
	src := make([]byte, 4*256)
	dst := make([]byte, 4*256)
	for i := 0; i < b.N; i++ {
		encodeFloat(dst, src)
	}
}
