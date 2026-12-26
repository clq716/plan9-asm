//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, pke/kyber/internal/common/poly.go (BSD-3-Clause).

package common

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p, a, b *[256]int16)

// refOp is addGeneric of circl: no reduction, wraps modulo 2^16.
func refOp(p, a, b *[256]int16) {
	for i := range p {
		p[i] = a[i] + b[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 72; k++ {
			a, b := golden.Place[int16](k, 256), golden.Place[int16](k/2, 256)
			switch k % 3 {
			case 0: // most sums and differences wrap
				golden.Fill(rng, a)
				golden.Fill(rng, b)
			case 1:
				golden.FillEdge(rng, a)
				golden.FillEdge(rng, b)
			default: // coefficients of Kyber
				for i := range a {
					a[i], b[i] = int16(rng.IntN(6659)-3329), int16(rng.IntN(6659)-3329)
				}
			}
			p := golden.Place[int16](k/4, 256)
			alias := k / 8 % 4
			switch alias { // the result may replace an operand
			case 1:
				p = a
			case 2:
				p = b
			case 3:
				b = a
				p = a
			}
			var want [256]int16
			x, y, z := (*[256]int16)(a), (*[256]int16)(b), (*[256]int16)(p)
			refOp(&want, x, y)
			c := rec.Case(im.Name, fmt.Sprint("alias", alias), a, b)
			im.Fn(z, x, y)
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(p)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y, z := new([256]int16), new([256]int16), new([256]int16)
	golden.Fill(rng, x[:])
	golden.Fill(rng, y[:])
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(z, x, y)
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) {
		for i := 0; i < N; i++ {
			refOp(z, x, y)
		}
	})
}
