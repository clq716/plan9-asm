package fp25519

import (
	"math/rand"
	"testing"
)

// Elt mirrors the assembly type; only its size (32 bytes) matters.
type Elt [32]byte

func TestCmovAmd64(t *testing.T) {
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
			// cmovAmd64: n != 0 copies y into x, n == 0 leaves x unchanged; y is always preserved.
		gotX, gotY := x, y
		cmovAmd64(&gotX, &gotY, n)
		if n == 0 {
			if gotX != x {
				t.Errorf("n=0 changed x: %x", gotX)
			}
		} else if gotX != y {
			t.Errorf("n=%#x x = %x, want y = %x", n, gotX, y)
		}
		if gotY != y {
			t.Errorf("n=%#x changed y: %x", n, gotY)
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

func BenchmarkCmovAmd64(b *testing.B) {
	var x, y Elt
	x[0] = 0x5a
	y[0] = 0xa5
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cmovAmd64(&x, &y, 1)
	}
}
