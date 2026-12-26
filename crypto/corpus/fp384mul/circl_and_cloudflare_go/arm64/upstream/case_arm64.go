// Adapted from cloudflare/circl/src/ecc/p384/arith_test.go.
package p384

import (
	"crypto/elliptic"
	"math/big"
	"math/rand"
	"slices"
	"testing"
)

func little(x *big.Int) (v fp384) {
	x.FillBytes(v[:])
	slices.Reverse(v[:])
	return
}

func Check(t *testing.T) {
	t.Helper()
	prime := elliptic.P384().Params().P
	rng := rand.New(rand.NewSource(1))
	invR := new(big.Int).ModInverse(new(big.Int).Lsh(big.NewInt(1), 384), prime)
	for i := 0; i < 256; i++ {
		a := new(big.Int).Rand(rng, prime)
		if i == 0 {
			a.SetInt64(0)
		}
		if i == 1 {
			a.Sub(prime, big.NewInt(1))
		}
		x := little(a)
		b := new(big.Int).Rand(rng, prime)
		y := little(b)
		var out fp384
		fp384Mul(&out, &x, &y)
		want := new(big.Int).Mul(a, b)
		want.Mul(want, invR)
		want.Mod(want, prime)
		if out != little(want) {
			t.Fatalf("case %d, got %x, want %x", i, out, little(want))
		}
	}
}

func Measure(b *testing.B) {
	x := fp384{2, 4, 32, 49, 57, 61}
	y := fp384{82, 9, 7, 2, 8, 1}
	var out fp384
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fp384Mul(&out, &x, &y)
	}
}
