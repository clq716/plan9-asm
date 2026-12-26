package csidh

import (
	"math/rand"
	"testing"
)

// Reference: circl fp511_generic.go cswap512Generic (constant-time swap).
type fp [8]uint64

func TestCswap512Amd64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837901))
	for i := 0; i < 256; i++ {
		var x, y fp
		for j := range x {
			x[j] = rng.Uint64()
			y[j] = rng.Uint64()
		}
		x0, y0 := x, y
		for _, ch := range []uint8{0, 1} {
			x, y = x0, y0
			cswap512Amd64(&x, &y, ch)
			if ch == 0 {
				if x != x0 || y != y0 {
					t.Fatalf("choice=0 swapped values")
				}
			} else {
				if x != y0 || y != x0 {
					t.Fatalf("choice=1 did not swap: x=%v y=%v", x[:2], y[:2])
				}
			}
		}
	}
}

func BenchmarkCswap512Amd64(b *testing.B) {
	var x, y fp
	for i := range x {
		x[i] = uint64(i)
		y[i] = ^uint64(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cswap512Amd64(&x, &y, uint8(i))
	}
}
