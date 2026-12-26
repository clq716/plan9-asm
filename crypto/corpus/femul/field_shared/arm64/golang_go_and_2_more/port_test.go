//go:build arm64 || plan9_record

package field

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(out, a, b *Element)

func portOf(x [5]uint64) Element  { return Element{x[0], x[1], x[2], x[3], x[4]} }
func portTo(e *Element) [5]uint64 { return [5]uint64{e.l0, e.l1, e.l2, e.l3, e.l4} }

// refProduct returns the five 128-bit columns of x*y with 2^255 = 19 applied.
func refProduct(x, y *[5]uint64) (r [5][2]uint64) {
	for i := range x {
		for j := range y {
			k, m := i+j, uint64(1)
			if k >= 5 {
				k, m = k-5, 19
			}
			hi, lo := bits.Mul64(x[i]*m, y[j])
			var c uint64
			r[k][0], c = bits.Add64(r[k][0], lo, 0)
			r[k][1], _ = bits.Add64(r[k][1], hi, c)
		}
	}
	return r
}

const refMask = 1<<51 - 1

// refReduce is the simultaneous carry: every column gives its bits above 51 to
// the next one, all at once and twice; the top wraps around with a factor of 19.
func refReduce(r [5][2]uint64) (z [5]uint64) {
	for k := range r {
		c := r[(k+4)%5]
		carry := c[1]<<13 | c[0]>>51
		if k == 0 {
			carry *= 19
		}
		z[k] = r[k][0]&refMask + carry
	}
	y := z
	for k := range z {
		carry := y[(k+4)%5] >> 51
		if k == 0 {
			carry *= 19
		}
		z[k] = y[k]&refMask + carry
	}
	return z
}

var portPrime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func portBig(x *[5]uint64) *big.Int {
	v := new(big.Int)
	for i := 4; i >= 0; i-- {
		v.Lsh(v, 51)
		v.Add(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

// Limb values around the powers of two that matter.
var portLimbs = []uint64{0, 1, 18, 19, 1<<51 - 20, 1<<51 - 19, 1<<51 - 1, 1 << 51, 1<<51 + 1, 1<<52 - 1}

// portRandom returns limbs of 51 or 52 bits, or a mixture with the special values.
func portRandom(r *rand.Rand, kind int) (e [5]uint64) {
	for i := range e {
		e[i] = r.Uint64() >> []uint{13, 12, 12}[kind%3]
		if kind >= 3 && r.IntN(4) != 0 {
			e[i] = portLimbs[r.IntN(len(portLimbs))]
		}
	}
	return e
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1600; i++ {
			va, vb := portRandom(rng, i%6), portRandom(rng, i/6%6)
			a, b := golden.New[Element](i), golden.New[Element](i+1)
			*a, *b = portOf(va), portOf(vb)
			out := golden.New[Element](i / 2)
			c := rec.Case(im.Name, fmt.Sprint("i", i/32), a, b)
			im.Fn(out, a, b)
			c.Out(out)
			got, want := portTo(out), refReduce(refProduct(&va, &vb))
			if got != want {
				t.Fatalf("%s: %x * %x: got %x want %x", im.Name, va, vb, got, want)
			}
			x, y := *a, *b
			im.Fn(&x, &x, b)
			im.Fn(&y, a, &y)
			if portTo(&x) != want || portTo(&y) != want {
				t.Fatalf("%s: out == a or out == b gives another result", im.Name)
			}
			im.Fn(&x, a, a)
			if portTo(&x) != refReduce(refProduct(&va, &va)) {
				t.Fatalf("%s: a == b gives another result", im.Name)
			}
		}
	})
}

// The reference agrees with exact arithmetic modulo 2^255-19, and limb by limb with the Go library.
func TestPortReference(t *testing.T) {
	if testing.Short() {
		t.Skip("checks the reference itself")
	}
	rng := golden.NewRand(2)
	for i := 0; i < 2000; i++ {
		va, vb := portRandom(rng, i%6), portRandom(rng, i/6%6)
		z := refReduce(refProduct(&va, &vb))
		want := new(big.Int).Mul(portBig(&va), portBig(&vb))
		if want.Sub(want, portBig(&z)).Mod(want, portPrime).Sign() != 0 {
			t.Fatalf("%x * %x: %x is wrong modulo p", va, vb, z)
		}
		x, y, gen := portOf(va), portOf(vb), portOf(va)
		portFeMulGeneric(&gen, &x, &y)
		if g := portTo(&gen); g != z {
			t.Fatalf("%x * %x: the reference gives %x, the Go library %x", va, vb, z, g)
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y, z := portOf(portRandom(rng, 0)), portOf(portRandom(rng, 0)), portOf(portRandom(rng, 0))
	golden.Bench(b, impls, "independent", 40, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	golden.Bench(b, impls, "chained", 40, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "independent", 40, func(N int) {
		for i := 0; i < N; i++ {
			portFeMulGeneric(&z, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 40, func(N int) {
		for i := 0; i < N; i++ {
			portFeMulGeneric(&x, &x, &y)
		}
	})
}
