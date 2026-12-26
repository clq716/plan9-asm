//go:build arm64 || plan9_record

package fourq

import (
	"fmt"
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a, b *Fp)

func refFn(c, a, b *Fp) { portMul(c, a, b) }

func portCases(f func(group string, a, b Fp)) {
	r := golden.NewRand(127)
	for i := 0; i < 3000; i++ {
		a, b := portRandom(r, i%3 != 0), portRandom(r, i%2 == 0)
		if i%5 == 4 {
			b = portNear(r)
		}
		if i%10 == 9 {
			a = portNear(r)
		}
		f(fmt.Sprint("random", i/100), a, b)
	}
	// Low limbs that are equal or complementary: the last fold runs through them.
	for i := 0; i < 400; i++ {
		a, b := portRandom(r, false), portRandom(r, false)
		lo, _ := portGet(&a)
		_, hi := portGet(&b)
		if i%2 == 0 {
			lo = ^lo
		}
		f(fmt.Sprint("ripple", i/40), a, portElt(lo+uint64(i/2%3)-1, hi))
	}
	// Products whose low limb is 0 or -1 after the reduction: the carry of the
	// last fold runs through the low limb. Random operands never get there.
	for i := 0; i < 400; i++ {
		a := portRandom(r, false)
		t := portElt(uint64(i%4)-2, r.Uint64()&portMask)
		f(fmt.Sprint("fold", i/40), a, portOver(portBig(&t), &a))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va, vb Fp) {
			k++
			a, b, c := golden.New[Fp](k), golden.New[Fp](k+1), golden.New[Fp](k)
			*a, *b = va, vb
			var ref Fp
			refFn(&ref, a, b)
			d := rec.Case(im.Name, group, a, b)
			im.Fn(c, a, b)
			if *c != ref {
				t.Fatalf("%s: a=%x b=%x: got %x want %x", im.Name, va, vb, *c, ref)
			}
			d.Out(c)
			want, got := new(big.Int).Mul(portBig(a), portBig(b)), portBig(c)
			if want.Sub(want, got).Mod(want, portP).Sign() != 0 || c[15] > 0x7f {
				t.Fatalf("%s: a=%x b=%x: %x is wrong mod p", im.Name, va, vb, *c)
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
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&x, &x, &y)
		}
	})
	var out [16]Fp
	golden.Bench(b, impls, "independent", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15], &x, &y)
		}
	})
	golden.Ref(b, "go", "independent", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&out[i&15], &x, &y)
		}
	})
}
