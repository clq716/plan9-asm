//go:build arm64 || plan9_record

// Origin: refOp, refFast and refMont from cloudflare/circl, sign/internal/dilithium/ntt.go and field.go (BSD-3-Clause).

package dilithium

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]uint32)

const refQ = 8380417

func refPow(b, e uint64) uint64 {
	r := uint64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * b % refQ
		}
		b = b * b % refQ
	}
	return r
}

// refZetas holds 1753^BitRev8(k) * 2^32 mod q.
var refZetas = func() (z [256]uint32) {
	for k := range z {
		z[k] = uint32(refPow(1753, uint64(bits.Reverse8(uint8(k)))) << 32 % refQ)
	}
	return z
}()

// refMont returns the representative t = (x + m*q) / 2^32, m = -x/q modulo 2^32, of x/2^32.
func refMont(x uint64) uint32 {
	m := uint64(uint32(x) * 4236238847)
	return uint32((x + m*refQ) >> 32)
}

// refOp is nttGeneric of circl.
func refOp(p *[256]uint32) {
	k := 0
	for l := 128; l > 0; l >>= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			k++
			zeta := uint64(refZetas[k])
			for j := offset; j < offset+l; j++ {
				t := refMont(zeta * uint64(p[j+l]))
				p[j+l] = p[j] + (2*refQ - t)
				p[j] += t
			}
		}
	}
}

// portNear returns coefficients of at most 2q whose product with the factor z has an m
// close to 0, 2^31 or 2^32, where a wrong sign or rounding changes the representative.
func portNear(z uint32) (v []uint32) {
	inv := z // of an odd number modulo 2^32
	for range 5 {
		inv *= 2 - z*inv
	}
	for _, m := range []uint32{0, 1 << 31} {
		for d := uint32(0); d < 4000; d++ {
			x := -((m + d - 2000) * refQ) * inv
			if x <= 2*refQ {
				v = append(v, x)
			}
		}
	}
	return v
}

func portRandom(rng interface{ Uint32N(uint32) uint32 }, p []uint32) {
	for i := range p {
		p[i] = rng.Uint32N(2*refQ + 1)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []uint32{0, 1, 2, 8191, 1 << 22, refQ / 2, refQ - 1, refQ, refQ + 1, 2*refQ - 1, 2 * refQ}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		run := func(group string, in *[256]uint32) {
			t.Helper()
			p := golden.Place[uint32](k, 256)
			k++
			copy(p, in[:])
			want := *in
			refOp(&want)
			c := rec.Case(im.Name, group, p)
			im.Fn((*[256]uint32)(p))
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			for i, x := range p {
				if x > 18*refQ {
					t.Fatalf("%s %s: result %d is %d", im.Name, group, i, x)
				}
			}
			c.Out(p)
		}
		var f [256]uint32
		for _, v := range edges { // constant, alternating and half-and-half inputs
			for period := 1; period <= 256; period *= 2 {
				for i := range f {
					f[i] = v
					if i/period%2 != 0 {
						f[i] = 2*refQ - v
					}
				}
				run("pattern", &f)
			}
		}
		for i := range f { // a single coefficient reaches every output
			f = [256]uint32{}
			f[i] = 1 + rng.Uint32N(2*refQ)
			run(fmt.Sprint("single", i/32), &f)
		}
		for range 64 {
			portRandom(rng, f[:])
			run("random", &f)
		}
		for range 64 {
			for i := range f {
				f[i] = edges[rng.IntN(len(edges))]
			}
			run("edges", &f)
		}
		near := portNear(refZetas[1])
		if len(near) < 10 {
			t.Fatal("too few values")
		}
		for range 32 {
			portRandom(rng, f[:128])
			for i := 128; i < 256; i++ {
				f[i] = near[rng.IntN(len(near))]
			}
			run("near", &f)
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
		var got, want [256]uint32
		for k := range 6000 {
			portRandom(rng, got[:])
			if k%3 == 0 { // small coefficients
				for i := range got {
					got[i] %= 16
				}
			}
			want = got
			refFast(&want)
			im.Fn(&got)
			if got != want {
				t.Fatalf("%s k=%d: %s", im.Name, k, golden.Diff(got[:], want[:]))
			}
		}
	})
}

// refFast is refOp without bounds checks in the inner loop.
func refFast(p *[256]uint32) {
	k := 0
	for l := 128; l > 0; l >>= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			k++
			zeta := uint64(refZetas[k])
			lo, hi := p[offset:offset+l], p[offset+l:offset+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				a := lo[j]
				t := refMont(zeta * uint64(b))
				hi[j] = a + (2*refQ - t)
				lo[j] = a + t
			}
		}
	}
}

func TestPortFastReference(t *testing.T) {
	rng := golden.NewRand(2)
	var f [256]uint32
	portRandom(rng, f[:])
	want := f
	refOp(&want)
	if refFast(&f); f != want {
		t.Fatal("the benchmark reference is wrong")
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := new([256]uint32)
	portRandom(rng, x[:])
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x)
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(x)
		}
	})
}
