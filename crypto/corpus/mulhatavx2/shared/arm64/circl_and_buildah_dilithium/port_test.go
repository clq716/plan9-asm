//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, sign/internal/dilithium/poly.go and field.go (BSD-3-Clause).

package dilithium

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p, a, b *[256]uint32)

const refQ = 8380417

// refOp is mulHatGeneric of circl.
func refOp(p, a, b *[256]uint32) {
	for i := range p {
		x := uint64(a[i]) * uint64(b[i])
		m := uint64(uint32(x) * 4236238847)
		p[i] = uint32((x + m*refQ) >> 32)
	}
}

// portInputs fills a and b with products of at most q*2^32: values below 2q, outputs of
// the forward transform up to 18q, values close to the limit, pairs of edge values, and
// products whose low half is chosen so that m is close to 0, 2^31 or 2^32.
func portInputs(k int, rng *rand.Rand, a, b []uint32) {
	edges := []uint32{0, 1, 2, refQ - 1, refQ, refQ + 1, 2*refQ - 1, 2 * refQ, 18 * refQ, 22 * refQ, 1 << 16, 1 << 24, 1 << 27}
	for i := range a {
		switch k % 5 {
		case 0:
			a[i], b[i] = rng.Uint32N(2*refQ), rng.Uint32N(2*refQ)
		case 1:
			a[i], b[i] = rng.Uint32N(18*refQ+1), rng.Uint32N(18*refQ+1)
		case 2:
			a[i] = 1<<31 - 1 - rng.Uint32N(1<<20)
			b[i] = uint32(refQ<<32/uint64(a[i])) - rng.Uint32N(3)
			if rng.IntN(2) == 0 {
				a[i], b[i] = b[i], a[i]
			}
		case 3:
			a[i], b[i] = edges[rng.IntN(len(edges))], edges[rng.IntN(len(edges))]
		default:
			m := []uint32{0, 1 << 31, 1<<32 - 1}[rng.IntN(3)] + rng.Uint32N(5) - 2
			// solve a*b = x modulo 2^32 for b, with a small a
			x := -m * refQ
			a[i] = rng.Uint32N(1<<15) | 1
			inv := a[i]
			for range 5 {
				inv *= 2 - a[i]*inv
			}
			b[i] = x * inv
			if x<<24 == 0 {
				a[i], b[i] = a[i]<<8, x>>8*inv%(1<<24)
			}
			b[i] %= 1 << 31 // not a solution any more if this changes it
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 160; k++ {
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
				for i := range a { // the square must stay below the limit, too
					a[i] %= 22*refQ + 1
				}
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
