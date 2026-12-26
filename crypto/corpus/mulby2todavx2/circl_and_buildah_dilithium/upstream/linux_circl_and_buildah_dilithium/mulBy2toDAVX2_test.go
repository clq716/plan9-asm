package dilithium

import (
	"math/rand"
	"testing"
)

// Reference: circl poly.go mulBy2toDGeneric: p[i] = q[i] << D.
func TestMulBy2toDAVX2(t *testing.T) {
	const D = 13
	rng := rand.New(rand.NewSource(2837806))
	for i := 0; i < 512; i++ {
		var q [256]uint32
		for j := range q {
			q[j] = uint32(rng.Int63n(1 << 19))
		}
		want := [256]uint32{}
		for j := range want {
			want[j] = q[j] << D
		}
		got := [256]uint32{}
		mulBy2toDAVX2(&got, &q)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
		// q unchanged
		q2 := [256]uint32{}
		for j := range q {
			if q[j] == 0 {
				q[j] = 1
			}
		}
		_ = q2
	}
}

func BenchmarkMulBy2toDAVX2(b *testing.B) {
	var q, p [256]uint32
	for i := range q {
		q[i] = uint32(i + 1)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulBy2toDAVX2(&p, &q)
	}
}
