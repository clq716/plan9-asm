//go:build arm64 || plan9_record

package fp25519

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
		refMul(refLoad(&in.x), refLoad(&in.x))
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
	// The last fold needs x^2 to be a small number above 37 modulo 2p.
	for i := 0; i < 100; i++ {
		add(portInput{fmt.Sprint("fold", i/20), portLift(r, portSmall(r, 7, 14))})
	}
	for i := 0; i < 100; i++ {
		n := big.NewInt(38 + r.Int64N(160))
		if big.Jacobi(n, portPrime) == 1 {
			add(portInput{fmt.Sprint("root", i/20), portLift(r, n.ModSqrt(n, portPrime))})
		}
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
			refStore(&want, refMul(refLoad(x), refLoad(x)))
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
			portSqr(&x, &x)
		}
	})
}
