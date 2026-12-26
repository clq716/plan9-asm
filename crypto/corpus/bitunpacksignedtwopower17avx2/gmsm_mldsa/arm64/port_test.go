//go:build arm64 || plan9_record

package mldsa

import (
	"encoding/binary"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(b *byte, f *ringElement)

const (
	refQ     = 8380417
	portBits = 18
	portEta  = 1 << (portBits - 1)
)

type portPoly = [256]fieldElement

type portPacked = [32 * portBits]byte

func refReduce(x uint32) uint32 {
	x -= refQ
	return x + x>>31*refQ
}

// refUnpack reads value i bit by bit.
func refUnpack(f *ringElement, b *portPacked) {
	for i := range f {
		v := int32(0)
		for k := 0; k < portBits; k++ {
			p := portBits*i + k
			v |= int32(b[p/8]>>(p%8)&1) << k
		}
		f[i] = fieldElement((portEta - v + refQ) % refQ)
	}
}

func refFast(f *ringElement, b *portPacked) {
	const mask = 1<<portBits - 1
	for i := 0; i < 64; i++ {
		d, s := (*[4]fieldElement)(f[4*i:]), (*[portBits / 2]byte)(b[portBits/2*i:])
		x := binary.LittleEndian.Uint64(s[:])
		y := binary.LittleEndian.Uint32(s[portBits/2-4:]) >> (32 - portBits)
		d[0] = fieldElement(refReduce(portEta + refQ - uint32(x&mask)))
		d[1] = fieldElement(refReduce(portEta + refQ - uint32(x>>portBits&mask)))
		d[2] = fieldElement(refReduce(portEta + refQ - uint32(x>>(2*portBits)&mask)))
		d[3] = fieldElement(refReduce(portEta + refQ - y))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(b *portPacked)) {
			t.Helper()
			b, f := golden.New[portPacked](place), golden.New[ringElement](place/2)
			place++
			gen(b)
			var want, fast ringElement
			refUnpack(&want, b)
			if refFast(&fast, b); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, b[:])
			im.Fn(&b[0], f)
			if d := golden.Diff(f[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(f[:])
		}
		for _, v := range []byte{0, 255} { // all fields 0 and all fields at the maximum
			for k := 0; k < 4; k++ {
				run("constant", func(b *portPacked) {
					for i := range b {
						b[i] = v
					}
				})
			}
			for k := 0; k < 8*portBits; k++ { // one different bit at every position of 8 fields
				run("single bit", func(b *portPacked) {
					for i := range b {
						b[i] = v
					}
					for i := k; i < 8*len(b); i += 8 * portBits {
						b[i/8] ^= 1 << (i % 8)
					}
				})
			}
		}
		for k := 0; k < 64; k++ {
			run("random", func(b *portPacked) { golden.Fill(rng, b[:]) })
			run("edges", func(b *portPacked) { // fields around 2^(portBits-1), where the result wraps
				*b = portPacked{}
				for i := 0; i < 256; i++ {
					v := portEta - 1 + rng.Uint32()%3
					for k := 0; k < portBits; k++ {
						p := portBits*i + k
						b[p/8] |= byte(v>>k&1) << (p % 8)
					}
				}
			})
		}
	})
}

// TestPortAll decodes many random inputs.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		var b portPacked
		var f, want ringElement
		for k := 0; k < 20000; k++ {
			golden.Fill(rng, b[:])
			im.Fn(&b[0], &f)
			if refFast(&want, &b); f != want {
				t.Fatalf("%s: %s", im.Name, golden.Diff(f[:], want[:]))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	in, f := new(portPacked), new(ringElement)
	golden.Fill(golden.NewRand(3), in[:])
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&in[0], f)
		}
	}
	golden.Bench(b, impls, "n=256", 1024, run)
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(f, in)
		}
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", "n=256", 1024, func(N int) { run(portOther, N) })
	}
}
