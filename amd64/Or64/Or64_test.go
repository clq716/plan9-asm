package runtime

import (
	"math/rand"
	"testing"
)

// Reference: LOCK ORQ - atomic bitwise OR of val into *ptr.
func TestOr64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837501))
	for i := 0; i < 64; i++ {
		v := rng.Uint64()
		val := rng.Uint64()
		want := v | val
		Or64(&v, val)
		if v != want {
			t.Fatalf("case %d: got %#x want %#x", i, v, want)
		}
	}
	v := uint64(0xDEADBEEFCAFEBABE)
	Or64(&v, 0)
	if v != 0xDEADBEEFCAFEBABE {
		t.Fatalf("OR 0 changed value: %#x", v)
	}
}

func BenchmarkOr64(b *testing.B) {
	var v uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Or64(&v, uint64(i))
	}
}
