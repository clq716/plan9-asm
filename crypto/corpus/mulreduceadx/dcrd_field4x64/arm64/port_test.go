//go:build arm64 || plan9_record

package field4x64

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(r *[4]uint64, a, b *[4]uint64)

func portCases(f func(group string, x, y [4]uint64)) {
	r := golden.NewRand(256)
	for i := 0; i < 3200; i++ {
		f(fmt.Sprint("any", i/100), portRandom(r, i%4), portRandom(r, i/4%4))
	}
	for i := 0; i < 1200; i++ { // choose the product z, solve x*y = z for x
		y, z := portRandom(r, 0), portResult(r, i%3)
		x := new(big.Int).ModInverse(portBig(y), portP)
		x.Mul(x, z).Mod(x, portP)
		f(fmt.Sprint("result", i/100), portWords(x), y)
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
			want := refMul(vx, vy)
			c := rec.Case(im.Name, group, x, y)
			im.Fn(z, x, y)
			c.Out(z)
			var plain [4]uint64
			portMul(&plain, &vx, &vy)
			if *z != want || plain != want {
				t.Fatalf("%s: x=%#x y=%#x: got %#x want %#x", im.Name, vx, vy, *z, want)
			}
			a, b := vx, vy
			im.Fn(&a, &a, &vy) // r aliases a
			im.Fn(&b, &vx, &b) // r aliases b
			if a != want || b != want {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		})
	})
}

func portMul(z, x, y *[4]uint64) {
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

	portReduce(z, p0, p1, p2, p3, p4, p5, p6, p7)
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var x, y, z [8][4]uint64
	for i := range x {
		x[i], y[i] = portRandom(r, 0), portRandom(r, 0)
	}
	for _, label := range []string{"chained", "independent"} {
		run := func(fn portFn, N int) {
			if label == "chained" {
				for i := 0; i < N; i++ {
					fn(&x[0], &x[0], &y[0])
				}
				return
			}
			for i := 0; i < N; i++ {
				j := i & 7
				fn(&z[j], &x[j], &y[j])
			}
		}
		golden.Bench(b, impls, label, 32, run)
		golden.Ref(b, "go", label, 32, func(N int) { run(portMul, N) })
	}
}
