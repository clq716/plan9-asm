//go:build arm64 || plan9_record

package fp25519

import (
	"fmt"
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z *Elt)

func portInputs() (list []Elt) {
	r := golden.NewRand(1)
	for i := 0; i < 1500; i++ {
		list = append(list, portRandom(r, i%4 != 0))
	}
	// around the places where the quotient changes: 0, p, 2^255, 2p, 2^256
	for q := int64(0); q <= 2; q++ {
		for d := int64(-60); d <= 60; d++ {
			v := new(big.Int).Mul(portPrime, big.NewInt(q))
			if v.Add(v, big.NewInt(d)); v.Sign() >= 0 && v.BitLen() <= 256 {
				list = append(list, portElt(v))
			}
		}
	}
	// multiples of powers of two next to them let the borrow run into every limb
	for shift := uint(0); shift < 256; shift++ {
		v := new(big.Int).Lsh(big.NewInt(1), shift)
		list = append(list, portElt(v), portElt(new(big.Int).Add(v, big.NewInt(-1))))
	}
	return list
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	inputs := portInputs()
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for k, in := range inputs {
			z := golden.New[Elt](k)
			*z = in
			want := portElt(portMod(portBig(z)))
			c := rec.Case(im.Name, fmt.Sprint("k", k/50), z)
			im.Fn(z)
			if *z != want {
				t.Fatalf("%s z=%x: got %x want %x", im.Name, in, *z, want)
			}
			c.Out(z)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := portRandom(r, false)
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x)
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			portModp(&x)
		}
	})
}
