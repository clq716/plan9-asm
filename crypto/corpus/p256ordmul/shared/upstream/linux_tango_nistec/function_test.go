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
	inputs := samples(n)
	for i, x := range inputs {
		y := inputs[len(inputs)-1-i]
		if i < 4 {
			y = x
		}
		left, right := montgomery(x, n), montgomery(y, n)
		a, b := left, right
		want := montgomery(new(big.Int).Mul(x, y), n)
		var got p256OrdElement
		p256OrdMul(&got, &left, &right)
		if got != want || left != a || right != b {
			t.Fatalf("case %d: got %x, want %x, input changed %t", i, got, want, left != a || right != b)
		}
		p256OrdMul(&left, &left, &right)
		if left != want {
			t.Fatalf("case %d in place: got %x, want %x", i, left, want)
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	x, y := p256OrdElement{1, 2, 3, 4}, p256OrdElement{5, 6, 7, 8}
	var out p256OrdElement
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256OrdMul(&out, &x, &y)
	}
}
