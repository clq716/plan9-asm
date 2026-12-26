package bytealg

import (
	"math/rand"
	"strings"
	"testing"
)

func checkIndexByteString(t *testing.T, tag string, s string, c byte) {
	t.Helper()
	got := IndexByteString(s, c)
	want := strings.IndexByte(s, c)
	if got != want {
		t.Fatalf("%s: IndexByteString(len=%d, c=%#x) = %d, want %d", tag, len(s), c, got, want)
	}
}

func TestIndexByteString(t *testing.T) {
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
			checkIndexByteString(t, "pattern", string(b), c)
		}
		if n > 0 {
			for _, pos := range []int{0, n / 2, n - 1} {
				g := append([]byte(nil), b...)
				g[pos] = 0xAB
				checkIndexByteString(t, "place", string(g), 0xAB)
				checkIndexByteString(t, "place-absent", string(g), 0xAC)
			}
		}
	}
	rng := rand.New(rand.NewSource(0x1bcf))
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
		checkIndexByteString(t, "random", string(b), c)
	}
}

var sinkIndexByteString int

func BenchmarkIndexByteString(b *testing.B) {
	hay := strings.Repeat("the quick brown fox jumps over the lazy dog. ", 100)
	b.SetBytes(int64(len(hay)))
	b.ResetTimer()
	n := 0
	for i := 0; i < b.N; i++ {
		n = IndexByteString(hay, 'z')
	}
	sinkIndexByteString = n
}
