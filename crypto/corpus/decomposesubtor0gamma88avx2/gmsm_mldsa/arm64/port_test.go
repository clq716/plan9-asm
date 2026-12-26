//go:build arm64 || plan9_record

// Origin: refHighBits from emmansun/gmsm, mldsa/field.go (MIT).

package mldsa

import (
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(w, cs2 *fieldElement, out *int32)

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

func refR0(out *[256]int32, w, cs2 *portPoly) {
	for i := range out {
		_, out[i] = refDecompose((int32(w[i]) - int32(cs2[i]) + refQ) % refQ)
	}
}

func refFast(out *[256]int32, w, cs2 *portPoly) {
	for i := range out {
		r := refReduce(uint32(w[i]) - uint32(cs2[i]) + refQ)
		r0 := int32(r) - int32(refHighBits(r))*(2*refGamma2)
		out[i] = r0 - ((refQ-1)/2-r0)>>31&refQ
	}
}

// portSplit finds w and cs2 with w - cs2 = r (even k) or r - q (odd k), c is random.
func portSplit(r int32, k int, c uint32) (w, cs2 fieldElement) {
	if k%2 == 0 {
		cs2 = fieldElement(c % uint32(refQ-r))
		return cs2 + fieldElement(r), cs2
	}
	if r == 0 { // r - q is out of reach
		return fieldElement(c % refQ), fieldElement(c % refQ)
	}
	w = fieldElement(c % uint32(r))
	return w, w + refQ - fieldElement(r)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) (w, cs2 fieldElement)) {
			t.Helper()
			w, cs2 := golden.New[portPoly](place), golden.New[portPoly](place/2)
			out := golden.New[[256]int32](place / 4)
			place++
			for i := range w {
				w[i], cs2[i] = gen(i)
			}
			var want, fast [256]int32
			refR0(&want, w, cs2)
			if refFast(&fast, w, cs2); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, w[:], cs2[:])
			im.Fn(&w[0], &cs2[0], &out[0])
			if d := golden.Diff(out[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(out[:])
		}
		edges := portEdges()
		for k := 0; k < 64; k++ {
			run("edges", func(i int) (w, cs2 fieldElement) {
				return portSplit(edges[(i+37*k)%len(edges)], i+i/16+k, rng.Uint32())
			})
			run("random", func(i int) (w, cs2 fieldElement) {
				return fieldElement(rng.Uint32() % refQ), fieldElement(rng.Uint32() % refQ)
			})
		}
		for k := 0; k < 16; k++ { // w = cs2, and both ends of the range
			run("ends", func(i int) (w, cs2 fieldElement) {
				switch (i + k) % 3 {
				case 0:
					v := fieldElement(rng.Uint32() % refQ)
					return v, v
				case 1:
					return refQ - 1, 0
				}
				return 0, refQ - 1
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
			}
			var want [256]int32
			refR0(&want, &in[0], &in[1])
			out := &in[k%len(in)]
			res := (*[256]int32)(unsafe.Pointer(out))
			im.Fn(&in[0][0], &in[1][0], &res[0])
			if *res != want {
				t.Fatalf("%s over input %d: wrong result", im.Name, k%len(in))
			}
		}
	})
}

// TestPortAll runs through every difference w - cs2.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		var w, cs2 portPoly
		var out, want [256]int32
		for d := int32(1 - refQ); d < refQ; d += 256 {
			c := rng.Uint32() % refQ
			for i := range w {
				d := min(d+int32(i), refQ-1)
				lo, hi := max(0, -d), min(refQ-1, refQ-1-d) // range of cs2
				v := lo + int32(c)%(hi-lo+1)
				w[i], cs2[i] = fieldElement(v+d), fieldElement(v)
			}
			im.Fn(&w[0], &cs2[0], &out[0])
			if refR0(&want, &w, &cs2); out != want {
				t.Fatalf("%s from difference %d: %s", im.Name, d, golden.Diff(out[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	w, cs2, out := new(portPoly), new(portPoly), new([256]int32)
	for i := range w {
		w[i], cs2[i] = fieldElement(rng.Uint32()%refQ), fieldElement(rng.Uint32()%refQ)
	}
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w[0], &cs2[0], &out[0])
		}
	}
	golden.Bench(b, impls, "n=256", 1024, run)
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(out, w, cs2)
		}
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", "n=256", 1024, func(N int) { run(portOther, N) })
	}
}
