package swizzle

import (
	"bytes"
	"math/rand"
	"testing"
)

// refBgra swaps bytes 0 and 2 of every 4-byte group, which is what bgra4
// does one group at a time (MOVB 0(SI) / MOVB 2(SI)).
func refBgra(p []byte) {
	for i := 0; i+3 < len(p); i += 4 {
		p[i], p[i+2] = p[i+2], p[i]
	}
}

func TestBgra4(t *testing.T) {
	// Frozen vector: the 8 bytes 0x00..0x07.
	in := []byte{0, 1, 2, 3, 4, 5, 6, 7}
	want := []byte{2, 1, 0, 3, 6, 5, 4, 7}
	got := append([]byte(nil), in...)
	bgra4(got)
	if !bytes.Equal(got, want) {
		t.Fatalf("frozen vector: got %v, want %v", got, want)
	}

	rng := rand.New(rand.NewSource(1))
	for _, n := range []int{4, 8, 12, 64, 128, 1024, 4096} {
		src := make([]byte, n)
		rng.Read(src)
		got := append([]byte(nil), src...)
		want := append([]byte(nil), src...)
		refBgra(want)
		bgra4(got)
		if !bytes.Equal(got, want) {
			t.Fatalf("len %d: got %v, want %v", n, got, want)
		}
		// The swap is an involution: applying it twice restores the input.
		bgra4(got)
		if !bytes.Equal(got, src) {
			t.Fatalf("len %d: not idempotent, got %v, want %v", n, got, src)
		}
	}

	// A length which is not a multiple of 4 is left untouched (ANDQ $3).
	for _, n := range []int{0, 1, 2, 3, 5, 7, 9} {
		src := make([]byte, n)
		rng.Read(src)
		got := append([]byte(nil), src...)
		bgra4(got)
		if !bytes.Equal(got, src) {
			t.Fatalf("len %d: modified, got %v, want %v", n, got, src)
		}
	}
}

func BenchmarkBgra4(b *testing.B) {
	buf := make([]byte, 4096)
	rand.New(rand.NewSource(2)).Read(buf)
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bgra4(buf)
	}
}
