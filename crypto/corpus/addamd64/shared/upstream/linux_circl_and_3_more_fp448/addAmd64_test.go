package fp448

import (
	"math/big"
	"math/rand"
	"testing"
)

// hasBmi2Adx is referenced by the fp header (CHECK_BMI2ADX dispatch).
var hasBmi2Adx bool

type Elt [56]byte

var prime = func() *big.Int { p := new(big.Int).Lsh(big.NewInt(1), 448); p.Sub(p, new(big.Int).Lsh(big.NewInt(1), 224)); return p.Sub(p, big.NewInt(1)) }()

func toBig(x *Elt) *big.Int {
	b := make([]byte, 56)
	for i := 0; i < 56; i++ {
		b[56-1-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func toElt(v *big.Int) Elt {
	var e Elt
	b := v.FillBytes(make([]byte, 56))
	for i := 0; i < 56; i++ {
		e[i] = b[56-1-i]
	}
	return e
}

func TestAddAmd64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837220))
	edges := []*big.Int{
		big.NewInt(0), big.NewInt(1),
		new(big.Int).Sub(prime, big.NewInt(1)), prime,
		new(big.Int).Mul(prime, big.NewInt(2)),
	}
	check := func(x, y *big.Int, tag string) {
		x = new(big.Int).Mod(x, prime)
		y = new(big.Int).Mod(y, prime)
		xe, ye := toElt(x), toElt(y)
		var z Elt
		addAmd64(&z, &xe, &ye)
		want := new(big.Int).Mod(new(big.Int).Add(x, y), prime)
		if got := toBig(&z); new(big.Int).Mod(got, prime).Cmp(want) != 0 {
			t.Fatalf("%s: got %s want %s", tag, got, want)
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y, "edge")
		}
	}
	for i := 0; i < 128; i++ {
		xb := make([]byte, 56)
		yb := make([]byte, 56)
		rng.Read(xb)
		rng.Read(yb)
		check(new(big.Int).SetBytes(xb), new(big.Int).SetBytes(yb), "random")
	}
}

func BenchmarkAddAmd64(b *testing.B) {
	x := toElt(big.NewInt(123456789))
	y := toElt(big.NewInt(987654321))
	var z Elt
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addAmd64(&z, &x, &y)
	}
}
