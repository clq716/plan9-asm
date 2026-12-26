//go:build arm64 || plan9_record

// Origin: refFn from cloudflare/circl, ecc/fourq/fq_generic.go (BSD-3-Clause).

package fourq

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a, b *Fq)

// refFn is fqMulGeneric of circl.
func refFn(c, a, b *Fq) {
	var a0b0, a0b1, a1b0, a1b1 Fp
	portMul(&a0b0, &a[0], &b[0])
	portMul(&a0b1, &a[0], &b[1])
	portMul(&a1b0, &a[1], &b[0])
	portMul(&a1b1, &a[1], &b[1])
	portSub(&c[0], &a0b0, &a1b1)
	portAdd(&c[1], &a0b1, &a1b0)
}

// portTarget returns results that send a carry or borrow through a whole limb in
// the last step, or that are zero. Random operands never get there.
func portTarget(r *rand.Rand) Fp {
	switch r.IntN(4) {
	case 0:
		return portNear(r)
	case 1:
		return portRandom(r, false)
	}
	return portElt(uint64(r.IntN(4))-2, r.Uint64()&portMask)
}

func portCases(f func(group string, a, b Fq)) {
	r := golden.NewRand(127)
	for i := 0; i < 2000; i++ {
		var a, b Fq
		for j := range a {
			a[j], b[j] = portRandom(r, r.IntN(3) != 0), portRandom(r, r.IntN(2) == 0)
			if r.IntN(6) == 0 {
				a[j] = portNear(r)
			}
			if r.IntN(6) == 0 {
				b[j] = portNear(r)
			}
		}
		f(fmt.Sprint("random", i/100), a, b)
	}
	// a0*b0 = a1*b1 without any reduction.
	for i := 0; i < 80; i++ {
		x, y := portRandom(r, i%4 == 0), portRandom(r, false)
		a, b := Fq{x, y}, Fq{y, x}
		if i%2 == 0 {
			a, b = Fq{x, x}, Fq{y, y}
		}
		f(fmt.Sprint("equal", i/40), a, b)
	}
	// Choose the result c and solve for b = c*conj(a)/norm(a).
	for i := 0; i < 800; i++ {
		a := Fq{portRandom(r, false), portRandom(r, false)}
		c0, c1 := portTarget(r), portTarget(r)
		x, y, u, v := portBig(&a[0]), portBig(&a[1]), portBig(&c0), portBig(&c1)
		mul := func(p, q *big.Int) *big.Int { return new(big.Int).Mul(p, q) }
		norm := portFromBig(new(big.Int).Add(mul(x, x), mul(y, y)))
		b := Fq{portOver(new(big.Int).Add(mul(u, x), mul(v, y)), &norm), portOver(new(big.Int).Sub(mul(v, x), mul(u, y)), &norm)}
		f(fmt.Sprint("fold", i/40), a, b)
	}
}

func portCanon2(c *Fq) Fq { return Fq{portCanon(c[0]), portCanon(c[1])} }

// TestPort records two sets of results. "port" compares every implementation, with
// p replaced by 0 because the amd64 paths choose different encodings of zero.
// "bmi2" compares the exact bytes of c1 with the BMI2 path alone.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	raw := golden.Open(t, "bmi2")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va, vb Fq) {
			k++
			a, b, c := golden.New[Fq](k), golden.New[Fq](k+1), golden.New[Fq](k)
			*a, *b = va, vb
			var ref Fq
			refFn(&ref, a, b)
			ref = portCanon2(&ref)
			d := rec.Case(im.Name, group, a, b)
			var e *golden.Case
			if im.Name != "legacy" {
				e = raw.Case(im.Name, group, a, b)
			}
			im.Fn(c, a, b)
			got := portCanon2(c)
			if got != ref {
				t.Fatalf("%s: a=%x b=%x: got %x want %x", im.Name, va, vb, *c, ref)
			}
			d.Out(&got)
			if e != nil {
				e.Out(&got[0], &c[1])
			}
			if im.Name == "scalar" && c[0] != got[0] { // the port never returns p for c0
				t.Fatalf("a=%x b=%x: c0 = p", va, vb)
			}
			mul := func(x, y *Fp) *big.Int { return new(big.Int).Mul(portBig(x), portBig(y)) }
			c0 := new(big.Int).Sub(mul(&a[0], &b[0]), mul(&a[1], &b[1]))
			c1 := new(big.Int).Add(mul(&a[0], &b[1]), mul(&a[1], &b[0]))
			if (Fq{portFromBig(c0), portFromBig(c1)}) != ref || c[0][15] > 0x7f || c[1][15] > 0x7f {
				t.Fatalf("%s: a=%x b=%x: %x is wrong mod p or above p", im.Name, va, vb, *c)
			}
			x, y := va, vb
			im.Fn(&x, &x, b) // c aliases a
			im.Fn(&y, a, &y) // c aliases b
			if x != *c || y != *c {
				t.Fatalf("%s: aliased operands give another result", im.Name)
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
