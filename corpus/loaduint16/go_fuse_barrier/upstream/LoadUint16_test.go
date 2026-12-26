package barrier

import (
	"math/rand"
	"testing"
)

// Reference semantics: atomic load of a uint16 (go-fuse internal/barrier).
func TestLoadUint16(t *testing.T) {
	for _, want := range []uint16{0, 1, 0x8000, 0xFFFF} {
		v := want
		if got := LoadUint16(&v); got != want {
			t.Fatalf("LoadUint16: got %#x want %#x", got, want)
		}
	}
	rng := rand.New(rand.NewSource(2837001))
	for i := 0; i < 256; i++ {
		want := uint16(rng.Intn(65536))
		v := want
		if got := LoadUint16(&v); got != want {
			t.Fatalf("round %d: got %#x want %#x", i, got, want)
		}
	}
}

func BenchmarkLoadUint16(b *testing.B) {
	v := uint16(0x1234)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = LoadUint16(&v)
	}
}

var sink uint16
