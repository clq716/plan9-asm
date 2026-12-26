package fourq

import (
	"math/rand"
	"testing"
)

// Reference: circl fq_noasm.go fqCmov: if b != 0, c = a (two Fp limbs).
// Fq mirrors fourq Fq = [2]Fp (32 bytes).
type Fq [32]byte

func TestFqCmov(t *testing.T) {
	rng := rand.New(rand.NewSource(2837904))
	for i := 0; i < 256; i++ {
		var a, c Fq
		rng.Read(a[:])
		rng.Read(c[:])
		c0 := c
		fqCmov(&c, &a, 0)
		if c != c0 {
			t.Fatal("b=0 modified c")
		}
		c = c0
		fqCmov(&c, &a, 1)
		if c != a {
			t.Fatal("b=1 did not copy a")
		}
	}
}

func BenchmarkFqCmov(b *testing.B) {
	var a, c Fq
	for i := range a {
		a[i] = byte(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fqCmov(&c, &a, i&1)
	}
}
