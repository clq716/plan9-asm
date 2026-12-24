package sortedset

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// upstream sortedset/intersect.go intersectGeneric (size=16).
func refIntersect16(dst, a, b []byte) int {
	i, j, k := 0, 0, 0
	for i < len(a) && j < len(b) {
		c := bytes.Compare(a[i:i+16], b[j:j+16])
		switch c {
		case 0:
			copy(dst[k:k+16], a[i:i+16])
			i += 16
			j += 16
			k += 16
		case -1:
			i += 16
		case 1:
			j += 16
		}
	}
	return k
}

func makeSorted16(rng *rand.Rand, n int) []byte {
	buf := make([]byte, n*16+64) // extra slack for the asm's 32-byte over-reads
	rng.Read(buf)
	var prev [16]byte
	for i := 0; i < n; i++ {
		if i > 0 && rng.Intn(4) == 0 {
			copy(buf[i*16:], prev[:])
			continue
		}
		rng.Read(buf[i*16 : i*16+16])
		prev = *(*[16]byte)(buf[i*16 : i*16+16])
	}
	return buf
}

func TestIntersect16(t *testing.T) {
	rng := rand.New(rand.NewSource(440))
	for iter := 0; iter < 150; iter++ {
		// pad the backing arrays: the asm over-reads/writes up to 32 bytes per
		// step, which must stay inside one allocation
		a := makeSorted16(rng, rng.Intn(16))
		b := makeSorted16(rng, rng.Intn(16))
		dst := make([]byte, 16*(len(a)+len(b))/16+64)
		want := make([]byte, len(dst))
		got := intersect16(dst, a, b)
		refK := refIntersect16(want, a, b)
		if got != refK {
			t.Fatalf("iter %d: got %d want %d", iter, got, refK)
		}
		for i := 0; i < refK; i++ {
			if dst[i] != want[i] {
				t.Fatalf("iter %d: byte %d got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
	// disjoint sets: empty intersection
	a := make([]byte, 96)
	b := make([]byte, 96)
	b[0] = 0xff
	dst := make([]byte, 64)
	if got := intersect16(dst, a, b); got != 0 {
		t.Fatalf("disjoint: got %d", got)
	}
	// identical sets: full intersection
	set := make([]byte, 96)
	set[15] = 1
	set[31] = 2
	set[47] = 3
	set = set[:48] // len 48, larger backing array (over-read slack)
	dst = make([]byte, 64)
	got := intersect16(dst, set, set)
	if got != 48 || !bytes.Equal(dst[:48], set[:48]) {
		t.Fatalf("identical: got %d dst=%v", got, dst[:48])
	}
}

func BenchmarkIntersect16(b *testing.B) {
	a := make([]byte, 16*256)
	bb := make([]byte, 16*256)
	for i := 0; i < 256; i++ {
		binary.LittleEndian.PutUint64(a[i*16:], uint64(i))
		binary.LittleEndian.PutUint64(bb[i*16:], uint64(i/2))
	}
	dst := make([]byte, 16*256)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		intersect16(dst, a, bb)
	}
}
