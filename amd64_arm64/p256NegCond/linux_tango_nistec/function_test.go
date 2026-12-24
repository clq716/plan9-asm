//go:build (amd64 || arm64) && !purego

package nistec

import (
	stdcurve "crypto/elliptic"
	"math/big"
	"math/rand"
	"testing"
)

func limbs(x *big.Int) (words p256Element) {
	for i, word := range x.Bits() {
		words[i] = uint64(word)
	}
	return
}

func samples(modulus *big.Int) []*big.Int {
	inputs := []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(modulus, big.NewInt(1)), new(big.Int).Lsh(big.NewInt(1), 192)}
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 64; i++ {
		inputs = append(inputs, new(big.Int).Rand(rng, modulus))
	}
	return inputs
}

func TestImplementation(t *testing.T) {
	p := stdcurve.P256().Params().P
	for i, x := range samples(p) {
		for _, cond := range []int{0, 1} {
			got := limbs(x)
			want := got
			// These routines encode the negation of zero as p.
			if cond == 1 {
				want = limbs(new(big.Int).Sub(p, x))
			}
			p256NegCond(&got, cond)
			if got != want {
				t.Fatalf("case %d, cond %d: got %x, want %x", i, cond, got, want)
			}
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	value := p256Element{1, 2, 3, 4}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256NegCond(&value, i&1)
	}
}
