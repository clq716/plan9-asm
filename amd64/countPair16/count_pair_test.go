//go:build !purego

// Differential test of countPair16 against the upstream segmentio/asm
// countPairGeneric: counts the adjacent 16-byte chunk pairs that are equal
// (i = n, 2n, ... while i < len(b), bytes.Equal(b[i-n:i], b[i:i+n])).
package mem
import (
	"bytes"
	"math/rand"
	"testing"
)

// X86 mirrors the upstream github.com/segmentio/asm/cpu feature mask; the
// kernel tests bit 8 (AVX2) before taking the SIMD path, which is supported
// on the verification host.
var X86 uint32 = 1 << 8


func refCountPair(b []byte) int {
	c := 0
	for i := 16; i < len(b); i += 16 {
		if bytes.Equal(b[i-16:i], b[i:i+16]) {
			c++
		}
	}
	return c
}

func TestCountPair(t *testing.T) {
	prng := rand.New(rand.NewSource(16))
	sizes := []int{0, 1, 16, 2 * 16, 3 * 16, 5 * 16, 10 * 16, 100 * 16}
	for _, size := range sizes {
		// Zero buffer: every adjacent pair is equal.
		b := make([]byte, size)
		if got, want := countPair16(b), refCountPair(b); got != want {
			t.Fatalf("zero size=%d: got %d, want %d", size, got, want)
		}
		// Random buffer.
		b = make([]byte, size)
		for i := range b {
			b[i] = byte(prng.Intn(256))
		}
		if got, want := countPair16(b), refCountPair(b); got != want {
			t.Fatalf("random size=%d: got %d, want %d", size, got, want)
		}
		// Periodic chunks: every adjacent pair equal.
		for i := range b {
			b[i] = byte(i % 16)
		}
		if got, want := countPair16(b), refCountPair(b); got != want {
			t.Fatalf("periodic size=%d: got %d, want %d", size, got, want)
		}
	}
	// Known count: 4 identical 16-byte chunks yield 3 equal pairs.
	chunk := bytes.Repeat([]byte{0xAB}, 16)
	b2 := bytes.Repeat(chunk, 4)
	if got, want := countPair16(b2), 3; got != want {
		t.Fatalf("known: got %d, want %d", got, want)
	}
}

func BenchmarkCountPair(b *testing.B) {
	buf := make([]byte, 4096)
	for i := 0; i < b.N; i++ {
		countPair16(buf)
	}
}
