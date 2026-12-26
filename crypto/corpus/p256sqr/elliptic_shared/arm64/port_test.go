//go:build arm64 || plan9_record

package elliptic

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(res, in []uint64)

// portUpstream is the arm64 assembly of an old Go release (arm64 only).
var portUpstream portFn

func portCases(f func(group string, x [4]uint64)) {
	r := golden.NewRand(256)
	for i := 0; i < 2000; i++ {
		f(fmt.Sprint("reduced", i/100), portReduced(r, i%4))
		f(fmt.Sprint("any", i/100), portRandom(r, i%4))
	}
	// Results with special words, so that the last subtraction borrows through
	// every word: solve x*x/2^256 = z for x, half of all z have a solution.
	for i := 0; i < 500; {
		z := portReduced(r, 1+i%3)
		v := new(big.Int).Mul(portBig(z[:]), portR)
		if v.ModSqrt(v.Mod(v, portP), portP) == nil {
			continue
		}
		f(fmt.Sprint("result", i/100), portWords(v))
		i++
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, vx [4]uint64) {
			k++
			x, z := golden.New[[4]uint64](k), golden.New[[4]uint64](k/2)
			*x = vx
			want := refMontMul(vx[:], vx[:])
			c := rec.Case(im.Name, group, x)
			im.Fn(z[:], x[:])
			c.Out(z)
			var plain [4]uint64
			portSqr(plain[:], vx[:])
			if *z != want || plain != want {
				t.Fatalf("%s: x=%#x: got %#x want %#x", im.Name, vx, *z, want)
			}
			a := vx
			im.Fn(a[:], a[:]) // res aliases in
			if a != want {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func portSqr(z, x []uint64) {
	x0, x1, x2, x3 := x[0], x[1], x[2], x[3]
	h01, p1 := bits.Mul64(x0, x1)
	h02, l02 := bits.Mul64(x0, x2)
	h03, l03 := bits.Mul64(x0, x3)
	h12, l12 := bits.Mul64(x1, x2)
	h13, l13 := bits.Mul64(x1, x3)
	h23, l23 := bits.Mul64(x2, x3)
	p2, c := bits.Add64(h01, l02, 0)
	p3, c := bits.Add64(h02, l03, c)
	p4, c := bits.Add64(h03, l13, c)
	p5, c := bits.Add64(h13, l23, c)
	p6 := h23 + c
	p3, c = bits.Add64(p3, l12, 0)
	p4, c = bits.Add64(p4, h12, c)
	p5, c = bits.Add64(p5, 0, c)
	p6 += c
	p7 := p6 >> 63
	p6 = p6<<1 | p5>>63
	p5 = p5<<1 | p4>>63
	p4 = p4<<1 | p3>>63
	p3 = p3<<1 | p2>>63
	p2 = p2<<1 | p1>>63
	p1 <<= 1
	h00, p0 := bits.Mul64(x0, x0)
	h11, l11 := bits.Mul64(x1, x1)
	h22, l22 := bits.Mul64(x2, x2)
	h33, l33 := bits.Mul64(x3, x3)
	p1, c = bits.Add64(p1, h00, 0)
	p2, c = bits.Add64(p2, l11, c)
	p3, c = bits.Add64(p3, h11, c)
	p4, c = bits.Add64(p4, l22, c)
	p5, c = bits.Add64(p5, h22, c)
	p6, c = bits.Add64(p6, l33, c)
	p7 += h33 + c
	portMontRed(z, p0, p1, p2, p3, p4, p5, p6, p7)
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var x, z [8][4]uint64
	for i := range x {
		x[i] = portReduced(r, 0)
	}
	for _, label := range []string{"chained", "independent"} {
		run := func(fn portFn, N int) {
			if label == "chained" {
				for i := 0; i < N; i++ {
					fn(x[0][:], x[0][:])
				}
				return
			}
			for i := 0; i < N; i++ {
				j := i & 7
				fn(z[j][:], x[j][:])
			}
		}
		golden.Bench(b, impls, label, 32, run)
		golden.Ref(b, "go", label, 32, func(N int) { run(portSqr, N) })
		if portUpstream != nil {
			golden.Ref(b, "asm:go1.16", label, 32, func(N int) { run(portUpstream, N) })
		}
	}
}
