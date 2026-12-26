package common

import (
	"math/rand"
	"testing"
)

// Reference: circl poly.go addGeneric: p[i] = a[i] + b[i].
func TestAddAVX2Common(t *testing.T) {
	rng := rand.New(rand.NewSource(2837218))
	for i := 0; i < 256; i++ {
		var a, b [256]int16
		for j := range a {
			a[j] = int16(rng.Intn(2*3329+1) - 3329)
			b[j] = int16(rng.Intn(2*3329+1) - 3329)
		}
		want := a
		for j := range want {
			want[j] += b[j]
		}
		got := a
		addAVX2(&got, &a, &b)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
	}
}

func BenchmarkAddAVX2Common(b *testing.B) {
	var a, bb, p [256]int16
	for i := range a {
		a[i] = int16(i)
		bb[i] = int16(-i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addAVX2(&p, &a, &bb)
	}
}
