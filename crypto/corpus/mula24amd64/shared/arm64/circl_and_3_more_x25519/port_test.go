//go:build arm64 || plan9_record

package x25519

import (
	"fmt"
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z, x *Elt)

type portInput struct {
	group string
	x     Elt
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(25519)
	rare := 0
	add := func(in portInput) {
		refReset()
		refMulA24(refLoad(&in.x))
		for _, hit := range refRare {
			if hit {
				rare++
			}
		}
		list = append(list, in)
	}
	for i := 0; i < 2000; i++ {
		x := portRandom(r, i%3 != 0)
		if i%16 == 0 {
			x = portNear(r)
		}
		add(portInput{fmt.Sprint("n", i/50), x})
	}
	// Products just below a multiple of 2^256 need the last fold, products
	// just above one carry into the top limb.
	for i := 0; i < 300; i++ {
		v := big.NewInt(1 + r.Int64N(121666))
		v.Lsh(v, 256)
		v.Div(v, big.NewInt(121666))
		add(portInput{fmt.Sprint("fold", i/30), portElt(v.Sub(v, big.NewInt(r.Int64N(6)-3)))})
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
			x, z := golden.New[Elt](k), golden.New[Elt](k+1)
			*x = in.x
			var want Elt
			refStore(&want, refMulA24(refLoad(x)))
			c := rec.Case(im.Name, in.group, x)
			im.Fn(z, x)
			if *z != want {
				t.Fatalf("%s x=%x: got %x want %x", im.Name, *x, *z, want)
			}
			c.Out(z)
			a := *x
			if im.Fn(&a, &a); a != want {
				t.Fatalf("%s: z == x gives another result", im.Name)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := portRandom(r, false)
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x)
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			portMulA24(&x, &x)
		}
	})
}
