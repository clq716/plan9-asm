//go:build arm64 || plan9_record

// Origin: refOp, refFast and refMont from cloudflare/circl, pke/kyber/internal/common/ntt.go and field.go (BSD-3-Clause).

package common

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]int16)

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

// refOp is nttGeneric of circl followed by Tangle.
func refOp(p *[256]int16) {
	k := 0
	for l := 128; l > 1; l >>= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			k++
			for j := offset; j < offset+l; j++ {
				t := refMont(refZetas[k] * int32(p[j+l]))
				p[j+l] = p[j] - t
				p[j] += t
			}
		}
	}
	x := *p
	for i := range p {
		p[i&^63+i%4*16+i%64/4] = x[i]
	}
}

func portAny(rng *rand.Rand) int16   { return int16(rng.Uint32()) }
func portSmall(rng *rand.Rand) int16 { return int16(rng.IntN(2*refQ+1) - refQ) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []int16{0, 1, -1, 2, 1 << 10, -1 << 11, refQ / 2, refQ/2 + 1, -refQ / 2, refQ - 1, refQ, 1 - refQ, -refQ}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		run := func(group string, limit int16, in *[256]int16) {
			t.Helper()
			p := golden.Place[int16](k, 256)
			k++
			copy(p, in[:])
			want := *in
			refOp(&want)
			c := rec.Case(im.Name, group, p)
			im.Fn((*[256]int16)(p))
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
		var f [256]int16
		for _, v := range edges { // constant, alternating and half-and-half inputs
			for period := 1; period <= 256; period *= 2 {
				for i := range f {
					f[i] = v
					if i/period%2 != 0 {
						f[i] = -v
					}
				}
				run("pattern", 7*refQ, &f)
			}
		}
		for i := range f { // a single coefficient reaches every output
			f = [256]int16{}
			f[i] = 1 + int16(rng.IntN(refQ))
			run(fmt.Sprint("single", i/32), 7*refQ, &f)
		}
		for range 64 {
			for i := range f {
				f[i] = portSmall(rng)
			}
			run("random", 7*refQ, &f)
		}
		for range 64 {
			for i := range f {
				f[i] = edges[rng.IntN(len(edges))]
			}
			run("edges", 7*refQ, &f)
		}
		for range 64 { // larger than circl allows: everything wraps modulo 2^16
			for i := range f {
				f[i] = portAny(rng)
			}
			run("any", 0, &f)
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
		var got, want [256]int16
		for k := range 6000 {
			for i := range got {
				got[i] = portSmall(rng)
				if k%4 == 0 {
					got[i] = portAny(rng)
				}
			}
			want = got
			refOp(&want)
			im.Fn(&got)
			if got != want {
				t.Fatalf("%s k=%d: %s", im.Name, k, golden.Diff(got[:], want[:]))
			}
		}
	})
}

// refFast is refOp without bounds checks in the inner loop and without the change of
// the order, which the portable version does not need.
func refFast(p *[256]int16) {
	k := 0
	for l := 128; l > 1; l >>= 1 {
		for offset := 0; offset < 256-l; offset += 2 * l {
			k++
			zeta := refZetas[k&127]
			lo, hi := p[offset:offset+l], p[offset+l:offset+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				t := refMont(zeta * int32(b))
				a := lo[j]
				hi[j] = a - t
				lo[j] = a + t
			}
		}
	}
}

func TestPortFastReference(t *testing.T) {
	rng := golden.NewRand(2)
	var f [256]int16
	for i := range f {
		f[i] = portSmall(rng)
	}
	want := f
	refOp(&want)
	refFast(&f)
	for i, x := range f {
		if x != want[i&^63+i%4*16+i%64/4] {
			t.Fatal("the benchmark reference is wrong")
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := new([256]int16)
	for i := range x {
		x[i] = portSmall(rng)
	}
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x)
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) {
		for i := 0; i < N; i++ {
			refFast(x)
		}
	})
}
