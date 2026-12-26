package common

import (
	"math/rand"
	"testing"
)

// Reference: circl poly.go subGeneric: p[i] = a[i] - b[i] (no reduction).
func TestSubAVX2Common(t *testing.T) {
	rng := rand.New(rand.NewSource(2837803))
	for i := 0; i < 512; i++ {
		var a, b [256]int16
		for j := range a {
			a[j] = int16(rng.Intn(2*3329+1) - 3329)
			b[j] = int16(rng.Intn(2*3329+1) - 3329)
		}
		want := [256]int16{}
		for j := range want {
			want[j] = a[j] - b[j]
		}
		got := a
		subAVX2(&got, &a, &b)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
		// aliasing: p==b
		aliased := b
		subAVX2(&aliased, &a, &b)
		if aliased != want {
			t.Fatalf("round %d alias: got %v want %v", i, aliased[:4], want[:4])
		}
	}
}

func BenchmarkSubAVX2Common(b *testing.B) {
	var a, bb, p [256]int16
	for i := range a {
		a[i] = int16(i)
		bb[i] = int16(2 * i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		subAVX2(&p, &a, &bb)
	}
}
