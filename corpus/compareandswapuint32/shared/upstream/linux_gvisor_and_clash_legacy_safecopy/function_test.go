//go:build linux && (amd64 || arm64)

package safecopy

import (
	"testing"
	"unsafe"
)

func TestCompareAndSwapUint32(t *testing.T) {
	for _, tc := range []struct{ initial, old, new uint32 }{
		{0, 0, 1},
		{8, 7, 9},
		{0xffffffff, 0xffffffff, 0},
		{0x80000000, 0, 1},
		{0x80000000, 0x80000000, 0x7fffffff},
		{42, 42, 42},
	} {
		x, want := tc.initial, tc.initial
		if want == tc.old {
			want = tc.new
		}
		prev, sig := compareAndSwapUint32(unsafe.Pointer(&x), tc.old, tc.new)
		if prev != tc.initial || sig != 0 || x != want {
			t.Fatalf("CAS(%#x,%#x,%#x) returned %#x, signal %d and stored %#x, want %#x, signal 0 and %#x", tc.initial, tc.old, tc.new, prev, sig, x, tc.initial, want)
		}
	}
}

func BenchmarkCompareAndSwapUint32(b *testing.B) {
	var x uint32
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prev, sig := compareAndSwapUint32(unsafe.Pointer(&x), uint32(i), uint32(i+1))
		if prev != uint32(i) || sig != 0 {
			b.Fatalf("unexpected value %d, signal %d", prev, sig)
		}
	}
	if x != uint32(b.N) {
		b.Fatalf("after %d swaps got %d", b.N, x)
	}
}
