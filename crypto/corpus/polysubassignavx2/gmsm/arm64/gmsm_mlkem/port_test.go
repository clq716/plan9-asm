//go:build arm64 || plan9_record

package mlkem

import (
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, src *ringElement)

const refQ = 3329

// refSub is the definition.
func refSub(dst, src *ringElement) {
	for i := range dst {
		dst[i] = fieldElement((uint32(dst[i]) + refQ - uint32(src[i])) % refQ)
	}
}

func portRandom(rng *rand.Rand, f *ringElement) {
	for i := range f {
		f[i] = fieldElement(rng.Uint32() % refQ)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, 2, refQ / 2, refQ/2 + 1, refQ - 2, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, a, b *ringElement) {
			t.Helper()
			dst, src := golden.New[ringElement](place), golden.New[ringElement](place/2+1)
			place++
			*dst, *src = *a, *b
			want := *a
			refSub(&want, b)
			c := rec.Case(im.Name, group, dst, src)
			im.Fn(dst, src)
			if d := golden.Diff(dst[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(dst)
		}
		var a, b ringElement
		for k := 0; k < 32; k++ {
			portRandom(rng, &a)
			portRandom(rng, &b)
			run("random", &a, &b)
		}
		for k := 0; k < 32; k++ {
			for i := range a {
				a[i], b[i] = edges[rng.Uint32()%uint32(len(edges))], edges[rng.Uint32()%uint32(len(edges))]
			}
			run("edges", &a, &b)
		}
		for k := 0; k < 32; k++ { // results next to the modulus and to zero
			portRandom(rng, &a)
			for i := range b {
				x := uint32(a[i])
				if k%2 == 0 {
					x = refQ - x
				}
				b[i] = fieldElement((x + refQ - 1 + rng.Uint32()%3) % refQ)
			}
			run("near", &a, &b)
		}
		for k := 0; k < 8; k++ { // dst == src
			dst := golden.New[ringElement](k)
			portRandom(rng, dst)
			want := *dst
			src := want
			refSub(&want, &src)
			c := rec.Case(im.Name, "same", dst)
			im.Fn(dst, dst)
			if d := golden.Diff(dst[:], want[:]); d != "" {
				t.Fatalf("%s dst == src: %s", im.Name, d)
			}
			c.Out(dst)
		}
	})
}

// TestPortAllPairs tries every pair of coefficients.
func TestPortAllPairs(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var a, b, want ringElement
		for x := range fieldElement(refQ) {
			for y := 0; y < refQ; y += n {
				for i := range a {
					a[i], b[i] = x, fieldElement((y+i)%refQ)
				}
				want = a
				refSub(&want, &b)
				if im.Fn(&a, &b); a != want {
					t.Fatalf("%s: x=%d y=%d..: %s", im.Name, x, y, golden.Diff(a[:], want[:]))
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	dst, src := new(ringElement), new(ringElement)
	portRandom(rng, dst)
	portRandom(rng, src)
	golden.Bench(b, impls, "n=256", 2*n, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(dst, src)
		}
	})
	golden.Ref(b, "go", "n=256", 2*n, func(N int) { // branch-free, as in gmsm
		for i := 0; i < N; i++ {
			for i := range dst {
				x := uint16(dst[i]) - uint16(src[i])
				dst[i] = fieldElement(x + x>>15*refQ)
			}
		}
	})
}
