//go:build amd64

// Differential test of bytesAVX2mini: dst[i] = src0[i] ^ src1[i] for
// i < size. The AVX2 kernel uses unaligned VMOVDQU loads/stores, so it accepts
// arbitrary slice alignment; both aligned and unaligned cases are covered.
package xor

import (
	"math/rand"
	"testing"
	"unsafe"
)

const simdAlign = 32

func alignedBytes(n, align int) []byte {
	raw := make([]byte, n+align)
	off := int(uintptr(unsafe.Pointer(&raw[0])) % uintptr(align))
	if off != 0 {
		off = align - off
	}
	b := raw[off : off+n : off+n]
	if n > 0 && uintptr(unsafe.Pointer(&b[0]))%uintptr(align) != 0 {
		panic("alignedBytes: not aligned")
	}
	return b
}

func checkXor(t *testing.T, name string, f func(dst, src0, src1 []byte, size int), dst, s0, s1 []byte, n int) {
	t.Helper()
	before0 := append([]byte(nil), s0...)
	before1 := append([]byte(nil), s1...)
	f(dst, s0, s1, n)
	for i := 0; i < n; i++ {
		if want := before0[i] ^ before1[i]; dst[i] != want {
			t.Fatalf("%s n=%d: dst[%d] = %#x, want %#x", name, n, i, dst[i], want)
		}
	}
	for i := 0; i < n; i++ {
		if s0[i] != before0[i] || s1[i] != before1[i] {
			t.Fatalf("%s n=%d: input byte %d modified", name, n, i)
		}
	}
	for i := n; i < len(dst); i++ {
		if dst[i] != 0xC3 {
			t.Fatalf("%s n=%d: guard byte %d overwritten: %#x", name, n, i, dst[i])
		}
	}
}

func TestXorBytesMini(t *testing.T) {
	prng := rand.New(rand.NewSource(64))
	// Sizes 0..70 cover the mini dispatch range plus tails; 128/2048 cover the
	// aligned vector loop.
	sizes := []int{0, 1, 2, 7, 8, 15, 16, 17, 31, 32, 33, 47, 48, 63, 64, 65, 70, 100, 128, 2048}
	for _, n := range sizes {
		alloc := n
		if alloc == 0 {
			alloc = 1
		}
		src0 := alignedBytes(alloc, simdAlign)
		src1 := alignedBytes(alloc, simdAlign)
		for i := 0; i < alloc; i++ {
			src0[i] = byte(prng.Intn(256))
			src1[i] = byte(prng.Intn(256))
		}
		if uintptr(unsafe.Pointer(&src0[0]))%16 != 0 || uintptr(unsafe.Pointer(&src1[0]))%16 != 0 {
			t.Fatalf("n=%d: source not 16-byte aligned: %p %p", n, &src0[0], &src1[0])
		}
		dst := alignedBytes(n+8, simdAlign)
		for i := range dst {
			dst[i] = 0xC3
		}
		checkXor(t, "AVX2", bytesAVX2mini, dst, src0[:alloc], src1[:alloc], n)
	}

	// Unaligned destination and src0 with a 16-byte aligned src1 and
	// non-multiple-of-16 sizes: the byte/word tail path must handle arbitrary
	// dst/src0 addresses.
	for _, n := range []int{1, 3, 7, 8, 15, 17, 31, 33, 47, 63, 100} {
		raw0 := make([]byte, n+16)
		for i := range raw0 {
			raw0[i] = byte(prng.Intn(256))
		}
		off := 1 + n%7
		s0 := raw0[off : off+n]
		s1 := alignedBytes(n, simdAlign)
		for i := range s1 {
			s1[i] = byte(prng.Intn(256))
		}
		if uintptr(unsafe.Pointer(&s1[0]))%16 != 0 {
			t.Fatalf("n=%d: src1 not 16-aligned", n)
		}
		draw := make([]byte, n+16)
		dst := draw[1 : 1+n]
		for i := range dst {
			dst[i] = 0xC3
		}
		checkXor(t, "AVX2-unaligned", bytesAVX2mini, dst, s0, s1, n)
	}
}

func benchXor(b *testing.B, f func(dst, src0, src1 []byte, size int), n int) {
	a := alignedBytes(n, simdAlign)
	c := alignedBytes(n, simdAlign)
	dst := alignedBytes(n, simdAlign)
	for i := 0; i < n; i++ {
		a[i] = byte(i)
		c[i] = byte(i * 3)
	}
	b.SetBytes(int64(n))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(dst, a, c, n)
	}
}

func BenchmarkXorBytesMiniAVX2(b *testing.B) { benchXor(b, bytesAVX2mini, 128) }
