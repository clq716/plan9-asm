//go:build arm64 || plan9_record

package elliptic

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(res, in1, in2 []uint64)

// portUpstream is the arm64 assembly of an old Go release (arm64 only).
var portUpstream portFn

func portCases(f func(group string, x, y [4]uint64)) {
	r := golden.NewRand(256)
	for i := 0; i < 1600; i++ {
		f(fmt.Sprint("reduced", i/100), portReduced(r, i%4), portReduced(r, i/4%4))
		f(fmt.Sprint("any", i/100), portRandom(r, i%4), portRandom(r, i/4%4))
	}
	// Results with special words, so that the last subtraction borrows through
	// every word: solve x*y/2^256 = z for x.
	for i := 0; i < 1200; i++ {
		y, z := portReduced(r, 0), portReduced(r, 1+i%3)
		inv := new(big.Int).ModInverse(portBig(y[:]), portP)
		inv.Mul(inv, portBig(z[:])).Mul(inv, portR).Mod(inv, portP)
		f(fmt.Sprint("result", i/100), portWords(inv), y)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, vx, vy [4]uint64) {
			k++
			x, y, z := golden.New[[4]uint64](k), golden.New[[4]uint64](k+1), golden.New[[4]uint64](k)
			*x, *y = vx, vy
			want := refMontMul(vx[:], vy[:])
			c := rec.Case(im.Name, group, x, y)
			im.Fn(z[:], x[:], y[:])
			c.Out(z)
			var plain [4]uint64
			portMul(plain[:], vx[:], vy[:])
			if *z != want || plain != want {
				t.Fatalf("%s: x=%#x y=%#x: got %#x want %#x", im.Name, vx, vy, *z, want)
			}
			a, b := vx, vy
			im.Fn(a[:], a[:], vy[:]) // res aliases in1
			im.Fn(b[:], vx[:], b[:]) // res aliases in2
			if a != want || b != want {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func portMul(z, x, y []uint64) {
	x0, x1, x2, x3 := x[0], x[1], x[2], x[3]
	y0, y1, y2, y3 := y[0], y[1], y[2], y[3]

	h0, p0 := bits.Mul64(x0, y0)
	h1, l1 := bits.Mul64(x1, y0)
	h2, l2 := bits.Mul64(x2, y0)
	h3, l3 := bits.Mul64(x3, y0)
	p1, c := bits.Add64(l1, h0, 0)
	p2, c := bits.Add64(l2, h1, c)
	p3, c := bits.Add64(l3, h2, c)
	p4 := h3 + c

	h0, l0 := bits.Mul64(x0, y1)
	h1, l1 = bits.Mul64(x1, y1)
	h2, l2 = bits.Mul64(x2, y1)
	h3, l3 = bits.Mul64(x3, y1)
	p1, c = bits.Add64(p1, l0, 0)
	p2, c = bits.Add64(p2, l1, c)
	p3, c = bits.Add64(p3, l2, c)
	p4, c = bits.Add64(p4, l3, c)
	p5 := h3 + c
	p2, c = bits.Add64(p2, h0, 0)
	p3, c = bits.Add64(p3, h1, c)
	p4, c = bits.Add64(p4, h2, c)
	p5 += c

	h0, l0 = bits.Mul64(x0, y2)
	h1, l1 = bits.Mul64(x1, y2)
	h2, l2 = bits.Mul64(x2, y2)
	h3, l3 = bits.Mul64(x3, y2)
	p2, c = bits.Add64(p2, l0, 0)
	p3, c = bits.Add64(p3, l1, c)
	p4, c = bits.Add64(p4, l2, c)
	p5, c = bits.Add64(p5, l3, c)
	p6 := h3 + c
	p3, c = bits.Add64(p3, h0, 0)
	p4, c = bits.Add64(p4, h1, c)
	p5, c = bits.Add64(p5, h2, c)
	p6 += c

	h0, l0 = bits.Mul64(x0, y3)
	h1, l1 = bits.Mul64(x1, y3)
	h2, l2 = bits.Mul64(x2, y3)
	h3, l3 = bits.Mul64(x3, y3)
	p3, c = bits.Add64(p3, l0, 0)
	p4, c = bits.Add64(p4, l1, c)
	p5, c = bits.Add64(p5, l2, c)
	p6, c = bits.Add64(p6, l3, c)
	p7 := h3 + c
	p4, c = bits.Add64(p4, h0, 0)
	p5, c = bits.Add64(p5, h1, c)
	p6, c = bits.Add64(p6, h2, c)
	p7 += c

	portMontRed(z, p0, p1, p2, p3, p4, p5, p6, p7)
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var x, y, z [8][4]uint64
	for i := range x {
		x[i], y[i] = portReduced(r, 0), portReduced(r, 0)
	}
	run := func(fn portFn) (chained, independent func(N int)) {
		return func(N int) {
				for i := 0; i < N; i++ {
					fn(x[0][:], x[0][:], y[0][:])
				}
			}, func(N int) {
				for i := 0; i < N; i++ {
					j := i & 7
					fn(z[j][:], x[j][:], y[j][:])
				}
			}
	}
	for _, label := range []string{"chained", "independent"} {
		pick := func(fn portFn, N int) {
			c, i := run(fn)
			if label == "chained" {
				c(N)
			} else {
				i(N)
			}
		}
		golden.Bench(b, impls, label, 32, pick)
		golden.Ref(b, "go", label, 32, func(N int) { pick(portMul, N) })
		if portUpstream != nil {
			golden.Ref(b, "asm:go1.16", label, 32, func(N int) { pick(portUpstream, N) })
		}
	}
}
