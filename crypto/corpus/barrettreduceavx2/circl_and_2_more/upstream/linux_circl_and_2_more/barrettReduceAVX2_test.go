package common

import (
	"math/rand"
	"testing"
)

// Reference: cloudflare/circl pke/kyber/internal/common/field.go barrettReduce.
func goBarrettReduce(x int16) int16 {
	const Q = 3329
	return x - int16((int32(x)*20159)>>26)*Q
}

func TestBarrettReduceAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837801))
	for i := 0; i < 512; i++ {
		var p, want [256]int16
		for j := range p {
			v := int16(rng.Intn(65536) - 32768)
			p[j] = v
			want[j] = goBarrettReduce(v)
		}
		got := p
		barrettReduceAVX2(&got)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
	}
}

func BenchmarkBarrettReduceAVX2(b *testing.B) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i * 13)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		barrettReduceAVX2(&p)
	}
}
