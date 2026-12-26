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

// refZetas holds 1753^(BitRev8(255-k)-256) * 2^32 mod q, InvZetas of circl.
var refZetas = func() (z [256]uint32) {
	for k := range z { // 1753^512 = 1
		z[k] = uint32(refPow(1753, 256+uint64(bits.Reverse8(uint8(255-k)))) << 32 % refQ)
	}
	return z
}()

// refMont returns the representative t = (x + m*q) / 2^32, m = -x/q modulo 2^32, of x/2^32.
func refMont(x uint64) uint32 {
	m := uint64(uint32(x) * 4236238847)
	return uint32((x + m*refQ) >> 32)
}

// refOp is invNttGeneric of circl.
func refOp(p *[256]uint32) {
	k := 0
	for l := 1; l < 256; l <<= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			zeta := uint64(refZetas[k])
			k++
			for j := offset; j < offset+l; j++ {
				t := p[j]
				p[j] = t + p[j+l]
				t += 256*refQ - p[j+l]
				p[j+l] = refMont(zeta * uint64(t))
			}
		}
	}
	for j := range p {
		p[j] = refMont(41978 * uint64(p[j])) // 41978 = 2^64 / 256
	}
}

// portDiff lists for every factor of the first layer differences a-b+2q of coefficients
// whose product (a-b+256q)*z has an m close to 0, 2^31 or 2^32, where a wrong sign or
// rounding changes the representative.
var portDiff = func() (v [128][]uint32) {
	for k := range v {
		for x := uint32(0); len(v[k]) < 6; x++ {
			m := (x*4099%(4*refQ+1) + 254*refQ) * refZetas[k] * 4236238847
			if (m+1<<20)<<1 < 1<<22 {
				v[k] = append(v[k], x*4099%(4*refQ+1))
			}
		}
	}
	return v
}()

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
				if x > 2*refQ {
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
		for range 32 { // m close to a boundary in the first layer
			for i := 0; i < 256; i += 2 {
				near := portDiff[i/2]
				x := near[rng.IntN(len(near))]
				b := rng.Uint32N(2*refQ + 1 - max(x, 2*refQ) + 2*refQ)
				if x < 2*refQ {
					b = 2*refQ - x + rng.Uint32N(x+1)
				}
				f[i], f[i+1] = x+b-2*refQ, b
			}
			run("near", &f)
		}
		// position 0 collects the sum of all coefficients. Its result is largest, above 2^23,
		// if the sum is close to 512q and m close to 2^32.
		found := 0
		for d := uint32(0); found < 8; d++ {
			if sum := uint32(512*refQ) - d; refMont(41978*uint64(sum)) > 1<<23 {
				for i := range f {
					f[i] = 2 * refQ
				}
				f[rng.IntN(256)] -= d
				run("largest", &f)
				found++
			}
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
	for l := 1; l < 256; l <<= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			zeta := uint64(refZetas[k&255])
			k++
			lo, hi := p[offset:offset+l], p[offset+l:offset+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				a := lo[j]
				lo[j] = a + b
				hi[j] = refMont(zeta * uint64(a+(256*refQ-b)))
			}
		}
	}
	for j := range p {
		p[j] = refMont(41978 * uint64(p[j]))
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
