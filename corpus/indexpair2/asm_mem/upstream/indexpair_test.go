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

func TestIndexPair2(t *testing.T) {
	prng := rand.New(rand.NewSource(72))
	for _, size := range []int{2, 4, 6, 16, 128, 512} {
		buf := make([]byte, size)
		if got, want := indexPair2(buf), indexPairGeneric(buf, 2); got != want {
			t.Fatalf("zero size=%d: got %d, want %d", size, got, want)
		}
		for i := range buf {
			buf[i] = byte(prng.Intn(256))
		}
		if got, want := indexPair2(buf), indexPairGeneric(buf, 2); got != want {
			t.Fatalf("random size=%d: got %d, want %d", size, got, want)
		}
		for i := range buf {
			buf[i] = byte(i % 2)
		}
		if got, want := indexPair2(buf), indexPairGeneric(buf, 2); got != want {
			t.Fatalf("periodic size=%d: got %d, want %d", size, got, want)
		}
	}
	buf2 := make([]byte, 4)
	for i := range buf2 {
		buf2[i] = byte(i % 2)
	}
	if got, want := indexPair2(buf2), 0; got != want {
		t.Fatalf("known: got %d, want %d", got, want)
	}
}

func BenchmarkIndexPair2(b *testing.B) {
	buf := make([]byte, 512)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexPair2(buf)
	}
}
