package zstd

import (
	"bytes"
	"testing"
)

func TestImplementation(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 127, 257, 1024} {
		a := bytes.Repeat([]byte{0xa5}, n+1)[1:]
		b := bytes.Repeat([]byte{0xa5}, n+8)[3:]
		for pos := 0; pos <= n; pos++ {
			b[pos] ^= 1
			if got := matchLen(a, b); got != pos {
				t.Fatalf("len=%d first difference at %d, got %d", n, pos, got)
			}
			b[pos] ^= 1
		}
		if got := matchLen(a, a); got != n {
			t.Fatalf("equal slices, got %d, want %d", got, n)
		}
	}
}

var result int

func BenchmarkImplementation(b *testing.B) {
	x := bytes.Repeat([]byte{0x51}, 1024)
	y := bytes.Clone(x)
	b.ReportAllocs()
	b.SetBytes(int64(len(x)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result = matchLen(x, y)
	}
}
