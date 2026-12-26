//go:build arm64 || plan9_record

package mldsa

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(lhs, rhs, acc *nttElement)

const refQ = 8380417

// refEdges: ends and middle of the range, powers of two (rounding ties) and their neighbours.
var refEdges = func() (e []fieldElement) {
	e = []fieldElement{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ/2 + 2, refQ - 2, refQ - 1}
	for s := 12; s < 23; s++ {
		e = append(e, 1<<s-1, 1<<s, 1<<s+1, 3<<s%refQ, refQ-1<<s)
	}
	return e
}()

// refR is 2^-32 mod q.
const refR = 8265825

func refMul(a, b fieldElement) fieldElement {
	return fieldElement(uint64(a) * uint64(b) % refQ * refR % refQ)
}

func refInv(a uint64) uint64 {
	r := uint64(1)
	for e := refQ - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % refQ
		}
		a = a * a % refQ
	}
	return r
}

// portPair returns factors whose reduced product is out.
func portPair(a, out fieldElement) (x, y fieldElement) {
	return a, fieldElement((uint64(out) << 32) % refQ * refInv(uint64(a)) % refQ)
}

func TestPortConstant(t *testing.T) {
	if refR*(1<<32%refQ)%refQ != 1 {
		t.Fatal("refR is wrong")
	}
	if x, y := portPair(12345, 678); refMul(x, y) != 678 {
		t.Fatal("portPair is wrong")
	}
}

func portOnce(a uint32) fieldElement {
	x := a - refQ
	return fieldElement(x + (x>>31)*refQ)
}

// portMontMul is the usual portable version (fieldMul in gmsm).
func portMontMul(a, b fieldElement) uint32 {
	p := uint64(a) * uint64(b)
	return uint32(portOnce(uint32((p + uint64(uint32(p)*4236238847)*refQ) >> 32)))
}

func refFast(x, y, o *nttElement) {
	for i, v := range x {
		o[i] = portOnce(uint32(o[i]) + portMontMul(v, y[i]))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		random := func() fieldElement { return fieldElement(rng.Uint32() % refQ) }
		edge := func() fieldElement { return refEdges[rng.Uint32()%uint32(len(refEdges))] }
		place := 0
		run := func(group string, alias int, gen func(i int) (x, y, acc fieldElement)) {
			t.Helper()
			x, y, o := golden.New[nttElement](place), golden.New[nttElement](place/2), golden.New[nttElement](place/4)
			place++
			for i := range x {
				x[i], y[i], o[i] = gen(i)
			}
			switch alias {
			case 1:
				o = x
			case 2:
				o = y
			}
			var want, fast nttElement
			fast = *o
			for i := range want {
				want[i] = (o[i] + refMul(x[i], y[i])) % refQ
			}
			if refFast(x, y, &fast); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, x[:], y[:], o[:])
			im.Fn(x, y, o)
			if d := golden.Diff(o[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(o[:])
		}
		e := len(refEdges)
		for k := 0; k < (e*e+255)/256; k++ { // every pair of edge values
			for r := 0; r < 4; r++ { // in every lane
				run("edges", 0, func(i int) (x, y, a fieldElement) {
					p := (k*256 + i + r) % (e * e)
					return refEdges[p%e], refEdges[p/e], edge()
				})
			}
		}
		for k := 0; k < 48; k++ { // products and sums next to the limits of the reductions
			run("edge results", 0, func(i int) (x, y, a fieldElement) {
				x, y = portPair(1+random()%(refQ-1), edge())
				switch a = edge(); i % 4 {
				case 0:
					a = (refQ - refMul(x, y)) % refQ
				case 1:
					a = (2*refQ - 1 - refMul(x, y)) % refQ
				}
				return
			})
		}
		for k := 0; k < 48; k++ {
			run(fmt.Sprint("random, alias ", k%3), k%3, func(int) (x, y, a fieldElement) { return random(), random(), random() })
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y, o := new(nttElement), new(nttElement), new(nttElement)
	for i := range x {
		x[i], y[i] = fieldElement(rng.Uint32()%refQ), fieldElement(rng.Uint32()%refQ)
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x, y, o)
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(x, y, o)
		}
	})
}
