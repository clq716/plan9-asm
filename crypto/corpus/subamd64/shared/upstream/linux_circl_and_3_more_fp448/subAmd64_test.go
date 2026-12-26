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

func TestSubAmd64(t *testing.T) {
	edges := []Elt{
		bigToElt(big.NewInt(0)),
		bigToElt(big.NewInt(1)),
		bigToElt(new(big.Int).Sub(prime, big.NewInt(1))),
		bigToElt(prime),
		bigToElt(new(big.Int).Add(prime, big.NewInt(1))),
		bigToElt(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 448), big.NewInt(1))),
	}
	check := func(x, y Elt, tag string, alias int) {
		want := new(big.Int).Mod(new(big.Int).Sub(leToBig(&x), leToBig(&y)), prime)
		gotX, gotY := x, y
		var z Elt
		switch alias {
		case 0:
			subAmd64(&z, &gotX, &gotY)
		case 1:
			z = gotX
			subAmd64(&z, &z, &gotY)
		case 2:
			z = gotY
			subAmd64(&z, &gotX, &z)
		}
		if got := modP(&z); got.Cmp(want) != 0 {
			t.Errorf("%s alias=%d sub = %x, want %x", tag, alias, got, want)
		}
		if gotX != x || gotY != y {
			t.Errorf("%s alias=%d inputs modified", tag, alias)
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			for a := 0; a < 3; a++ {
				check(x, y, "edge", a)
			}
		}
	}
	rng := rand.New(rand.NewSource(0x04add5))
	for i := 0; i < 256; i++ {
		var x, y Elt
		rng.Read(x[:])
		rng.Read(y[:])
		for a := 0; a < 3; a++ {
			check(x, y, "random", a)
		}
	}
}

func BenchmarkSubAmd64(b *testing.B) {
	x := bigToElt(new(big.Int).SetInt64(0x123456789abcdef))
	y := bigToElt(new(big.Int).SetInt64(0x11223344556677))
	var z Elt
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		subAmd64(&z, &x, &y)
	}
}
