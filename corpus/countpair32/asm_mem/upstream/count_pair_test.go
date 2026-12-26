//go:build !purego

// Differential test of countPair32 against the upstream segmentio/asm
// countPairGeneric: counts the adjacent 32-byte chunk pairs that are equal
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
	for i := 32; i < len(b); i += 32 {
		if bytes.Equal(b[i-32:i], b[i:i+32]) {
			c++
		}
	}
	return c
}

func TestCountPair(t *testing.T) {
	prng := rand.New(rand.NewSource(32))
	sizes := []int{0, 1, 32, 2 * 32, 3 * 32, 5 * 32, 10 * 32, 100 * 32}
	for _, size := range sizes {
		// Zero buffer: every adjacent pair is equal.
		b := make([]byte, size)
		if got, want := countPair32(b), refCountPair(b); got != want {
			t.Fatalf("zero size=%d: got %d, want %d", size, got, want)
		}
		// Random buffer.
		b = make([]byte, size)
		for i := range b {
			b[i] = byte(prng.Intn(256))
		}
		if got, want := countPair32(b), refCountPair(b); got != want {
			t.Fatalf("random size=%d: got %d, want %d", size, got, want)
		}
		// Periodic chunks: every adjacent pair equal.
		for i := range b {
			b[i] = byte(i % 32)
		}
		if got, want := countPair32(b), refCountPair(b); got != want {
			t.Fatalf("periodic size=%d: got %d, want %d", size, got, want)
		}
	}
	// Known count: 4 identical 32-byte chunks yield 3 equal pairs.
	chunk := bytes.Repeat([]byte{0xAB}, 32)
	b2 := bytes.Repeat(chunk, 4)
	if got, want := countPair32(b2), 3; got != want {
		t.Fatalf("known: got %d, want %d", got, want)
	}
}

func BenchmarkCountPair(b *testing.B) {
	buf := make([]byte, 4096)
	for i := 0; i < b.N; i++ {
		countPair32(buf)
	}
}
