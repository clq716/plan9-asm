package common

import (
	"math/rand"
	"testing"
)

// Reference: circl field.go barrettReduce + csubq (normalizeGeneric).
func goNormalize(x int16) int16 {
	const Q = 3329
	x = x - int16((int32(x)*20159)>>26)*Q
	x -= Q
	x += (x >> 15) & Q
	return x
}

func TestNormalizeAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837802))
	for i := 0; i < 512; i++ {
		var p, want [256]int16
		for j := range p {
			v := int16(rng.Intn(65536) - 32768)
			p[j] = v
			want[j] = goNormalize(v)
		}
		got := p
		normalizeAVX2(&got)
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:4], want[:4])
		}
	}
}

func BenchmarkNormalizeAVX2(b *testing.B) {
	var p [256]int16
	for i := range p {
		p[i] = int16(i*13 - 2000)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		normalizeAVX2(&p)
	}
}
