package main

import (
	"math/rand"
	"testing"
)

func refToLower(input, output []byte, length int) {
	for i := 0; i < length; i++ {
		c := input[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		output[i] = c
	}
}

func TestBytesToLower(t *testing.T) {
	rng := rand.New(rand.NewSource(466))
	for iter := 0; iter < 200; iter++ {
		n := rng.Intn(200)
		input := make([]byte, n)
		rng.Read(input)
		got := make([]byte, n+16)
		want := make([]byte, n+16)
		for i := n; i < len(got); i++ {
			got[i] = 0xA5
			want[i] = 0xA5
		}
		bytesToLower(input, got, n)
		refToLower(input, want, n)
		for i := 0; i < len(got); i++ {
			if got[i] != want[i] {
				t.Fatalf("iter %d byte %d: got %#x want %#x", iter, i, got[i], want[i])
			}
		}
	}
	// fixed vector
	got := make([]byte, 5)
	bytesToLower([]byte{'A', 'b', 'Z', '_', 'C'}, got, 5)
	if string(got) != "abz_c" {
		t.Fatalf("fixed: %q", got)
	}
}

func BenchmarkBytesToLower(b *testing.B) {
	input := make([]byte, 4096)
	rng := rand.New(rand.NewSource(467))
	rng.Read(input)
	output := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bytesToLower(input, output, 4096)
	}
}
