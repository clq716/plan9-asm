// Adapted from emmansun/gmsm/src/internal/sm2ec/diff_test.go.
package sm2ec

import (
	"math/big"
	"math/rand"
	"testing"
)

type p256Element [4]uint64

func limbs(n *big.Int) (out p256Element) {
	for i, v := range n.Bits() {
		out[i] = uint64(v)
	}
	return
}
func Check(t *testing.T) {
	t.Helper()
	p, _ := new(big.Int).SetString("FFFFFFFEFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF00000000FFFFFFFFFFFFFFFF", 16)
	rng := rand.New(rand.NewSource(1))

	for i := 0; i < 64; i++ {
		a := new(big.Int).Rand(rng, p)
		if i == 0 {
			a.Sub(p, big.NewInt(1))
		}
		if i == 1 {
			a.SetInt64(1)
		}

		if a.Sign() == 0 {
			a.SetInt64(1)
		}
		for _, cond := range []int{0, 1} {
			got := limbs(a)
			want := got
			if cond == 1 {
				want = limbs(new(big.Int).Sub(p, a))
			}
			p256NegCond(&got, cond)
			if got != want {
				t.Fatalf("case %d, cond %d, got %x, want %x", i, cond, got, want)
			}
		}

	}
}
func Measure(b *testing.B) {
	x := p256Element{0x239151ab, 0xad59872, 0xa053, 0x43781}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256NegCond(&x, 1)
	}
}
