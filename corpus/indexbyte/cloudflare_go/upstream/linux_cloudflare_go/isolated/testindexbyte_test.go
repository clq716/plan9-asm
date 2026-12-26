package bytealg

import (
	"bytes"
	"math/rand"
	"testing"
)

func checkIndexByte(t *testing.T, tag string, b []byte, c byte) {
	t.Helper()
	orig := append([]byte(nil), b...)
	got := IndexByte(b, c)
	want := bytes.IndexByte(b, c)
	if got != want {
		t.Fatalf("%s: IndexByte(len=%d, c=%#x) = %d, want %d", tag, len(b), c, got, want)
	}
	if !bytes.Equal(b, orig) {
		t.Fatalf("%s: input mutated", tag)
	}
}

func TestIndexByte(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 7, 8, 15, 16, 17, 31, 32, 33, 47, 63, 64, 65, 127, 128, 255, 256, 300} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*13 + 7)
		}
		var mid byte
		if n > 0 {
			mid = b[n/2]
		}
		for _, c := range []byte{0, 1, mid, 0x7f, 0x80, 0xff, 0xee} {
			checkIndexByte(t, "pattern", b, c)
		}
		// Place a known byte at start, middle, end.
		if n > 0 {
			for _, pos := range []int{0, n / 2, n - 1} {
				g := append([]byte(nil), b...)
				g[pos] = 0xAB
				checkIndexByte(t, "place", g, 0xAB)
				checkIndexByte(t, "place-absent", g, 0xAC)
			}
		}
	}
	// Random inputs and byte values, with unaligned slices.
	rng := rand.New(rand.NewSource(0x1bce))
	base := make([]byte, 1024)
	for iter := 0; iter < 3000; iter++ {
		rng.Read(base)
		off := rng.Intn(32)
		n := rng.Intn(300)
		b := base[off : off+n]
		var c byte
		if n > 0 && rng.Intn(2) == 0 {
			c = b[rng.Intn(n)]
		} else {
			c = byte(rng.Intn(256))
		}
		checkIndexByte(t, "random", b, c)
	}
}

var sinkIndexByte int

func BenchmarkIndexByte(b *testing.B) {
	hay := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 100)
	b.SetBytes(int64(len(hay)))
	b.ResetTimer()
	n := 0
	for i := 0; i < b.N; i++ {
		n = IndexByte(hay, 'z')
	}
	sinkIndexByte = n
}
