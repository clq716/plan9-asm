//go:build amd64

// Differential test of indexPair2 against the upstream indexPairGeneric
// reference: returns the byte index of the first pair of two equal 2-byte
// elements, or -1 if none found.
package mem

import (
	"bytes"
	"math/rand"
	"testing"
)

var X86 uint32 = 1 << 8

func indexPairGeneric(b []byte, n int) int {
	for i := n; i < len(b); i += n {
		if bytes.Equal(b[i-n:i], b[i:i+n]) {
			return i - n
		}
	}
	return -1
}

func TestIndexPair4(t *testing.T) {
	prng := rand.New(rand.NewSource(74))
	for _, size := range []int{4, 8, 12, 32, 256, 1024} {
		buf := make([]byte, size)
		if got, want := indexPair4(buf), indexPairGeneric(buf, 4); got != want {
			t.Fatalf("zero size=%d: got %d, want %d", size, got, want)
		}
		for i := range buf {
			buf[i] = byte(prng.Intn(256))
		}
		if got, want := indexPair4(buf), indexPairGeneric(buf, 4); got != want {
			t.Fatalf("random size=%d: got %d, want %d", size, got, want)
		}
		for i := range buf {
			buf[i] = byte(i % 4)
		}
		if got, want := indexPair4(buf), indexPairGeneric(buf, 4); got != want {
			t.Fatalf("periodic size=%d: got %d, want %d", size, got, want)
		}
	}
	buf2 := make([]byte, 8)
	for i := range buf2 {
		buf2[i] = byte(i % 4)
	}
	if got, want := indexPair4(buf2), 0; got != want {
		t.Fatalf("known: got %d, want %d", got, want)
	}
}

func BenchmarkIndexPair4(b *testing.B) {
	buf := make([]byte, 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexPair4(buf)
	}
}
