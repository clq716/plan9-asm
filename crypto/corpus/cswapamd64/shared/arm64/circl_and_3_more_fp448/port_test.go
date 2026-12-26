//go:build arm64 || plan9_record

package fp448

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, y *Elt, n uint)

func refCswap(x, y Elt, n uint) (Elt, Elt) {
	if n != 0 {
		x, y = y, x
	}
	return x, y
}

// Limbs that differ in every bit or in one, next to random ones.
func portRandom(r *rand.Rand, edge bool) (e Elt) {
	for i := 0; i < 7; i++ {
		v := r.Uint64()
		if edge {
			v = []uint64{0, ^uint64(0), 1, 1 << 63}[r.IntN(4)]
		}
		binary.LittleEndian.PutUint64(e[8*i:], v)
	}
	return e
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(1)
		for i := 0; i < 800; i++ {
			// The Go fallback only looks at bit 0; both assemblies accept any nonzero n.
			n := []uint{0, 1, 0, 2, 0, 1 << 32, 0, 1 << 63, 0, ^uint(0)}[i%10]
			x, y := golden.New[Elt](i), golden.New[Elt](i/2)
			*x, *y = portRandom(r, i%3 == 0), portRandom(r, i%3 == 1)
			wantX, wantY := refCswap(*x, *y, n)
			c := rec.Case(im.Name, fmt.Sprint("i", i/40), x, y, n)
			im.Fn(x, y, n)
			if *x != wantX || *y != wantY {
				t.Fatalf("%s n=%#x: got %x, %x want %x, %x", im.Name, n, *x, *y, wantX, wantY)
			}
			c.Out(x, y)
			if im.Fn(x, x, n); *x != wantX {
				t.Fatalf("%s n=%#x: x == y changes the value", im.Name, n)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &y, uint(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 112, func(N int) {
		for i := 0; i < N; i++ {
			portCswap(&x, &y, uint(i&1))
		}
	})
}
