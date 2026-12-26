//go:build arm64 || plan9_record

// Origin: refHighBits from emmansun/gmsm, mldsa/field.go (MIT).

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(h, r, out *fieldElement)

const (
	refQ      = 8380417
	refGamma2 = (refQ - 1) / 88
)

// refDecompose is Decompose of FIPS 204: r0 = r mod+- 2*gamma2, except in the top bucket.
func refDecompose(r int32) (r1, r0 int32) {
	r0 = r % (2 * refGamma2)
	if r0 > refGamma2 {
		r0 -= 2 * refGamma2
	}
	if r-r0 == refQ-1 {
		return 0, r0 - 1
	}
	return (r - r0) / (2 * refGamma2), r0
}

// refHighBits is the generic code of gmsm, used for the benchmark baseline.
func refHighBits(r uint32) uint32 {
	r1 := int32((r + 127) >> 7)
	r1 = (r1*11275 + (1 << 23)) >> 24
	return uint32(r1 ^ ((43-r1)>>31)&r1)
}

// portEdges lists the values around every multiple of gamma2 below q.
func portEdges() []int32 {
	e := []int32{0, 1, 2, refQ - 2, refQ - 1}
	for m := int32(refGamma2); m < refQ; m += refGamma2 {
		for _, d := range []int32{-1, 0, 1, 2} {
			if m+d < refQ {
				e = append(e, m+d)
			}
		}
	}
	return e
}

type portPoly = [256]fieldElement

// refUseHint is UseHint of FIPS 204.
func refUseHint(out, h, r *portPoly) {
	const m = (refQ - 1) / (2 * refGamma2)
	for i := range out {
		r1, r0 := refDecompose(int32(r[i]))
		if h[i] == 1 && r0 > 0 {
			r1 = (r1 + 1) % m
		} else if h[i] == 1 {
			r1 = (r1 + m - 1) % m
		}
		out[i] = fieldElement(r1)
	}
}

func refFast(out, h, r *portPoly) {
	const m = (refQ - 1) / (2 * refGamma2)
	for i := range out {
		r1 := refHighBits(uint32(r[i]))
		if h[i] != 0 {
			r0 := int32(r[i]) - int32(r1)*(2*refGamma2)
			r0 -= ((refQ-1)/2 - r0) >> 31 & refQ
			switch {
			case r0 > 0 && r1 == m-1:
				r1 = 0
			case r0 > 0:
				r1++
			case r1 == 0:
				r1 = m - 1
			default:
				r1--
			}
		}
		out[i] = fieldElement(r1)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) (h, r fieldElement)) {
			t.Helper()
			h, r := golden.New[portPoly](place), golden.New[portPoly](place/2)
			out := golden.New[portPoly](place / 4)
			place++
			for i := range r {
				h[i], r[i] = gen(i)
			}
			var want, fast portPoly
			refUseHint(&want, h, r)
			if refFast(&fast, h, r); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, h[:], r[:])
			im.Fn(&h[0], &r[0], &out[0])
			if d := golden.Diff(out[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(out[:])
		}
		edges := portEdges()
		for k := 0; k < 48; k++ {
			for _, set := range []fieldElement{0, 1} {
				run("edges", func(i int) (h, r fieldElement) { return set, fieldElement(edges[(i+37*k)%len(edges)]) })
			}
			run("mixed edges", func(i int) (h, r fieldElement) {
				return fieldElement(rng.Uint32() >> 31), fieldElement(edges[rng.Uint32()%uint32(len(edges))])
			})
			run("random", func(int) (h, r fieldElement) {
				return fieldElement(rng.Uint32() >> 31), fieldElement(rng.Uint32() % refQ)
			})
		}
		for k := 0; k < 256; k++ { // one hint at every position
			run("single", func(i int) (h, r fieldElement) {
				if i == k {
					h = 1
				}
				return h, fieldElement(rng.Uint32() % refQ)
			})
		}
	})
}

// TestPortInPlace writes the result over each of the inputs.
func TestPortInPlace(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for k := 0; k < 12; k++ {
			var in [2]portPoly
			for i := range in[0] {
				for j := range in {
					in[j][i] = fieldElement(rng.Uint32() % refQ)
				}
				in[0][i] %= 2
			}
			var want portPoly
			refUseHint(&want, &in[0], &in[1])
			out := &in[k%len(in)]
			im.Fn(&in[0][0], &in[1][0], &out[0])
			if *out != want {
				t.Fatalf("%s over input %d: wrong result", im.Name, k%len(in))
			}
		}
	})
}

// TestPortAll runs through every r below q with both hints.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var h, r, out, want portPoly
		for v := uint32(0); v < 2*refQ; v += 256 {
			for i := range r {
				x := min(v+uint32(i), 2*refQ-1)
				h[i], r[i] = fieldElement(x&1), fieldElement(x>>1)
			}
			im.Fn(&h[0], &r[0], &out[0])
			if refUseHint(&want, &h, &r); out != want {
				t.Fatalf("%s from %d: %s", im.Name, v/2, golden.Diff(out[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	h, r, out := new(portPoly), new(portPoly), new(portPoly)
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&h[0], &r[0], &out[0])
		}
	}
	for _, c := range []struct {
		label string
		one   uint32 // one hint in this many coefficients
	}{{"hints=1of20", 20}, {"hints=half", 2}} { // signatures contain at most 80 hints in 4 to 8 polynomials
		for i := range r {
			h[i], r[i] = 0, fieldElement(rng.Uint32()%refQ)
			if rng.Uint32()%c.one == 0 {
				h[i] = 1
			}
		}
		golden.Bench(b, impls, c.label, 1024, run)
		golden.Ref(b, "go", c.label, 1024, func(N int) {
			for i := 0; i < N; i++ {
				refFast(out, h, r)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", c.label, 1024, func(N int) { run(portOther, N) })
		}
	}
}
