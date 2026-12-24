package fp25519

import (
	"math/big"
	"math/rand"
	"testing"
)

// Elt is the fp25519 field element (32-byte little-endian).
type Elt [32]byte

var prime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func toBig(x *Elt) *big.Int {
	b := make([]byte, 32)
	for i := 0; i < 32; i++ {
		b[31-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func TestModpAmd64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837905))
	edges := []*big.Int{
		big.NewInt(0), big.NewInt(1), big.NewInt(18), big.NewInt(19),
		new(big.Int).Sub(prime, big.NewInt(1)), prime,
		new(big.Int).Add(prime, big.NewInt(1)),
		new(big.Int).Lsh(big.NewInt(1), 255),
	}
	// 2^256-1
	two256 := new(big.Int).Lsh(big.NewInt(1), 256)
	max := new(big.Int).Sub(two256, big.NewInt(1))
	edges = append(edges, max)
	check := func(v *big.Int, tag string) {
		var x Elt
		b := v.FillBytes(make([]byte, 32))
		for i := 0; i < 32; i++ {
			x[i] = b[31-i]
		}
		modpAmd64(&x)
		want := new(big.Int).Mod(v, prime)
		if got := toBig(&x); got.Cmp(want) != 0 {
			t.Fatalf("%s: got %s want %s", tag, got, want)
		}
	}
	for i, v := range edges {
		check(v, "edge")
		_ = i
	}
	for i := 0; i < 256; i++ {
		b := make([]byte, 32)
		rng.Read(b)
		v := new(big.Int).SetBytes(b)
		check(v, "random")
	}
}

func BenchmarkModpAmd64(b *testing.B) {
	var x Elt
	for i := range x {
		x[i] = byte(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		modpAmd64(&x)
	}
}
