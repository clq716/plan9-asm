//go:build arm64 || plan9_record

// Origin: refHighBits from emmansun/gmsm, mldsa/field.go (MIT).

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(ct0, cs2, w, hint *fieldElement)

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

func refReduce(x uint32) uint32 {
	x -= refQ
	return x + x>>31*refQ
}

type portPoly = [256]fieldElement

func refMakeHint(hint, ct0, cs2, w *portPoly) {
	for i := range hint {
		z := (int32(w[i]) - int32(cs2[i]) + refQ) % refQ
		a, _ := refDecompose(z)
		b, _ := refDecompose((z + int32(ct0[i])) % refQ)
		hint[i] = 0
		if a != b {
			hint[i] = 1
		}
	}
}

func refFast(hint, ct0, cs2, w *portPoly) {
	for i := range hint {
		z := refReduce(uint32(w[i]) - uint32(cs2[i]) + refQ)
		d := refHighBits(z) ^ refHighBits(refReduce(z+uint32(ct0[i])))
		hint[i] = fieldElement(-d >> 31)
	}
}

// portInputs finds inputs with (w - cs2) mod q = z and (z + ct0) mod q = r.
func portInputs(z, r int32, c uint32) (ct0, cs2, w fieldElement) {
	cs2 = fieldElement(c % refQ)
	return fieldElement((r - z + refQ) % refQ), cs2, (cs2 + fieldElement(z)) % refQ
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) (ct0, cs2, w fieldElement)) {
			t.Helper()
			ct0, cs2 := golden.New[portPoly](place), golden.New[portPoly](place/2)
			w, hint := golden.New[portPoly](place/4), golden.New[portPoly](place/8)
			place++
			for i := range w {
				ct0[i], cs2[i], w[i] = gen(i)
			}
			var want, fast portPoly
			refMakeHint(&want, ct0, cs2, w)
			if refFast(&fast, ct0, cs2, w); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, ct0[:], cs2[:], w[:])
			im.Fn(&ct0[0], &cs2[0], &w[0], &hint[0])
			if d := golden.Diff(hint[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(hint[:])
		}
		random := func() fieldElement { return fieldElement(rng.Uint32() % refQ) }
		edges := portEdges()
		edge := func(i int) int32 { return edges[i%len(edges)] }
		for k := 0; k < 48; k++ {
			run("neighbour edges", func(i int) (ct0, cs2, w fieldElement) { // mostly equal or adjacent buckets
				return portInputs(edge(i+37*k), edge(i+37*k+len(edges)-4+int(rng.Uint32()%9)), rng.Uint32())
			})
			run("any edges", func(i int) (ct0, cs2, w fieldElement) {
				return portInputs(edge(i+37*k), edge(int(rng.Uint32()>>8)), rng.Uint32())
			})
			run("small ct0", func(i int) (ct0, cs2, w fieldElement) { // as in signing: |ct0| < gamma2
				return (random()%(2*refGamma2) + refQ - refGamma2) % refQ, random(), random()
			})
			run("random", func(i int) (ct0, cs2, w fieldElement) { return random(), random(), random() })
		}
		for k := 0; k < 16; k++ {
			run("ends", func(i int) (ct0, cs2, w fieldElement) {
				v := []fieldElement{0, 1, refQ - 1}
				j := (i + 5*k) % 27
				return v[j%3], v[j/3%3], v[j/9]
			})
		}
	})
}

// TestPortInPlace writes the result over each of the inputs.
func TestPortInPlace(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for k := 0; k < 12; k++ {
			var in [3]portPoly
			for i := range in[0] {
				for j := range in {
					in[j][i] = fieldElement(rng.Uint32() % refQ)
				}
			}
			var want portPoly
			refMakeHint(&want, &in[0], &in[1], &in[2])
			out := &in[k%len(in)]
			im.Fn(&in[0][0], &in[1][0], &in[2][0], &out[0])
			if *out != want {
				t.Fatalf("%s over input %d: wrong result", im.Name, k%len(in))
			}
		}
	})
}

// TestPortAll runs through every value of w - cs2 and every value of its sum with ct0.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		edges := portEdges()
		var ct0, cs2, w, hint, want portPoly
		for v := int32(0); v < refQ; v += 256 {
			c := rng.Uint32()
			for i := range w {
				a, b := min(v+int32(i), refQ-1), edges[(int(c>>8)+i)%len(edges)]
				if c&1 != 0 {
					a, b = b, a
				}
				ct0[i], cs2[i], w[i] = portInputs(a, b, c)
			}
			im.Fn(&ct0[0], &cs2[0], &w[0], &hint[0])
			if refMakeHint(&want, &ct0, &cs2, &w); hint != want {
				t.Fatalf("%s from %d: %s", im.Name, v, golden.Diff(hint[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	ct0, cs2, w, hint := new(portPoly), new(portPoly), new(portPoly), new(portPoly)
	for i := range w {
		ct0[i] = fieldElement((rng.Uint32()%(2*refGamma2) + refQ - refGamma2) % refQ)
		cs2[i], w[i] = fieldElement(rng.Uint32()%refQ), fieldElement(rng.Uint32()%refQ)
	}
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&ct0[0], &cs2[0], &w[0], &hint[0])
		}
	}
	golden.Bench(b, impls, "n=256", 1024, run)
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(hint, ct0, cs2, w)
		}
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", "n=256", 1024, func(N int) { run(portOther, N) })
	}
}
