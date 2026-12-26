//go:build arm64 || plan9_record

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, src *fieldElement)

const refQ = 8380417

// refEdges: ends and middle of the range, powers of two (rounding ties) and their neighbours.
var refEdges = func() (e []fieldElement) {
	e = []fieldElement{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ/2 + 2, refQ - 2, refQ - 1}
	for s := 12; s < 23; s++ {
		e = append(e, 1<<s-1, 1<<s, 1<<s+1, 3<<s%refQ, refQ-1<<s)
	}
	return e
}()

func refFast(a, b *[256]fieldElement) {
	for i := range a {
		x := a[i] - b[i]
		a[i] = x + (x>>31)*refQ
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, same bool, gen func(i int) (x, y fieldElement)) {
			t.Helper()
			a, b := golden.New[[256]fieldElement](place), golden.New[[256]fieldElement](place/2)
			place++
			for i := range a {
				a[i], b[i] = gen(i)
			}
			if same {
				b = a
			}
			var want [256]fieldElement
			for i := range want {
				want[i] = (a[i] + refQ - b[i]) % refQ
			}
			fast, src := *a, *b
			if refFast(&fast, &src); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, a[:], b[:])
			im.Fn(&a[0], &b[0])
			if d := golden.Diff(a[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(a[:])
		}
		e := len(refEdges)
		for k := 0; k < (e*e+255)/256; k++ { // every pair of edge values in every lane
			for r := 0; r < 4; r++ {
				run("edges", false, func(i int) (x, y fieldElement) {
					p := (k*256 + i + r) % (e * e)
					return refEdges[p%e], refEdges[p/e]
				})
			}
		}
		for k := 0; k < 40; k++ { // equal, complementary and neighbouring values
			run("relations", false, func(i int) (x, y fieldElement) {
				x = 1 + fieldElement(rng.Uint32()%(refQ-2))
				return x, [...]fieldElement{x, x + 1, x - 1, refQ - x, refQ - x - 1, (refQ - x + 1) % refQ}[(i+k)%6]
			})
		}
		for k := 0; k < 40; k++ {
			run("random", k%4 == 3, func(int) (x, y fieldElement) {
				return fieldElement(rng.Uint32() % refQ), fieldElement(rng.Uint32() % refQ)
			})
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y := new([256]fieldElement), new([256]fieldElement)
	for i := range x {
		x[i], y[i] = fieldElement(rng.Uint32()%refQ), fieldElement(rng.Uint32()%refQ)
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[0], &y[0])
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(x, y)
		}
	})
}
