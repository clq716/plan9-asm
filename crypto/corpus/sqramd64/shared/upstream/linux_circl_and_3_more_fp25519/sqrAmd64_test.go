package fp25519

import (
	"math/big"
	"math/rand"
	"testing"
)

// Elt is the fp25519 field element referenced by the assembly signature.
type Elt [32]byte

var prime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func leToBig(x *Elt) *big.Int {
	b := make([]byte, 32)
	for i := 0; i < 32; i++ {
		b[31-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func modP(x *Elt) *big.Int { return new(big.Int).Mod(leToBig(x), prime) }

func bigToElt(v *big.Int) Elt {
	var e Elt
	b := v.FillBytes(make([]byte, 32))
	for i := 0; i < 32; i++ {
		e[i] = b[31-i]
	}
	return e
}

func TestSqrAmd64(t *testing.T) {
	edges := []Elt{
		bigToElt(big.NewInt(0)),
		bigToElt(big.NewInt(1)),
		bigToElt(new(big.Int).Sub(prime, big.NewInt(1))),
		bigToElt(prime),
		bigToElt(new(big.Int).Lsh(big.NewInt(1), 255)),
	}
	check := func(x, y Elt, tag string) {
		want := new(big.Int).Mod(new(big.Int).Mul(leToBig(&x), leToBig(&x)), prime)
		var z Elt
		sqrAmd64(&z, &x)
		if got := modP(&z); got.Cmp(want) != 0 {
			t.Errorf("%s sqr = %x, want %x", tag, got, want)
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y, "edge")
		}
	}
	rng := rand.New(rand.NewSource(0xc05b))
	for i := 0; i < 256; i++ {
		var x Elt
		rng.Read(x[:])
		y := x
		check(x, y, "random")
	}
}

func BenchmarkSqrAmd64(b *testing.B) {
	x := bigToElt(new(big.Int).SetInt64(0x123456789abcdef))
	var z Elt
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sqrAmd64(&z, &x)
	}
}

// hasBmi2Adx mirrors the upstream Go flag referenced by the assembly
// (fp_amd64.h: CMPB ·hasBmi2Adx(SB), $0).  Fixed to true: the target machine
// supports BMI2+ADX (Broadwell or newer).
var hasBmi2Adx = true
