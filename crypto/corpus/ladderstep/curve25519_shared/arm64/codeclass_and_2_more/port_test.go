//go:build arm64 || plan9_record

package curve25519

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(inout *[5][5]uint64)

// The reference: the field operations of SUPERCOP's ladderstep written from
// their definition, on five 51-bit limbs.

type refFe = [5]uint64

const refMask = 1<<51 - 1

// refMul is a*b: exact 128-bit columns with 2^255 = 19, then bits 51 and up of
// every column move to the next limb at once, then one carry runs from limb 0
// to limb 4 and the last one is added to limb 0 times 19.
func refMul(x, y refFe) (z refFe) {
	var r [5][2]uint64
	for i := range x {
		for j := range y {
			k, m := i+j, uint64(1)
			if k >= 5 {
				k, m = k-5, 19
			}
			hi, lo := bits.Mul64(x[i]*m, y[j])
			var c uint64
			r[k][0], c = bits.Add64(r[k][0], lo, 0)
			r[k][1] += hi + c
		}
	}
	for k := range r {
		c := r[(k+4)%5]
		carry := c[1]<<13 | c[0]>>51
		if k == 0 {
			carry *= 19
		}
		z[k] = r[k][0]&refMask + carry
	}
	carry := uint64(0)
	for k := range z {
		z[k] += carry
		carry = z[k] >> 51
		z[k] &= refMask
	}
	z[0] += carry * 19
	return z
}

func refAdd(x, y refFe) (z refFe) {
	for i := range x {
		z[i] = x[i] + y[i]
	}
	return z
}

// refSub is x + 2p - y without carries.
func refSub(x, y refFe) (z refFe) {
	for i := range x {
		z[i] = x[i] + 2*refMask - y[i]
	}
	z[0] -= 36
	return z
}

// refMul121666 is 121666*x + y: the low 51 bits of each product stay, the rest
// goes to the next limb (times 19 from limb 4 to limb 0).
func refMul121666(x, y refFe) (z refFe) {
	for i := range x {
		hi, lo := bits.Mul64(x[i], 121666)
		k, m := (i+1)%5, uint64(1)
		if k == 0 {
			m = 19
		}
		z[i] += lo & refMask
		z[k] += (hi<<13 | lo>>51) * m
	}
	return refAdd(z, y)
}

// refLadderstep follows the operations of the amd64 code in its order.
func refLadderstep(w *[5][5]uint64) {
	x1, x2, z2, x3, z3 := w[0], w[1], w[2], w[3], w[4]
	t0, t1 := refAdd(x2, z2), refSub(x2, z2)
	t7 := refMul(t1, t1)
	t6 := refMul(t0, t0)
	t5 := refSub(t6, t7)
	t3, t4 := refAdd(x3, z3), refSub(x3, z3)
	t9 := refMul(t3, t1)
	t8 := refMul(t4, t0)
	x3, z3 = refAdd(t8, t9), refSub(t8, t9)
	x3 = refMul(x3, x3)
	z3 = refMul(z3, z3)
	z3 = refMul(z3, x1)
	x2 = refMul(t6, t7)
	z2 = refMul121666(t5, t7)
	z2 = refMul(z2, t5)
	w[1], w[2], w[3], w[4] = x2, z2, x3, z3
}

// The same step on numbers modulo p, from the formulas of RFC 7748.
var portPrime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func portBig(x refFe) *big.Int {
	v := new(big.Int)
	for i := 4; i >= 0; i-- {
		v.Lsh(v, 51)
		v.Add(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

func portRFC(w *[5][5]uint64) [5]*big.Int {
	m := func(v *big.Int) *big.Int { return v.Mod(v, portPrime) }
	mul := func(x, y *big.Int) *big.Int { return m(new(big.Int).Mul(x, y)) }
	add := func(x, y *big.Int) *big.Int { return m(new(big.Int).Add(x, y)) }
	sub := func(x, y *big.Int) *big.Int { return m(new(big.Int).Sub(x, y)) }
	x1, x2, z2, x3, z3 := portBig(w[0]), portBig(w[1]), portBig(w[2]), portBig(w[3]), portBig(w[4])
	A, B := add(x2, z2), sub(x2, z2)
	AA, BB := mul(A, A), mul(B, B)
	E := sub(AA, BB)
	C, D := add(x3, z3), sub(x3, z3)
	DA, CB := mul(D, A), mul(C, B)
	s, d := add(DA, CB), sub(DA, CB)
	return [5]*big.Int{m(x1), mul(AA, BB), mul(E, add(AA, mul(big.NewInt(121665), E))), mul(s, s), mul(x1, mul(d, d))}
}

// Limbs as the ladder produces them: below 2^51, limb 0 a little above.
var portLimbs = []uint64{0, 1, 18, 19, 38, 1<<51 - 20, 1<<51 - 19, 1<<51 - 1, 1 << 51, 1<<51 + 1<<14}

func portElement(r *rand.Rand, kind int) (e refFe) {
	for i := range e {
		e[i] = r.Uint64() >> 13
		if kind == 1 || kind == 2 && r.IntN(2) == 0 {
			e[i] = portLimbs[r.IntN(len(portLimbs))]
			if i > 0 && e[i] > refMask {
				e[i] = refMask
			}
		}
	}
	if kind == 3 {
		e[0] += r.Uint64N(1 << 15)
	}
	return e
}

// portState returns five elements: random, special limbs, or the state after a
// few steps of a real ladder.
func portState(r *rand.Rand, i int) (w [5][5]uint64) {
	for k := range w {
		w[k] = portElement(r, (i+k)%4)
	}
	if i%5 == 4 {
		w = [5][5]uint64{w[0], {1}, {}, w[0], {1}}
		for n := r.IntN(6); n >= 0; n-- {
			refLadderstep(&w)
			if r.IntN(2) == 0 {
				w[1], w[2], w[3], w[4] = w[3], w[4], w[1], w[2]
			}
		}
	}
	return w
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1000; i++ {
			w := golden.New[[5][5]uint64](i)
			*w = portState(rng, i)
			want := *w
			refLadderstep(&want)
			c := rec.Case(im.Name, fmt.Sprint("i", i/25), w)
			im.Fn(w)
			c.Out(w)
			if *w != want {
				t.Fatalf("%s: case %d: got %x want %x", im.Name, i, *w, want)
			}
		}
	})
}

// The reference computes the step of RFC 7748 and keeps the limbs small.
func TestPortReference(t *testing.T) {
	if testing.Short() {
		t.Skip("checks the reference itself")
	}
	rng := golden.NewRand(2)
	for i := 0; i < 3000; i++ {
		w := portState(rng, i)
		want := portRFC(&w)
		refLadderstep(&w)
		for k := range w {
			if portBig(w[k]).Mod(portBig(w[k]), portPrime).Cmp(want[k]) != 0 {
				t.Fatalf("case %d: element %d is wrong", i, k)
			}
			for j, l := range w[k] {
				if l >= 1<<51+1<<15 || j > 0 && l > refMask {
					t.Fatalf("case %d: limb %d of element %d is %#x", i, j, k, l)
				}
			}
		}
	}
}

// portLadderGo is the same step built from Go's generic field code.
func portLadderGo(w *[5][5]uint64) {
	x1, x2, z2, x3, z3 := &w[0], &w[1], &w[2], &w[3], &w[4]
	var t0, t1, t3, t4, t5, t6, t7, t8, t9 [5]uint64
	t0, t1 = refAdd(*x2, *z2), refSub(*x2, *z2)
	portFeSquareGeneric(&t7, &t1)
	portFeSquareGeneric(&t6, &t0)
	t5 = refSub(t6, t7)
	t3, t4 = refAdd(*x3, *z3), refSub(*x3, *z3)
	portFeMulGeneric(&t9, &t3, &t1)
	portFeMulGeneric(&t8, &t4, &t0)
	*x3, *z3 = refAdd(t8, t9), refSub(t8, t9)
	portFeSquareGeneric(x3, x3)
	portFeSquareGeneric(z3, z3)
	portFeMulGeneric(z3, z3, x1)
	portFeMulGeneric(x2, &t6, &t7)
	*z2 = refMul121666(t5, t7)
	portFeMulGeneric(z2, z2, &t5)
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	w := portState(rng, 0)
	golden.Bench(b, impls, "step", 200, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w)
		}
	})
	golden.Ref(b, "go", "step", 200, func(N int) {
		for i := 0; i < N; i++ {
			portLadderGo(&w)
		}
	})
}
