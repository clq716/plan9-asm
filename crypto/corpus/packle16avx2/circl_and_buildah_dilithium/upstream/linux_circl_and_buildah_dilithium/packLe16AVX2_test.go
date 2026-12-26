package dilithium

import (
	"math/rand"
	"testing"
)

// Reference: circl pack.go packLe16Generic: buf[i] = p[j] | p[j+1]<<4.
func TestPackLe16AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837807))
	for i := 0; i < 512; i++ {
		var p [256]uint32
		for j := range p {
			p[j] = uint32(rng.Int63n(16))
		}
		var got [128]byte
		packLe16AVX2(&p, &got[0])
		var want [128]byte
		j := 0
		for i := 0; i < 128; i++ {
			want[i] = byte(p[j]) | byte(p[j+1]<<4)
			j += 2
		}
		if got != want {
			t.Fatalf("round %d: got %v want %v", i, got[:8], want[:8])
		}
	}
}

func BenchmarkPackLe16AVX2(b *testing.B) {
	var p [256]uint32
	for i := range p {
		p[i] = uint32(i % 16)
	}
	var buf [128]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		packLe16AVX2(&p, &buf[0])
	}
}
