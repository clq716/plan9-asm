package dilithium

import (
	"math/rand"
	"testing"
)

// Reference: circl field.go le2qModQ (assumes 0 <= x < 2Q).
func goLe2qModQ(x uint32) uint32 {
	const Q = 8380417
	x -= Q
	mask := uint32(int32(x) >> 31)
	return x + (mask & Q)
}

func TestLe2qModQAVX2(t *testing.T) {
	const Q = 8380417
	rng := rand.New(rand.NewSource(2837805))
	for i := 0; i < 512; i++ {
		var p, want [256]uint32
		for j := range p {
			v := uint32(rng.Int63n(2*Q))
			p[j] = v
			want[j] = goLe2qModQ(v)
		}
		got := p
		le2qModQAVX2(&got)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
	}
	// fixed edges
	for _, v := range []uint32{0, 1, Q - 1, Q, Q + 1, 2*Q - 1, 2*Q - 2} {
		p := [256]uint32{}
		for j := range p {
			p[j] = v
		}
		want := [256]uint32{}
		for j := range want {
			want[j] = goLe2qModQ(v)
		}
		le2qModQAVX2(&p)
		if p != want {
			t.Fatalf("edge %d: got %v want %v", v, p[:4], want[:4])
		}
	}
}

func BenchmarkLe2qModQAVX2(b *testing.B) {
	var p [256]uint32
	for i := range p {
		p[i] = uint32(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		le2qModQAVX2(&p)
	}
}
