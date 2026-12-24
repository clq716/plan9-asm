package main

import (
	"math/rand"
	"testing"
)

func refCountNewlines(input []byte, length int) int {
	n := 0
	for i := 0; i < length; i++ {
		if input[i] == '\n' {
			n++
		}
	}
	return n
}

func TestCountNewlines(t *testing.T) {
	rng := rand.New(rand.NewSource(468))
	for iter := 0; iter < 200; iter++ {
		n := rng.Intn(300)
		input := make([]byte, n)
		rng.Read(input)
		got := countNewlines(input, n)
		want := refCountNewlines(input, n)
		if got != want {
			t.Fatalf("iter %d n=%d: got %d want %d", iter, n, got, want)
		}
	}
	// fixed vectors
	if got := countNewlines([]byte("a\nb\nc\n"), 6); got != 3 {
		t.Fatalf("fixed: got %d", got)
	}
	if got := countNewlines([]byte("no newlines"), 11); got != 0 {
		t.Fatalf("zero: got %d", got)
	}
}

func BenchmarkCountNewlines(b *testing.B) {
	input := make([]byte, 4096)
	rng := rand.New(rand.NewSource(469))
	for i := range input {
		if rng.Intn(16) == 0 {
			input[i] = '\n'
		} else {
			input[i] = byte(rng.Intn(96) + 32)
		}
	}
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		countNewlines(input, 4096)
	}
}
