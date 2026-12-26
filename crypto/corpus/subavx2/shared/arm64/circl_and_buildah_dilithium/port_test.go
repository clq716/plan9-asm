//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, sign/internal/dilithium/poly.go (BSD-3-Clause).

package dilithium

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p, a, b *[256]uint32)

const refQ = 8380417

// refOp is subGeneric of circl: no reduction, wraps modulo 2^32.
func refOp(p, a, b *[256]uint32) {
	for i := range p {
		p[i] = a[i] + (2*refQ - b[i])
	}
}

// portInputs fills a and b: random values, values below 2q as in Dilithium, and
// extreme values that wrap around.
func portInputs(k int, rng *rand.Rand, a, b []uint32) {
	switch k % 3 {
	case 0:
		golden.Fill(rng, a)
		golden.Fill(rng, b)
	case 1:
		for i := range a {
			a[i], b[i] = rng.Uint32N(2*refQ), rng.Uint32N(2*refQ+1)
		}
	default:
		edges := []uint32{0, 1, refQ - 1, refQ, 2*refQ - 1, 2 * refQ, 2*refQ + 1, 1<<31 - 1, 1 << 31, 1<<32 - 1}
		for i := range a {
			a[i], b[i] = edges[rng.IntN(len(edges))], edges[rng.IntN(len(edges))]
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 72; k++ {
			a, b := golden.Place[uint32](k, 256), golden.Place[uint32](k/2, 256)
			portInputs(k, rng, a, b)
			p := golden.Place[uint32](k/4, 256)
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
			var want [256]uint32
			x, y, z := (*[256]uint32)(a), (*[256]uint32)(b), (*[256]uint32)(p)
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
	x, y, z := new([256]uint32), new([256]uint32), new([256]uint32)
	portInputs(1, rng, x[:], y[:])
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(z, x, y)
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refOp(z, x, y)
		}
	})
}
