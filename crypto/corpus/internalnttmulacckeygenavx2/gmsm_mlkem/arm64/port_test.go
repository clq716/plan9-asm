//go:build arm64 || plan9_record

package mlkem

import (
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(acc, lhs, rhs *nttElement)

const refQ = 3329

// refGammas holds 17^(2 BitRev7(i) + 1) mod q, FIPS 203 Appendix A.
var refGammas = func() (g [128]uint64) {
	for i := range g {
		g[i] = 1
		for range 2*(bits.Reverse8(uint8(i))>>1) + 1 {
			g[i] = g[i] * 17 % refQ
		}
	}
	return g
}()

// refMul is FIPS 203, Algorithms 11 and 12.
func refMul(acc, lhs, rhs *nttElement) {
	for i := 0; i < 256; i += 2 {
		a0, a1, b0, b1 := uint64(lhs[i]), uint64(lhs[i+1]), uint64(rhs[i]), uint64(rhs[i+1])
		r0 := a0*b0 + a1*b1%refQ*refGammas[i/2]
		r1 := a0*b1 + a1*b0
		acc[i], acc[i+1] = fieldElement((uint64(acc[i])+r0)%refQ), fieldElement((uint64(acc[i+1])+r1)%refQ)
	}
}

func portRandom(rng *rand.Rand, f *nttElement) {
	for i := range f {
		f[i] = fieldElement(rng.Uint32() % refQ)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, refQ / 2, refQ/2 + 1, refQ - 1, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, acc, a, b *nttElement) {
			t.Helper()
			out, lhs, rhs := golden.New[nttElement](place), golden.New[nttElement](place/2), golden.New[nttElement](place/2+1)
			place++
			*out, *lhs, *rhs = *acc, *a, *b
			want := *acc
			refMul(&want, a, b)
			c := rec.Case(im.Name, group, out, lhs, rhs)
			im.Fn(out, lhs, rhs)
			if d := golden.Diff(out[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(out)
		}
		var acc, a, b nttElement
		for range 100 {
			portRandom(rng, &acc)
			portRandom(rng, &a)
			portRandom(rng, &b)
			run("random", &acc, &a, &b)
		}
		for k := range 60 { // the largest and smallest sums
			for i := range a {
				acc[i], a[i], b[i] = edges[rng.Uint32()%6], edges[rng.Uint32()%6], edges[rng.Uint32()%6]
				if k%3 == 0 {
					a[i], b[i] = refQ-1, refQ-1
				}
			}
			run("edges", &acc, &a, &b)
		}
		for k := range 60 { // results next to 0 and q
			portRandom(rng, &a)
			portRandom(rng, &b)
			acc = nttElement{}
			if k%2 == 0 { // acc = -1, 0 or 1 minus the product
				refMul(&acc, &a, &b)
				for i, x := range acc {
					acc[i] = fieldElement((2*refQ - 1 - uint32(x) + rng.Uint32()%3) % refQ)
				}
			} else { // small acc, product near 0
				for i := 1; i < 256; i += 2 {
					acc[i] = fieldElement(rng.Uint32() % 4)
					b[i] = portSolve(a[i-1], a[i], b[i-1], rng.Uint32()%4)
				}
			}
			run("near", &acc, &a, &b)
		}
		for range 60 { // r0 = a1 (b1 g) far below zero and just above a multiple of q
			portRandom(rng, &acc)
			portRandom(rng, &a)
			portRandom(rng, &b)
			for i := 0; i < 256; i += 2 {
				s := uint64(1 + rng.Uint32()%4) // r0 mod q
				d := uint64(0)                  // -(b1 g mod+- q)
				for x := uint64(0); d*x < refQ*refQ/4; {
					d = uint64(1 + rng.Uint32()%(refQ/2-1))
					x = (refQ - s*portInverse[d]%refQ) % refQ
					a[i+1] = fieldElement(x)
				}
				a[i] = 0
				b[i+1] = fieldElement((refQ - d) * portInverse[refGammas[i/2]] % refQ)
				acc[i] = fieldElement((2*refQ - 1 - uint32(s) + rng.Uint32()%3) % refQ)
			}
			run("negative", &acc, &a, &b)
		}
		for k := range 12 { // identical operands
			portRandom(rng, &acc)
			portRandom(rng, &a)
			x, y := golden.New[nttElement](k), golden.New[nttElement](k+1)
			*x, *y = acc, a
			args := [][3]*nttElement{{x, y, y}, {x, x, y}, {x, y, x}, {x, x, x}}[k%4]
			want, lhs, rhs := *args[0], *args[1], *args[2]
			refMul(&want, &lhs, &rhs)
			c := rec.Case(im.Name, "same", x, y)
			im.Fn(args[0], args[1], args[2])
			if d := golden.Diff(x[:], want[:]); d != "" {
				t.Fatalf("%s identical operands %d: %s", im.Name, k%4, d)
			}
			c.Out(x)
		}
	})
}

// portSolve returns b1 with a0 b1 + a1 b0 = d - 1 mod q, if there is one.
func portSolve(a0, a1, b0 fieldElement, d uint32) fieldElement {
	return fieldElement(portInverse[a0] * ((uint64(d) + refQ - 1 + (refQ-uint64(a1))*uint64(b0)) % refQ) % refQ)
}

// portInverse holds the reciprocals mod q, and 0 for 0.
var portInverse = func() (t [refQ]uint64) {
	t[1] = 1
	for i := uint64(2); i < refQ; i++ {
		t[i] = (refQ - refQ/i) * t[refQ%i] % refQ
	}
	return t
}()

// TestPortAllPairs tries every pair of coefficients in one of the four products.
func TestPortAllPairs(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		var acc, want, a, b nttElement
		at := 0
		for x := range fieldElement(refQ) {
			for y := range fieldElement(refQ) {
				a[at], b[at^int(y&1)] = x, y
				if at++; at < 256 {
					continue
				}
				at = 0
				portRandom(rng, &acc)
				want = acc
				refFast(&want, &a, &b)
				if im.Fn(&acc, &a, &b); acc != want {
					t.Fatalf("%s: x=%d y=%d: %s", im.Name, x, y, golden.Diff(acc[:], want[:]))
				}
			}
		}
	})
}

// portGammas are the factors of the plain Go version.
var portGammas = func() (g [128]uint16) {
	for i := range g {
		g[i] = uint16(refGammas[i])
	}
	return g
}()

// refFast is the usual portable version (nttMulAccGeneric in gmsm), but adds before it reduces.
func refFast(acc, lhs, rhs *nttElement) {
	once := func(a uint16) uint16 { return a - refQ + (a-refQ)>>15*refQ }
	reduce := func(a uint32) uint16 {
		return uint16(a - uint32(uint64(a)*5039>>24)*refQ) // < 2q for a <= 2q^2+q
	}
	for i := 0; i < 256; i += 2 {
		l, r, o := lhs[i:i+2:i+2], rhs[i:i+2:i+2], acc[i:i+2:i+2]
		a0, a1, b0, b1 := uint32(l[0]), uint32(l[1]), uint32(r[0]), uint32(r[1])
		o[0] = fieldElement(once(reduce(uint32(o[0]) + a0*b0 + uint32(once(reduce(a1*b1)))*uint32(portGammas[i/2]))))
		o[1] = fieldElement(once(reduce(uint32(o[1]) + a0*b1 + a1*b0)))
	}
}

func TestPortFastReference(t *testing.T) {
	rng := golden.NewRand(2)
	for k := range 40 { // random and the largest coefficients
		var acc, a, b nttElement
		portRandom(rng, &acc)
		portRandom(rng, &a)
		portRandom(rng, &b)
		if k%4 == 0 {
			for i := range a {
				acc[i], a[i], b[i] = refQ-1, refQ-1, refQ-1
			}
		}
		want := acc
		refMul(&want, &a, &b)
		if refFast(&acc, &a, &b); acc != want {
			t.Fatal("the benchmark reference is wrong")
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	acc, lhs, rhs := new(nttElement), new(nttElement), new(nttElement)
	portRandom(rng, acc)
	portRandom(rng, lhs)
	portRandom(rng, rhs)
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(acc, lhs, rhs)
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) {
		for i := 0; i < N; i++ {
			refFast(acc, lhs, rhs)
		}
	})
}
