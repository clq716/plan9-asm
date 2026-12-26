package swizzle

import (
	"bytes"
	"math/rand"
	"testing"
)

// refBgra swaps bytes 0 and 2 of every 4-byte group: what bgra16 does with
// one PSHUFB per 16-byte block (control mask 02 01 00 03 06 05 04 07 ...).
func refBgra(p []byte) {
	for i := 0; i+3 < len(p); i += 4 {
		p[i], p[i+2] = p[i+2], p[i]
	}
}

func TestBgra16(t *testing.T) {
	// Frozen vector: the 16 bytes 0x00..0x0f.
	in := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	want := []byte{2, 1, 0, 3, 6, 5, 4, 7, 10, 9, 8, 11, 14, 13, 12, 15}
	got := append([]byte(nil), in...)
	bgra16(got)
	if !bytes.Equal(got, want) {
		t.Fatalf("frozen vector: got %v, want %v", got, want)
	}

	rng := rand.New(rand.NewSource(1))
	for _, n := range []int{16, 32, 48, 64, 128, 1024, 4096} {
		src := make([]byte, n)
		rng.Read(src)
		got := append([]byte(nil), src...)
		want := append([]byte(nil), src...)
		refBgra(want)
		bgra16(got)
		if !bytes.Equal(got, want) {
			t.Fatalf("len %d: got %v, want %v", n, got, want)
		}
		// The swap is an involution: applying it twice restores the input.
		bgra16(got)
		if !bytes.Equal(got, src) {
			t.Fatalf("len %d: not idempotent, got %v, want %v", n, got, src)
		}
	}

	// A length which is not a multiple of 16 is left untouched (ANDQ $15).
	for _, n := range []int{0, 4, 8, 12, 20, 31, 33} {
		src := make([]byte, n)
		rng.Read(src)
		got := append([]byte(nil), src...)
		bgra16(got)
		if !bytes.Equal(got, src) {
			t.Fatalf("len %d: modified, got %v, want %v", n, got, src)
		}
	}
}

func BenchmarkBgra16(b *testing.B) {
	buf := make([]byte, 4096)
	rand.New(rand.NewSource(2)).Read(buf)
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bgra16(buf)
	}
}
