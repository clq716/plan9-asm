package atomic

import (
	"math/rand"
	"testing"
)

// Reference semantics (Go runtime atomic.Store8): *ptr = val with atomic
// store semantics. The amd64 implementation uses XCHGB, the arm64 one STLRB.
func TestStore8(t *testing.T) {
	for _, want := range []byte{0, 1, 0x7F, 0x80, 0xFF} {
		v := byte(0xAA)
		Store8(&v, want)
		if v != want {
			t.Fatalf("Store8(ptr, %#x): read back %#x", want, v)
		}
	}
	rng := rand.New(rand.NewSource(2837002))
	for i := 0; i < 256; i++ {
		want := byte(rng.Intn(256))
		v := byte(0x55)
		Store8(&v, want)
		if v != want {
			t.Fatalf("round %d: got %#x want %#x", i, v, want)
		}
	}
}

func BenchmarkStore8(b *testing.B) {
	var v byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Store8(&v, byte(i))
	}
}
