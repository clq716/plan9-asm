//go:build arm64 || plan9_record

// Origin: refFn from cloudflare/circl, ecc/fourq/fp_generic.go (BSD-3-Clause).

package fourq

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a *Fp)

// refFn is fpHlfGeneric of circl for operands below 2^127.
func refFn(c, a *Fp) {
	a0, a1 := portGet(a)
	binary.LittleEndian.PutUint64(c[:8], a1<<63|a0>>1)
	binary.LittleEndian.PutUint64(c[8:], (a0&1)<<62|a1>>1)
}

func portCases(f func(group string, a Fp)) {
	r := golden.NewRand(127)
	for i := 0; i < 3000; i++ {
		a := portRandom(r, i%3 != 0)
		if i%5 == 4 {
			a = portNear(r)
		}
		f(fmt.Sprint("random", i/100), a)
	}
	// amd64 ignores bit 127.
	for i := 0; i < 400; i++ {
		a := portRandom(r, i%2 == 0)
		a[15] |= 0x80
		f(fmt.Sprint("bit127_", i/40), a)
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
			masked := va
			masked[15] &= 0x7f
			refFn(&ref, &masked)
			d := rec.Case(im.Name, group, a)
			im.Fn(c, a)
			if *c != ref {
				t.Fatalf("%s: a=%x: got %x want %x", im.Name, va, *c, ref)
			}
			d.Out(c)
			want, got := portBig(&masked), portBig(c)
			got.Lsh(got, 1)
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
