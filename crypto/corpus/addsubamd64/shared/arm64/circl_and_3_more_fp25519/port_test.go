//go:build arm64 || plan9_record

package fp25519

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, y *Elt)

type portInput struct {
	group string
	x, y  Elt
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(25519)
	rare := 0
	add := func(in portInput) {
		refReset()
		refAdd(refLoad(&in.x), refLoad(&in.y))
		refSub(refLoad(&in.x), refLoad(&in.y))
		for _, hit := range refRare {
			if hit {
				rare++
			}
		}
		list = append(list, in)
	}
	for i := 0; i < 1800; i++ {
		x, y := portRandom(r, i%3 == 1), portRandom(r, i%2 == 1)
		if i%6 == 0 {
			x, y = portNear(r), portNear(r)
		}
		add(portInput{fmt.Sprint("n", i/50), x, y})
	}
	if rare < 20 {
		t.Errorf("only %d inputs fold the last carry back", rare)
	}
	return list
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	inputs := portInputs(t)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for k, in := range inputs {
			x, y := golden.New[Elt](k), golden.New[Elt](k+1)
			*x, *y = in.x, in.y
			var sum, dif Elt
			refStore(&sum, refAdd(refLoad(x), refLoad(y)))
			refStore(&dif, refSub(refLoad(x), refLoad(y)))
			c := rec.Case(im.Name, in.group, x, y)
			im.Fn(x, y)
			if *x != sum || *y != dif {
				t.Fatalf("%s x=%x y=%x: got %x, %x want %x, %x", im.Name, in.x, in.y, *x, *y, sum, dif)
			}
			c.Out(x, y)
			a := in.x
			im.Fn(&a, &a) // the difference is written last
			if a != (Elt{}) {
				t.Fatalf("%s: x == y leaves %x", im.Name, a)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 64, func(N int) {
		for i := 0; i < N; i++ {
			portAddsub(&x, &y)
		}
	})
}
