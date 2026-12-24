//go:build amd64 && !appengine

// Differential test of xorSliceAVX512 against a pure Go reference, over the
// 32-word vector loop, the len%32 scalar tail and the dst aliasing cases.
package roaring

import (
	"math/rand"
	"testing"
)

const (
	guardWords = 8
	guardValue = 0xDEADBEEFDEADBEEF
)

var xorSizes = []int{0, 1, 7, 31, 32, 33, 63, 64, 65, 95, 96, 1024, 1025}

func xorInputs(n int) (a, b []uint64) {
	prng := rand.New(rand.NewSource(int64(n)))
	a, b = make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = prng.Uint64()
		b[i] = prng.Uint64()
	}
	return a, b
}

func TestXorSliceAVX512(t *testing.T) {
	for _, n := range xorSizes {
		a, b := xorInputs(n)
		dst := make([]uint64, n)
		xorSliceAVX512(dst, a, b)
		for i := range a {
			if want := a[i] ^ b[i]; dst[i] != want {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], want)
			}
		}
	}
}

func TestXorSliceAVX512Guard(t *testing.T) {
	for _, n := range xorSizes {
		a, b := xorInputs(n)
		buf := make([]uint64, n+guardWords)
		for i := range buf {
			buf[i] = guardValue
		}
		xorSliceAVX512(buf[:n], a, b)
		for i := n; i < len(buf); i++ {
			if buf[i] != guardValue {
				t.Fatalf("n=%d: wrote %#x past the end at index %d", n, buf[i], i)
			}
		}
	}
}

func TestXorSliceAVX512Alias(t *testing.T) {
	for _, n := range xorSizes {
		a, b := xorInputs(n)
		want := make([]uint64, n)
		for i := range a {
			want[i] = a[i] ^ b[i]
		}

		x := append([]uint64(nil), a...)
		xorSliceAVX512(x, x, b)
		for i := range want {
			if x[i] != want[i] {
				t.Fatalf("n=%d dst==a: dst[%d] = %#x, want %#x", n, i, x[i], want[i])
			}
		}

		y := append([]uint64(nil), b...)
		xorSliceAVX512(y, a, y)
		for i := range want {
			if y[i] != want[i] {
				t.Fatalf("n=%d dst==b: dst[%d] = %#x, want %#x", n, i, y[i], want[i])
			}
		}
	}
}

func TestXorSliceAVX512KnownWords(t *testing.T) {
	a := []uint64{0xff, 0x0f, 0}
	b := []uint64{0x0f, 0xff, 0xff}
	want := []uint64{0xf0, 0xf0, 0xff}
	dst := make([]uint64, len(a))
	xorSliceAVX512(dst, a, b)
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, dst[i], want[i])
		}
	}
}

func BenchmarkXorSliceAVX512(b *testing.B) {
	a, c := xorInputs(1024)
	dst := make([]uint64, 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorSliceAVX512(dst, a, c)
	}
}
