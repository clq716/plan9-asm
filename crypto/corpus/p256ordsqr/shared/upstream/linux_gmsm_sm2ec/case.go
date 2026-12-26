// Adapted from emmansun/gmsm/src/internal/sm2ec/p256_asm_ord_test.go.
package sm2ec

import (
	"math/big"
	"math/rand"
	"testing"
)

type p256OrdElement [4]uint64

func limbs(n *big.Int) (out p256OrdElement) {
	for i, v := range n.Bits() {
		out[i] = uint64(v)
	}
	return
}
func Check(t *testing.T) {
	t.Helper()
	p, _ := new(big.Int).SetString("FFFFFFFEFFFFFFFFFFFFFFFFFFFFFFFF7203DF6B21C6052B53BBF40939D54123", 16)
	rng := rand.New(rand.NewSource(1))

	mont := func(x *big.Int) p256OrdElement {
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

		x := mont(a)
		for _, rounds := range []int{1, 4} {
			var got p256OrdElement
			p256OrdSqr(&got, &x, rounds)
			y := new(big.Int).Set(a)
			for j := 0; j < rounds; j++ {
				y.Mul(y, y).Mod(y, p)
			}
			if want := mont(y); got != want {
				t.Fatalf("case %d, rounds %d, got %x, want %x", i, rounds, got, want)
			}
		}

	}
}
func Measure(b *testing.B) {
	x := p256OrdElement{0x239151ab, 0xad59872, 0xa053, 0x43781}
	var out p256OrdElement
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256OrdSqr(&out, &x, 20)
	}
}
