package fp25519

import (
	"math/rand"
	"testing"
)

// Elt mirrors the assembly type; only its size (32 bytes) matters.
type Elt [32]byte

func TestCswapAmd64(t *testing.T) {
	edges := []Elt{
		{},
		{1},
		{0xff, 0xfe, 0xfd},
	}
	full := Elt{}
	for i := range full {
		full[i] = byte(0xff - i)
	}
	edges = append(edges, full)
	check := func(x, y Elt) {
		for _, n := range []uint{0, 1} {
			// cswapAmd64: n != 0 exchanges x and y, n == 0 leaves both unchanged.
		gotX, gotY := x, y
		cswapAmd64(&gotX, &gotY, n)
		wantX, wantY := x, y
		if n != 0 {
			wantX, wantY = y, x
		}
		if gotX != wantX || gotY != wantY {
			t.Errorf("n=%#x got (%x, %x), want (%x, %x)", n, gotX, gotY, wantX, wantY)
		}
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y)
		}
	}
	rng := rand.New(rand.NewSource(0x04add5))
	for i := 0; i < 256; i++ {
		var x, y Elt
		rng.Read(x[:])
		rng.Read(y[:])
		check(x, y)
	}
}

func BenchmarkCswapAmd64(b *testing.B) {
	var x, y Elt
	x[0] = 0x5a
	y[0] = 0xa5
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cswapAmd64(&x, &y, 1)
	}
}
