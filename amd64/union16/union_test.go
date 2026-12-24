package sortedset

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// upstream sortedset/union.go unionGeneric (size=16): returns bytes consumed
// from a, bytes consumed from b, bytes written to dst.
func refUnion16(dst, a, b []byte) (int, int, int) {
	i, j, k := 0, 0, 0
	for i < len(a) && j < len(b) {
		c := bytes.Compare(a[i:i+16], b[j:j+16])
		switch c {
		case 0:
			copy(dst[k:k+16], a[i:i+16])
			i += 16
			j += 16
		case -1:
			copy(dst[k:k+16], a[i:i+16])
			i += 16
		case 1:
			copy(dst[k:k+16], b[j:j+16])
			j += 16
		}
		k += 16
	}
	return i, j, k
}

func makeSorted16(rng *rand.Rand, n int) []byte {
	buf := make([]byte, n*16+64) // extra slack for the asm's 32-byte over-reads
	rng.Read(buf)
	for i := 0; i < n; i++ {
		rng.Read(buf[i*16 : i*16+16])
	}
	return buf
}

func TestUnion16(t *testing.T) {
	rng := rand.New(rand.NewSource(442))
	for iter := 0; iter < 150; iter++ {
		a := makeSorted16(rng, 1+rng.Intn(16))
		b := makeSorted16(rng, 1+rng.Intn(16))
		dst := make([]byte, len(a)+len(b)+64)
		want := make([]byte, len(dst))
		gi, gj, gk := union16(dst, a, b)
		wi, wj, wk := refUnion16(want, a, b)
		if gi != wi || gj != wj || gk != wk {
			t.Fatalf("iter %d: got (%d,%d,%d) want (%d,%d,%d)", iter, gi, gj, gk, wi, wj, wk)
		}
		for i := 0; i < wk; i++ {
			if dst[i] != want[i] {
				t.Fatalf("iter %d: byte %d got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
	// identical sets: one copy of each item
	set := make([]byte, 96)
	set[15] = 1
	set[31] = 2
	set = set[:32] // len 32, larger backing array (over-read slack)
	dst := make([]byte, 64)
	i, j, k := union16(dst, set, set)
	if i != 32 || j != 32 || k != 32 || !bytes.Equal(dst[:32], set[:32]) {
		t.Fatalf("identical: (%d,%d,%d)", i, j, k)
	}
}

func BenchmarkUnion16(b *testing.B) {
	a := make([]byte, 16*256)
	bb := make([]byte, 16*256)
	for i := 0; i < 256; i++ {
		binary.LittleEndian.PutUint64(a[i*16:], uint64(i*2))
		binary.LittleEndian.PutUint64(bb[i*16:], uint64(i*2+1))
	}
	dst := make([]byte, 16*512)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		union16(dst, a, bb)
	}
}
