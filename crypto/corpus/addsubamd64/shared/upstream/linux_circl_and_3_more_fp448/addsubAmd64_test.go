package fp448

import (
	"math/big"
	"math/rand"
	"testing"
)

// Elt mirrors the assembly type; only its size (56 bytes little-endian) matters.
type Elt [56]byte

var prime = new(big.Int).Sub(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 448), new(big.Int).Lsh(big.NewInt(1), 224)), big.NewInt(1))

func leToBig(x *Elt) *big.Int {
	b := make([]byte, 56)
	for i := 0; i < 56; i++ {
		b[55-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func modP(x *Elt) *big.Int {
	return new(big.Int).Mod(leToBig(x), prime)
}

func bigToElt(v *big.Int) Elt {
	var e Elt
	b := v.FillBytes(make([]byte, 56))
	for i := 0; i < 56; i++ {
		e[i] = b[55-i]
	}
	return e
}

func TestAddsubAmd64(t *testing.T) {
	edges := []Elt{
		bigToElt(big.NewInt(0)),
		bigToElt(big.NewInt(1)),
		bigToElt(new(big.Int).Sub(prime, big.NewInt(1))),
		bigToElt(prime),
		bigToElt(new(big.Int).Add(prime, big.NewInt(1))),
		bigToElt(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 448), big.NewInt(1))),
	}
	check := func(x, y Elt, tag string) {
		wantAdd := new(big.Int).Mod(new(big.Int).Add(leToBig(&x), leToBig(&y)), prime)
		wantSub := new(big.Int).Mod(new(big.Int).Sub(leToBig(&x), leToBig(&y)), prime)
		gotX, gotY := x, y
		addsubAmd64(&gotX, &gotY)
		if got := modP(&gotX); got.Cmp(wantAdd) != 0 {
			t.Errorf("%s add = %x, want %x", tag, got, wantAdd)
		}
		if got := modP(&gotY); got.Cmp(wantSub) != 0 {
			t.Errorf("%s sub = %x, want %x", tag, got, wantSub)
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y, "edge")
		}
	}
	rng := rand.New(rand.NewSource(0x04add5))
	for i := 0; i < 256; i++ {
		var x, y Elt
		rng.Read(x[:])
		rng.Read(y[:])
		check(x, y, "random")
	}
}

func BenchmarkAddsubAmd64(b *testing.B) {
	x := bigToElt(new(big.Int).SetInt64(0x123456789abcdef))
	y := bigToElt(new(big.Int).SetInt64(0xfedcba987654321))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addsubAmd64(&x, &y)
	}
}
