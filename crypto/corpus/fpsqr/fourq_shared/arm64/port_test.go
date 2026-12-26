//go:build arm64 || plan9_record

package fourq

import (
	"fmt"
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a *Fp)

func refFn(c, a *Fp) { portMul(c, a, a) }

func portCases(f func(group string, a Fp)) {
	r := golden.NewRand(127)
	for i := 0; i < 3000; i++ {
		a := portRandom(r, i%3 != 0)
		if i%5 == 4 {
			a = portNear(r)
		}
		f(fmt.Sprint("random", i/100), a)
	}
	// Squares whose low limb is 0 or -1 after the reduction: the carry of the
	// last fold runs through the low limb. Random operands never get there.
	for i := 0; i < 400; {
		t := portElt(uint64(i%4)-2, r.Uint64()&portMask)
		if root := new(big.Int).ModSqrt(portBig(&t), portP); root != nil {
			if r.IntN(2) == 0 {
				root.Sub(portP, root)
			}
			f(fmt.Sprint("fold", i/40), portFromBig(root))
			i++
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va Fp) {
			k++
			a, c := golden.New[Fp](k), golden.New[Fp](k)
			*a = va
			var ref Fp
			refFn(&ref, a)
			d := rec.Case(im.Name, group, a)
			im.Fn(c, a)
			if *c != ref {
				t.Fatalf("%s: a=%x: got %x want %x", im.Name, va, *c, ref)
			}
			d.Out(c)
			want, got := new(big.Int).Mul(portBig(a), portBig(a)), portBig(c)
			if want.Sub(want, got).Mod(want, portP).Sign() != 0 || c[15] > 0x7f {
				t.Fatalf("%s: a=%x: %x is wrong mod p", im.Name, va, *c)
			}
			x := va
			if im.Fn(&x, &x); x != ref { // c aliases a
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := portRandom(r, false)
	golden.Bench(b, impls, "chained", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x)
		}
	})
	golden.Ref(b, "go", "chained", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&x, &x)
		}
	})
	var out [16]Fp
	golden.Bench(b, impls, "independent", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15], &x)
		}
	})
	golden.Ref(b, "go", "independent", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&out[i&15], &x)
		}
	})
}
