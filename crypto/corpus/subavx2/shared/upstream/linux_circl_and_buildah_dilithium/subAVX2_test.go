package dilithium

import (
	"math/rand"
	"testing"
)

// Reference: circl sign/internal/dilithium poly.go subGeneric:
// p[i] = a[i] + 2Q - b[i] (b assumed < 2Q).
func TestSubAVX2Dilithium(t *testing.T) {
	const Q = 8380417
	rng := rand.New(rand.NewSource(2837804))
	for i := 0; i < 512; i++ {
		var a, b [256]uint32
		for j := range a {
			a[j] = uint32(rng.Int63n(2*Q))
			b[j] = uint32(rng.Int63n(2*Q))
		}
		want := [256]uint32{}
		for j := range want {
			want[j] = a[j] + (2*Q - b[j])
		}
		got := a
		subAVX2(&got, &a, &b)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
		aliased := b
		subAVX2(&aliased, &a, &b)
		if aliased != want {
			t.Fatalf("round %d alias: got %v want %v", i, aliased[:4], want[:4])
		}
	}
}

func BenchmarkSubAVX2Dilithium(b *testing.B) {
	var a, bb, p [256]uint32
	for i := range a {
		a[i] = uint32(i)
		bb[i] = uint32(2 * i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		subAVX2(&p, &a, &bb)
	}
}
