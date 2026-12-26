//go:build arm64 || plan9_record

package mldsa

import (
	"encoding/binary"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst *byte, f *fieldElement)

const (
	refQ     = 8380417
	portBits = 20
	portEta  = 1 << (portBits - 1)
)

type portPoly = [256]fieldElement

type portPacked = [32 * portBits]byte

// refPut places v at bit portBits*i of the output. Bits that do not fit into the
// field go to the following ones, up to the end of the group of four fields.
func refPut(dst *portPacked, i int, v uint32) {
	for b := 0; b < 32; b++ {
		if p := portBits*i + b; p < portBits*(i|3)+portBits {
			dst[p/8] |= byte(v>>b&1) << (p % 8)
		}
	}
}

func refReduce(x uint32) uint32 {
	x -= refQ
	return x + x>>31*refQ
}

func refPack(dst *portPacked, f *portPoly) {
	*dst = portPacked{}
	for i, v := range f {
		refPut(dst, i, uint32((portEta-int32(v)+refQ)%refQ))
	}
}

func refFast(dst *portPacked, f *portPoly) {
	for i := 0; i < 64; i++ {
		s, d := (*[4]fieldElement)(f[4*i:]), (*[portBits / 2]byte)(dst[portBits/2*i:])
		v3 := uint64(refReduce(portEta + refQ - uint32(s[3])))
		x := uint64(refReduce(portEta+refQ-uint32(s[0]))) |
			uint64(refReduce(portEta+refQ-uint32(s[1])))<<portBits |
			uint64(refReduce(portEta+refQ-uint32(s[2])))<<(2*portBits) | v3<<(3*portBits)
		binary.LittleEndian.PutUint64(d[:], x)
		v3 >>= 64 - 3*portBits
		d[8] = byte(v3)
		d[9] = byte(v3 >> 8)
	}
}

// portValue returns the coefficient that is encoded as v.
func portValue(v uint32) fieldElement { return fieldElement((portEta + refQ - v) % refQ) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) uint32) {
			t.Helper()
			f, dst := golden.New[portPoly](place), golden.New[portPacked](place/2)
			place++
			for i := range f {
				f[i] = portValue(gen(i))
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
		const top = 1<<portBits - 1
		edges := []uint32{0, 1, portEta - 1, portEta, portEta + 1, top - 1, top}
		for _, v := range edges {
			run("constant", func(int) uint32 { return v })
		}
		for k := 0; k < 128; k++ { // a single value, and a single gap, at every position
			run("single", func(i int) uint32 {
				if i%128 == k {
					return top
				}
				return 0
			})
			run("single", func(i int) uint32 {
				if i%128 == k {
					return 0
				}
				return top
			})
		}
		for k := 0; k < 64; k++ {
			run("random", func(int) uint32 { return rng.Uint32() & top })
			run("edges", func(int) uint32 { return edges[rng.Uint32()%uint32(len(edges))] })
		}
		// Coefficients outside the range of the encoding, as in the tests of gmsm.
		wide := []uint32{0, top, top + 1, 2*top + 1, 1 << 22, 1<<22 + 1, 1<<22 - 1, refQ - 1, refQ - 2}
		for _, v := range wide {
			run("wide", func(int) uint32 { return v })
		}
		for k := 0; k < 32; k++ {
			run("wide", func(i int) uint32 {
				if i%32 == k {
					return refQ - 1
				}
				return 0
			})
			run("wide", func(int) uint32 { return rng.Uint32() % refQ })
			run("wide", func(int) uint32 { return wide[rng.Uint32()%uint32(len(wide))] })
		}
	})
}

// TestPortAll encodes many combinations of values.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var f portPoly
		var dst, want portPacked
		for v := 0; v < 1<<portBits; v += 3 {
			for i := range f {
				f[i] = portValue(uint32(v+i*(v|1)) & (1<<portBits - 1))
			}
			im.Fn(&dst[0], &f[0])
			if refFast(&want, &f); dst != want {
				t.Fatalf("%s from %d: %s", im.Name, v, golden.Diff(dst[:], want[:]))
			}
		}
		rng := golden.NewRand(2)
		for k := 0; k < 20000; k++ {
			for i := range f {
				f[i] = fieldElement(rng.Uint32() % refQ)
			}
			im.Fn(&dst[0], &f[0])
			if refFast(&want, &f); dst != want {
				t.Fatalf("%s wide: %s", im.Name, golden.Diff(dst[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	f, dst := new(portPoly), new(portPacked)
	for i := range f {
		f[i] = portValue(rng.Uint32() % (1 << portBits))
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
