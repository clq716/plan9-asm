package dilithium

import (
	"math/rand"
	"testing"
)

// Reference: circl dilithium poly.go addGeneric: p[i] = a[i] + b[i].
func TestAddAVX2Dilithium(t *testing.T) {
	rng := rand.New(rand.NewSource(2837219))
	for i := 0; i < 256; i++ {
		var a, b [256]uint32
		for j := range a {
			a[j] = uint32(rng.Int63n(2 * 8380417))
			b[j] = uint32(rng.Int63n(2 * 8380417))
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

func BenchmarkAddAVX2Dilithium(b *testing.B) {
	var a, bb, p [256]uint32
	for i := range a {
		a[i] = uint32(i)
		bb[i] = uint32(2 * i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addAVX2(&p, &a, &bb)
	}
}
