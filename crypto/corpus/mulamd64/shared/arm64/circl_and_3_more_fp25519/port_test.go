//go:build arm64 || plan9_record

package fp25519

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z, x, y *Elt)

var portPrime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func portBig(e *Elt) *big.Int {
	var b [32]byte
	for i := range b {
		b[31-i] = e[i]
	}
	return new(big.Int).SetBytes(b[:])
}

func portElt(v *big.Int) (e Elt) {
	b := v.FillBytes(make([]byte, 32))
	for i := range b {
		e[31-i] = b[i]
	}
	return e
}

// refMul is circl's mulGeneric (BSD-3-Clause) written with loops.
func refMul(z, x, y *Elt) {
	var a, b [4]uint64
	var p [8]uint64
	for i := range a {
		a[i], b[i] = binary.LittleEndian.Uint64(x[8*i:]), binary.LittleEndian.Uint64(y[8*i:])
	}
	for i := range a {
		var carry uint64
		for j := range b {
			hi, lo := bits.Mul64(a[i], b[j])
			var c uint64
			lo, c = bits.Add64(lo, p[i+j], 0)
			hi += c
			lo, c = bits.Add64(lo, carry, 0)
			p[i+j], carry = lo, hi+c
		}
		p[i+4] = carry
	}
	var carry uint64
	for i := range a {
		hi, lo := bits.Mul64(p[i+4], 38)
		var c uint64
		lo, c = bits.Add64(lo, p[i], 0)
		hi += c
		lo, c = bits.Add64(lo, carry, 0)
		p[i], carry = lo, hi+c
	}
	c := uint64(0)
	p[0], c = bits.Add64(p[0], carry*38, 0)
	p[1], c = bits.Add64(p[1], 0, c)
	p[2], c = bits.Add64(p[2], 0, c)
	p[3], c = bits.Add64(p[3], 0, c)
	p[0] += c * 38
	for i := range a {
		binary.LittleEndian.PutUint64(z[8*i:], p[i])
	}
}

// Limb values that make carries run through the whole number.
var portLimbs = []uint64{0, 1, 18, 19, 37, 38, 39, 1 << 63, 1<<63 - 1, ^uint64(0), ^uint64(0) - 18, ^uint64(0) - 37, ^uint64(0) - 38}

func portRandom(r *rand.Rand, edge bool) (e Elt) {
	for i := 0; i < 4; i++ {
		v := r.Uint64()
		if edge {
			v = portLimbs[r.IntN(len(portLimbs))]
		}
		binary.LittleEndian.PutUint64(e[8*i:], v)
	}
	return e
}

func portCases(f func(group string, x, y Elt)) {
	r := golden.NewRand(25519)
	for i := 0; i < 4000; i++ {
		f(fmt.Sprint("random", i/100), portRandom(r, i%3 != 0), portRandom(r, i%2 == 0))
	}
	// The last conditional fold needs x*y mod 2^256-38 to be a small number that
	// is at least 38. Random operands never get there, so solve for x.
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(38))
	for i := 0; i < 400; i++ {
		y := portRandom(r, false)
		t := big.NewInt(38 + r.Int64N(200))
		inv := new(big.Int).ModInverse(portBig(&y), m)
		if inv == nil {
			continue
		}
		f(fmt.Sprint("fold", i/40), portElt(inv.Mul(inv, t).Mod(inv, m)), y)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, vx, vy Elt) {
			k++
			x, y, z := golden.New[Elt](k), golden.New[Elt](k+1), golden.New[Elt](k)
			*x, *y = vx, vy
			c := rec.Case(im.Name, group, x, y)
			im.Fn(z, x, y)
			var ref, gen Elt
			refMul(&ref, x, y)
			portMul(&gen, x, y)
			want := new(big.Int).Mul(portBig(x), portBig(y))
			if got := portBig(z); *z != ref || gen != ref || got.Sub(got, want).Mod(got, portPrime).Sign() != 0 {
				t.Fatalf("%s: x=%x y=%x: got %x want %x", im.Name, *x, *y, *z, ref)
			}
			c.Out(z)
			a, b := *x, *y
			im.Fn(&a, &a, y) // z aliases x
			im.Fn(&b, x, &b) // z aliases y
			if a != ref || b != ref {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&x, &x, &y)
		}
	})
}
