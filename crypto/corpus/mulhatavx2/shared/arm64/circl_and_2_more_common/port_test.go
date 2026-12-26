//go:build arm64 || plan9_record

// Origin: refOp and refMont from cloudflare/circl, pke/kyber/internal/common/poly.go and field.go (BSD-3-Clause).

package common

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p, a, b *[256]int16)

const refQ = 3329

// refZetas holds 17^BitRev7(k) * 2^16 mod q, Zetas of circl.
var refZetas = func() (z [128]int32) {
	for k := range z {
		x := int32(1 << 16 % refQ)
		for range bits.Reverse8(uint8(k)) >> 1 {
			x = x * 17 % refQ
		}
		z[k] = x
	}
	return z
}()

// refMont is montReduce of circl.
func refMont(x int32) int16 {
	m := int16(x * 62209)
	return int16(uint32(x-int32(m)*refQ) >> 16)
}

// refMul is mulHatGeneric of circl, on coefficients in normal order.
func refMul(p, a, b *[256]int16) {
	k := 64
	for i := 0; i < 256; i += 4 {
		zeta := refZetas[k&127]
		k++
		a, b, p := (*[4]int16)(a[i:]), (*[4]int16)(b[i:]), (*[4]int16)(p[i:])
		a0, a1, a2, a3 := int32(a[0]), int32(a[1]), int32(a[2]), int32(a[3])
		b0, b1, b2, b3 := int32(b[0]), int32(b[1]), int32(b[2]), int32(b[3])
		p[0] = refMont(a0*b0) + refMont(zeta*int32(refMont(a1*b1)))
		p[1] = refMont(a0*b1) + refMont(a1*b0)
		p[2] = refMont(a2*b2) - refMont(zeta*int32(refMont(a3*b3)))
		p[3] = refMont(a2*b3) + refMont(a3*b2)
	}
}

// refTangled returns the place of coefficient i in the tangled order.
func refTangled(i int) int { return i&^63 + i%4*16 + i%64/4 }

// refOp is mulHatGeneric of circl between Detangle and Tangle.
func refOp(p, a, b *[256]int16) {
	var x, y, z [256]int16
	for i := range x {
		x[i], y[i] = a[refTangled(i)], b[refTangled(i)]
	}
	refMul(&z, &x, &y)
	for i := range z {
		p[refTangled(i)] = z[i]
	}
}

// portAny returns any value but -32768.
func portAny(rng *rand.Rand) int16   { return int16(rng.IntN(1<<16-1) - 1<<15 + 1) }
func portSmall(rng *rand.Rand) int16 { return int16(rng.IntN(2*refQ+1) - refQ) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []int16{0, 1, -1, 2, 1 << 10, -1 << 11, refQ / 2, refQ/2 + 1, -refQ / 2, refQ - 1, refQ, 1 - refQ, -refQ}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		run := func(group string, limit int16, x, y *[256]int16) {
			t.Helper()
			a, b, p := golden.Place[int16](k, 256), golden.Place[int16](k/2, 256), golden.Place[int16](k/4, 256)
			copy(a, x[:])
			copy(b, y[:])
			switch k / 8 % 4 { // the result may replace an operand
			case 1:
				p = a
			case 2:
				p = b
			case 3:
				b, p = a, a
			}
			k++
			var want [256]int16
			refOp(&want, (*[256]int16)(a), (*[256]int16)(b))
			c := rec.Case(im.Name, group, a, b)
			im.Fn((*[256]int16)(p), (*[256]int16)(a), (*[256]int16)(b))
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			for i, x := range p {
				if limit != 0 && (x > limit || x < -limit) {
					t.Fatalf("%s %s: result %d is %d", im.Name, group, i, x)
				}
			}
			c.Out(p)
		}
		var f, g [256]int16
		for _, v := range edges {
			for _, w := range edges {
				for i := range f {
					f[i], g[i] = v, w
				}
				run("constant", 2*refQ, &f, &g)
			}
		}
		for i := range f { // a single coefficient, moves with i in the first and random in the second operand
			f = [256]int16{}
			f[i] = 1 + int16(rng.IntN(refQ))
			for j := range g {
				g[j] = portSmall(rng)
			}
			run(fmt.Sprint("single", i/32), 2*refQ, &f, &g)
		}
		for range 64 {
			for i := range f {
				f[i], g[i] = portSmall(rng), portSmall(rng)
			}
			run("random", 2*refQ, &f, &g)
		}
		for range 64 {
			for i := range f {
				f[i], g[i] = edges[rng.IntN(len(edges))], edges[rng.IntN(len(edges))]
			}
			run("edges", 2*refQ, &f, &g)
		}
		for range 64 { // larger than circl allows: sums wrap modulo 2^16
			for i := range f {
				f[i], g[i] = portAny(rng), portAny(rng)
				if i%8 == k%8 && k/8%4 != 3 && (k+1)/8%4 != 3 { // allowed in one operand, so not in squares
					f[i] = -1 << 15
				}
			}
			run("any", 0, &f, &g)
			run("any", 0, &g, &f)
		}
	})
}

// TestPortMany looks for wrong representatives, which are rare.
func TestPortMany(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		var a, b, got, want [256]int16
		for k := range 6000 {
			for i := range a {
				a[i], b[i] = portSmall(rng), portSmall(rng)
				if k%4 == 0 {
					a[i], b[i] = portAny(rng), portAny(rng)
				}
			}
			refOp(&want, &a, &b)
			im.Fn(&got, &a, &b)
			if got != want {
				t.Fatalf("%s k=%d: %s", im.Name, k, golden.Diff(got[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y, z := new([256]int16), new([256]int16), new([256]int16)
	for i := range x {
		x[i], y[i] = portSmall(rng), portSmall(rng)
	}
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(z, x, y)
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) { // needs no tangled order
		for i := 0; i < N; i++ {
			refMul(z, x, y)
		}
	})
}
