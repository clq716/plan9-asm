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

	mont := func(x *big.Int) p256Element {
		y := new(big.Int).Lsh(x, 256)
		return limbs(y.Mod(y, p))
	}

	for i := 0; i < 64; i++ {
		a := new(big.Int).Rand(rng, p)
		if i == 0 {
			a.Sub(p, big.NewInt(1))
		}
		if i == 1 {
			a.SetInt64(1)
		}

		if i == 2 {
			a.SetInt64(0)
		}
		src := mont(a)
		var got p256Element
		p256FromMont(&got, &src)
		if want := limbs(a); got != want {
			t.Fatalf("case %d, got %x, want %x", i, got, want)
		}

	}
}
func Measure(b *testing.B) {
	x := p256Element{0x239151ab, 0xad59872, 0xa053, 0x43781}
	var out p256Element
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256FromMont(&out, &x)
	}
}
