package dilithium

import (
	"math/rand"
	"testing"
)

const N = 256
const Q = 8380417 // q = 2^23 - 2^13 + 1

// Qinv = -(q^-1) mod 2^32, from upstream field.go.
const Qinv = 4236238847

// montReduceLe2QRef: for x*R <= q*2^32 returns y <= 2q with y = x mod q.
// Transcribed from upstream field.go montReduceLe2Q.
func montReduceLe2QRef(x uint64) uint32 {
	m := (x * Qinv) & 0xffffffff
	return uint32((x + m*uint64(Q)) >> 32)
}

// mulHatRef is the upstream generic pointwise multiplication
// (poly.go mulHatGeneric): z[i] = a[i]*b[i]*R mod q, bounded by 2q.
func mulHatRef(z, a, b *[N]uint32) {
	for i := 0; i < N; i++ {
		z[i] = montReduceLe2QRef(uint64(a[i]) * uint64(b[i]))
	}
}

func randLe2Q(rng *rand.Rand) [N]uint32 {
	var p [N]uint32
	for i := range p {
		p[i] = uint32(rng.Intn(2 * int(Q)))
	}
	return p
}

func TestMulHatAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(0xc060))
	for i := 0; i < 128; i++ {
		a := randLe2Q(rng)
		b := randLe2Q(rng)
		var want, got [N]uint32
		mulHatRef(&want, &a, &b)
		mulHatAVX2(&got, &a, &b)
		for j := 0; j < N; j++ {
			if got[j] > 2*Q {
				t.Fatalf("MulHat[%d] = %d > 2q", j, got[j])
			}
			if got[j] != want[j] {
				t.Fatalf("case %d: got[%d]=%d want=%d", i, j, got[j], want[j])
			}
		}
	}
	// Deterministic vector: a = b = 0 gives z = 0.
	var z, w, a [N]uint32
	mulHatRef(&w, &a, &a)
	mulHatAVX2(&z, &a, &a)
	if z != w {
		t.Fatal("zero vector mismatch")
	}
}

func BenchmarkMulHatAVX2(b *testing.B) {
	rng := rand.New(rand.NewSource(0xc0601))
	a := randLe2Q(rng)
	bb := randLe2Q(rng)
	var z [N]uint32
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulHatAVX2(&z, &a, &bb)
	}
}
