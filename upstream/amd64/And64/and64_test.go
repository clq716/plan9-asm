//go:build amd64

// Test of And64(ptr, val): LOCK ANDQ. Reference = plain Go x & val, with
// explicit expected values from a fixed PRNG stream.
package runtime

import (
	"math/rand"
	"testing"
)

func TestAnd64(t *testing.T) {
	prng := rand.New(rand.NewSource(80))
	for iter := 0; iter < 128; iter++ {
		x := prng.Uint64()
		v := prng.Uint64()
		want := x & v
		And64(&x, v)
		if x != want {
			t.Fatalf("iter %d: got %#x, want %#x", iter, x, want)
		}
	}
	// Edge cases with explicit expectations
	var z uint64 = 0x0f0f0f0f0f0f0f0f
	And64(&z, 0x00ffffffffffffff)
	if z != 0x000f0f0f0f0f0f0f {
		t.Fatalf("edge: got %#x, want 0x000f0f0f0f0f0f0f", z)
	}
	var one uint64 = 1
	And64(&one, 0)
	if one != 0 {
		t.Fatalf("zero-mask: got %#x, want 0", one)
	}
}

func BenchmarkAnd64(b *testing.B) {
	var x uint64 = 0xffffffffffffffff
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		And64(&x, 0x0f0f0f0f0f0f0f0f)
	}
}
