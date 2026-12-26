//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of encodeInt32IndexEqual8ContiguousAVX2/SSE against the
// upstream parquet-go default: n advances while words[n] is NOT a broadcast
// of its own first lane, so the result is the index of the first word whose
// 8 lanes are all equal.
package rle

import (
	"math/rand"
	"testing"
)

func broadcast8x4(x int32) [8]int32 { return [8]int32{x, x, x, x, x, x, x, x} }

func refIndexEqual(words [][8]int32) (n int) {
	for n < len(words) && words[n] != broadcast8x4(words[n][0]) {
		n++
	}
	return n
}

func TestEncodeInt32IndexEqual8Contiguous(t *testing.T) {
	prng := rand.New(rand.NewSource(4))
	mkWord := func(broadcast bool) [8]int32 {
		var w [8]int32
		for k := range w {
			if broadcast {
				w[k] = 42
			} else {
				w[k] = int32(prng.Uint32() & 0xffffff)
			}
		}
		return w
	}
	cases := [][][8]int32{
		nil,
		{mkWord(true)},
		{mkWord(false), mkWord(false)},
		{mkWord(false), mkWord(true), mkWord(false)},
		{mkWord(true), mkWord(true)},
		{mkWord(false), mkWord(false), mkWord(false), mkWord(true), mkWord(false)},
	}
	for i, words := range cases {
		want := refIndexEqual(words)
		if got := encodeInt32IndexEqual8ContiguousAVX2(words); got != want {
			t.Errorf("case %d AVX2: got %d, want %d", i, got, want)
		}
		if got := encodeInt32IndexEqual8ContiguousSSE(words); got != want {
			t.Errorf("case %d SSE: got %d, want %d", i, got, want)
		}
	}
	// Random case: a broadcast word at a known position.
	words := make([][8]int32, 33)
	for i := range words {
		words[i] = mkWord(i == 17) // broadcast word at index 17
	}
	if got, want := encodeInt32IndexEqual8ContiguousAVX2(words), 17; got != want {
		t.Errorf("AVX2 random: got %d, want %d", got, want)
	}
	if got, want := encodeInt32IndexEqual8ContiguousSSE(words), 17; got != want {
		t.Errorf("SSE random: got %d, want %d", got, want)
	}
}

func BenchmarkEncodeInt32IndexEqual8ContiguousAVX2(b *testing.B) {
	words := make([][8]int32, 1024)
	for i := 0; i < b.N; i++ {
		encodeInt32IndexEqual8ContiguousAVX2(words)
	}
}

func BenchmarkEncodeInt32IndexEqual8ContiguousSSE(b *testing.B) {
	words := make([][8]int32, 1024)
	for i := 0; i < b.N; i++ {
		encodeInt32IndexEqual8ContiguousSSE(words)
	}
}
