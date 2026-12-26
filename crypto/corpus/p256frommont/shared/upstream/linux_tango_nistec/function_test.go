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

func montgomery(x, modulus *big.Int) p256Element {
	y := new(big.Int).Lsh(x, 256)
	return limbs(y.Mod(y, modulus))
}

func TestImplementation(t *testing.T) {
	p := stdcurve.P256().Params().P
	for i, x := range samples(p) {
		src := montgomery(x, p)
		original := src
		want := limbs(x)
		var got p256Element
		p256FromMont(&got, &src)
		if got != want || src != original {
			t.Fatalf("case %d: got %x, want %x, input changed %t", i, got, want, src != original)
		}
		p256FromMont(&src, &src)
		if src != want {
			t.Fatalf("case %d in place: got %x, want %x", i, src, want)
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	src := p256Element{1, 2, 3, 4}
	var out p256Element
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256FromMont(&out, &src)
	}
}
