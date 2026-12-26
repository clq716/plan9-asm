package dilithium

import (
	"math/rand"
	"testing"
)

const N = 256
const Q = 8380417 // q = 2^23 - 2^13 + 1

// reduceLe2QRef returns y < 2q with y = x mod q.
// Transcribed from upstream field.go ReduceLe2Q.
func reduceLe2QRef(x uint32) uint32 {
	x1 := x >> 23
	x2 := x & 0x7fffff
	return x2 + (x1 << 13) - x1
}

func TestReduceLe2QAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(0xc061))
	// Full 32-bit random inputs, as in upstream TestReduceLe2QAgainstGeneric.
	for i := 0; i < 128; i++ {
		var a, got, want [N]uint32
		for j := range a {
			a[j] = rng.Uint32()
			want[j] = reduceLe2QRef(a[j])
		}
		got = a
		reduceLe2QAVX2(&got)
		for j := 0; j < N; j++ {
			if got[j] >= 2*Q {
				t.Fatalf("case %d: [%d]=%d not < 2q", i, j, got[j])
			}
			if got[j] != want[j] {
				t.Fatalf("case %d: [%d]=%d want=%d", i, j, got[j], want[j])
			}
		}
	}
	// Deterministic vector: q maps to q + (1<<13) - 1 - ... exercise the wrap:
	// x = 2^23 gives x1=1, x2=0 -> y = 2^13 - 1 = 8191.
	var p [N]uint32
	for i := range p {
		p[i] = 1 << 23
	}
	var want [N]uint32
	for i := range want {
		want[i] = reduceLe2QRef(1 << 23)
	}
	reduceLe2QAVX2(&p)
	for i := range p {
		if p[i] != want[i] {
			t.Fatalf("[%d]=%d want=%d", i, p[i], want[i])
		}
	}
}

func BenchmarkReduceLe2QAVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(0xc0611))
	var p [N]uint32
	for i := range p {
		p[i] = rng.Uint32()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reduceLe2QAVX2(&p)
	}
}
