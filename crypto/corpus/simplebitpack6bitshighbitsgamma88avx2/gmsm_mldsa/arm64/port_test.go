//go:build arm64 || plan9_record

// Origin: refHighBits from emmansun/gmsm, mldsa/field.go (MIT).

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst *byte, f *fieldElement)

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

const portBits = 6

type portPoly = [256]fieldElement

type portPacked = [32 * portBits]byte

// refPut places the lowest portBits bits of v at bit portBits*i of the output.
func refPut(dst *portPacked, i int, v uint32) {
	for b := 0; b < portBits; b++ {
		p := portBits*i + b
		dst[p/8] |= byte(v>>b&1) << (p % 8)
	}
}

func refPack(dst *portPacked, f *portPoly) {
	*dst = portPacked{}
	for i, r := range f {
		r1, _ := refDecompose(int32(r))
		refPut(dst, i, uint32(r1))
	}
}

func refFast(dst *portPacked, f *portPoly) {
	for i := 0; i < 64; i++ {
		s, d := (*[4]fieldElement)(f[4*i:]), (*[3]byte)(dst[3*i:])
		x := refHighBits(uint32(s[0])) | refHighBits(uint32(s[1]))<<6 |
			refHighBits(uint32(s[2]))<<12 | refHighBits(uint32(s[3]))<<18
		d[0], d[1], d[2] = byte(x), byte(x>>8), byte(x>>16)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) fieldElement) {
			t.Helper()
			f, dst := golden.New[portPoly](place), golden.New[portPacked](place/2)
			place++
			for i := range f {
				f[i] = gen(i)
			}
			var want, fast portPacked
			refPack(&want, f)
			if refFast(&fast, f); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, f[:])
			im.Fn(&dst[0], &f[0])
			if d := golden.Diff(dst[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(dst[:])
		}
		edges := portEdges()
		for k := 0; k < 64; k++ {
			run("edges", func(i int) fieldElement { return fieldElement(edges[(i+37*k)%len(edges)]) })
			run("random", func(int) fieldElement { return fieldElement(rng.Uint32() % refQ) })
		}
		for k := 0; k < 256; k++ { // one coefficient in the highest bucket, the others in bucket 0
			run("single", func(i int) fieldElement {
				if i == k {
					return (refQ-1)/(2*refGamma2)*(2*refGamma2) - refGamma2
				}
				return []fieldElement{0, refGamma2, refQ - 1, refQ - refGamma2}[(i+k)%4]
			})
		}
	})
}

// TestPortAll runs through every coefficient below q.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var f portPoly
		var dst, want portPacked
		for r := fieldElement(0); r < refQ; r += 256 {
			for i := range f {
				f[i] = min(r+fieldElement(i), refQ-1)
			}
			im.Fn(&dst[0], &f[0])
			if refPack(&want, &f); dst != want {
				t.Fatalf("%s from %d: %s", im.Name, r, golden.Diff(dst[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	f, dst := new(portPoly), new(portPacked)
	for i := range f {
		f[i] = fieldElement(rng.Uint32() % refQ)
	}
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&dst[0], &f[0])
		}
	}
	golden.Bench(b, impls, "n=256", 1024, run)
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(dst, f)
		}
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", "n=256", 1024, func(N int) { run(portOther, N) })
	}
}
