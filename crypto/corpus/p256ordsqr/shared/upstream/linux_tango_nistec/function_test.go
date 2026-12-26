//go:build (amd64 || arm64) && !purego

package nistec

import (
	stdcurve "crypto/elliptic"
	"math/big"
	"math/rand"
	"testing"
)

func limbs(x *big.Int) (words p256OrdElement) {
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

func montgomery(x, modulus *big.Int) p256OrdElement {
	y := new(big.Int).Lsh(x, 256)
	return limbs(y.Mod(y, modulus))
}

func TestImplementation(t *testing.T) {
	n := stdcurve.P256().Params().N
	for i, x := range samples(n) {
		for _, rounds := range []int{1, 2, 4, 17} {
			src := montgomery(x, n)
			original := src
			ref := new(big.Int).Set(x)
			for j := 0; j < rounds; j++ {
				ref.Mul(ref, ref).Mod(ref, n)
			}
			want := montgomery(ref, n)
			var got p256OrdElement
			p256OrdSqr(&got, &src, rounds)
			if got != want || src != original {
				t.Fatalf("case %d, rounds %d: got %x, want %x, input changed %t", i, rounds, got, want, src != original)
			}
			p256OrdSqr(&src, &src, rounds)
			if src != want {
				t.Fatalf("case %d in place, rounds %d: got %x, want %x", i, rounds, src, want)
			}
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	x := p256OrdElement{1, 2, 3, 4}
	var out p256OrdElement
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256OrdSqr(&out, &x, 1)
	}
}
