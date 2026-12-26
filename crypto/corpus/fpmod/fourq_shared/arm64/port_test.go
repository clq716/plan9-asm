//go:build arm64 || plan9_record

package fourq

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c *Fp)

var portModulus = portElt(^uint64(0), portMask)

func refFn(c *Fp) { portSub(c, c, &portModulus) }

func portCases(f func(group string, a Fp)) {
	r := golden.NewRand(127)
	for i := 0; i < 3000; i++ {
		a := portRandom(r, i%3 != 0)
		if i%5 == 4 {
			a = portNear(r)
		}
		f(fmt.Sprint("random", i/100), a)
	}
	// Values above p, except 2^128-1, for which amd64 returns 1.
	for i := 0; i < 400; i++ {
		a := portRandom(r, i%2 == 0)
		if a[15] |= 0x80; i%8 == 0 {
			a = portElt(^uint64(1+r.IntN(4)), ^uint64(0))
		}
		if lo, hi := portGet(&a); lo&hi != ^uint64(0) {
			f(fmt.Sprint("above", i/40), a)
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va Fp) {
			k++
			c := golden.New[Fp](k)
			*c = va
			ref := va
			refFn(&ref)
			d := rec.Case(im.Name, group, c)
			im.Fn(c)
			if *c != ref {
				t.Fatalf("%s: c=%x: got %x want %x", im.Name, va, *c, ref)
			}
			d.Out(c)
			want, got := portBig(&va), portBig(c)
			if want.Sub(want, got).Mod(want, portP).Sign() != 0 || c[15] > 0x7f {
				t.Fatalf("%s: c=%x: %x is wrong mod p", im.Name, va, *c)
			}
		})
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := portRandom(r, false)
	golden.Bench(b, impls, "chained", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x)
		}
	})
	golden.Ref(b, "go", "chained", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&x)
		}
	})
	var out [16]Fp
	golden.Bench(b, impls, "independent", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15])
		}
	})
	golden.Ref(b, "go", "independent", 16, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&out[i&15])
		}
	})
}
