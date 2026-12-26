//go:build amd64

// Test of sSE2XorSlice(in, out): out[i] ^= in[i] for the first
// len(in)-len(in)%16 bytes (kernel contract: len(in) multiple of 16).
package reedsolomon

import (
	"math/rand"
	"testing"
)

func TestSSE2XorSlice(t *testing.T) {
	prng := rand.New(rand.NewSource(63))
	for _, n16 := range []int{1, 2, 8, 64} {
		n := 16 * n16
		in := make([]byte, n)
		out := make([]byte, n)
		for i := range in {
			in[i] = byte(prng.Intn(256))
			out[i] = byte(prng.Intn(256))
		}
		want := make([]byte, n)
		for i := range in {
			want[i] = in[i] ^ out[i]
		}
		sSE2XorSlice(in, out)
		for i := range in {
			if out[i] != want[i] {
				t.Fatalf("n=%d: out[%d] = %#x, want %#x", n, i, out[i], want[i])
			}
		}
	}
}

func BenchmarkSSE2XorSlice(b *testing.B) {
	in := make([]byte, 16*256)
	out := make([]byte, 16*256)
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sSE2XorSlice(in, out)
	}
}
