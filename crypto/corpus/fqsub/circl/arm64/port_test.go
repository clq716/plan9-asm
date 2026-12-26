//go:build arm64 || plan9_record

// Origin: refFn from cloudflare/circl, ecc/fourq/fq_generic.go (BSD-3-Clause).

package fourq

import (
	"fmt"
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a, b *Fq)

func refFn(c, a, b *Fq) {
	portSub(&c[0], &a[0], &b[0])
	portSub(&c[1], &a[1], &b[1])
}

func portCases(f func(group string, a, b Fq)) {
	r := golden.NewRand(127)
	for i := 0; i < 3000; i++ {
		var a, b Fq
		for j := range a {
			a[j], b[j] = portRandom(r, r.IntN(3) != 0), portRandom(r, r.IntN(2) == 0)
			if r.IntN(5) == 0 {
				b[j] = portNear(r)
			}
			if r.IntN(10) == 0 {
				a[j] = portNear(r)
			}
		}
		f(fmt.Sprint("random", i/100), a, b)
	}
	// Low limbs that are equal or complementary: the last fold runs through them.
	for i := 0; i < 400; i++ {
		var a, b Fq
		for j := range a {
			a[j], b[j] = portRandom(r, false), portRandom(r, false)
			lo, _ := portGet(&a[j])
			_, hi := portGet(&b[j])
			if r.IntN(2) == 0 {
				lo = ^lo
			}
			b[j] = portElt(lo+uint64(r.IntN(3))-1, hi)
		}
		f(fmt.Sprint("ripple", i/40), a, b)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va, vb Fq) {
			k++
			a, b, c := golden.New[Fq](k), golden.New[Fq](k+1), golden.New[Fq](k)
			*a, *b = va, vb
			var ref Fq
			refFn(&ref, a, b)
			d := rec.Case(im.Name, group, a, b)
			im.Fn(c, a, b)
			if *c != ref {
				t.Fatalf("%s: a=%x b=%x: got %x want %x", im.Name, va, vb, *c, ref)
			}
			d.Out(c)
			for j := range c {
				want, got := new(big.Int).Sub(portBig(&a[j]), portBig(&b[j])), portBig(&c[j])
				if want.Sub(want, got).Mod(want, portP).Sign() != 0 || c[j][15] > 0x7f {
					t.Fatalf("%s: a=%x b=%x: %x is wrong mod p", im.Name, va, vb, *c)
				}
			}
			x, y := va, vb
			im.Fn(&x, &x, b) // c aliases a
			im.Fn(&y, a, &y) // c aliases b
			if x != ref || y != ref {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
			x, y = va, va
			im.Fn(&x, &x, &x)
			if refFn(&y, a, a); x != y {
				t.Fatalf("%s: three equal pointers give another result", im.Name)
			}
		})
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := Fq{portRandom(r, false), portRandom(r, false)}, Fq{portRandom(r, false), portRandom(r, false)}
	var out [16]Fq
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&x, &x, &y)
		}
	})
	golden.Bench(b, impls, "independent", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15], &x, &y)
		}
	})
	golden.Ref(b, "go", "independent", 32, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&out[i&15], &x, &y)
		}
	})
}
