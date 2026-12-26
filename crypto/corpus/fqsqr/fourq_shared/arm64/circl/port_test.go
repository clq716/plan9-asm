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

type portFn = func(c, a *Fq)

// refFn is fqSqrGeneric of circl.
func refFn(c, a *Fq) {
	var aa0, a01, aa1 Fp
	portMul(&aa0, &a[0], &a[0])
	portMul(&a01, &a[0], &a[1])
	portMul(&aa1, &a[1], &a[1])
	portSub(&c[0], &aa0, &aa1)
	portAdd(&c[1], &a01, &a01)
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

func portCases(f func(group string, a Fq)) {
	r := golden.NewRand(127)
	for i := 0; i < 2000; i++ {
		var a Fq
		for j := range a {
			a[j] = portRandom(r, r.IntN(3) != 0)
			if r.IntN(6) == 0 {
				a[j] = portNear(r)
			}
		}
		f(fmt.Sprint("random", i/100), a)
	}
	// Equal low limbs: the borrow of a0-a1 runs through the difference.
	for i := 0; i < 400; i++ {
		a := Fq{portRandom(r, false), portRandom(r, false)}
		copy(a[1][:8], a[0][:8])
		if i%8 == 0 {
			a[1] = a[0]
		}
		f(fmt.Sprint("equal", i/40), a)
	}
	// Choose c0 = (a0+a1)*(a0-a1) or c1 = 2*a0*a1.
	half := new(big.Int).Rsh(new(big.Int).Add(portP, big.NewInt(1)), 1)
	for i := 0; i < 800; i++ {
		var a Fq
		t, u := portTarget(r), portRandom(r, false)
		w := portOver(portBig(&t), &u)
		v := portBig(&w)
		if i%2 == 0 { // u = a0+a1, v = a0-a1
			a[0] = portFromBig(new(big.Int).Mul(half, new(big.Int).Add(portBig(&u), v)))
			a[1] = portFromBig(new(big.Int).Mul(half, new(big.Int).Sub(portBig(&u), v)))
		} else {
			a[0], a[1] = u, portFromBig(v.Mul(v, half))
		}
		f(fmt.Sprint("fold", i/40), a)
	}
}

func portCanon2(c *Fq) Fq { return Fq{portCanon(c[0]), portCanon(c[1])} }

// TestPort records two sets of results. "port" compares every implementation, with
// p replaced by 0 because the amd64 paths choose different encodings of zero.
// "bmi2" compares the exact bytes with the BMI2 path alone.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	raw := golden.Open(t, "bmi2")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, va Fq) {
			k++
			a, c := golden.New[Fq](k), golden.New[Fq](k)
			*a = va
			var ref Fq
			refFn(&ref, a)
			ref = portCanon2(&ref)
			d := rec.Case(im.Name, group, a)
			var e *golden.Case
			if im.Name != "legacy" {
				e = raw.Case(im.Name, group, a)
			}
			im.Fn(c, a)
			got := portCanon2(c)
			if got != ref {
				t.Fatalf("%s: a=%x: got %x want %x", im.Name, va, *c, ref)
			}
			d.Out(&got)
			if e != nil {
				e.Out(c)
			}
			mul := func(x, y *Fp) *big.Int { return new(big.Int).Mul(portBig(x), portBig(y)) }
			c0 := new(big.Int).Sub(mul(&a[0], &a[0]), mul(&a[1], &a[1]))
			c1 := new(big.Int).Add(mul(&a[0], &a[1]), mul(&a[1], &a[0]))
			if (Fq{portFromBig(c0), portFromBig(c1)}) != ref || c[0][15] > 0x7f || c[1][15] > 0x7f {
				t.Fatalf("%s: a=%x: %x is wrong mod p or above p", im.Name, va, *c)
			}
			x := va
			if im.Fn(&x, &x); x != *c { // c aliases a
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := Fq{portRandom(r, false), portRandom(r, false)}
	var out [16]Fq
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x)
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&x, &x)
		}
	})
	golden.Bench(b, impls, "independent", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15], &x)
		}
	})
	golden.Ref(b, "go", "independent", 32, func(N int) {
		for i := 0; i < N; i++ {
			refFn(&out[i&15], &x)
		}
	})
}
