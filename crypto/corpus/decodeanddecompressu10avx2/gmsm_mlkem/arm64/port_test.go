//go:build arm64 || plan9_record

package mlkem

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst []ringElement, c []byte)

const (
	portD    = 10
	portSize = 256 * portD / 8
)

// refDecode is Decompress_d(ByteDecode_d(b)) from FIPS 203: every d-bit field y
// of the little-endian bit string becomes round(3329*y/2^d) with ties rounded up.
func refDecode(f *ringElement, b []byte) {
	for i := range f {
		y := 0
		for j := 0; j < portD; j++ {
			bit := i*portD + j
			y |= int(b[bit/8]>>(bit%8)&1) << j
		}
		f[i] = fieldElement((2*3329*y + 1<<portD) >> (portD + 1))
	}
}

// refFast is the usual scalar code with a 64-bit accumulator.
func refFast(f *ringElement, b []byte) {
	b = b[:portSize]
	var acc uint64
	var have uint
	at := 0
	for i := range f {
		for have < portD {
			acc |= uint64(b[at]) << have
			at++
			have += 8
		}
		f[i] = fieldElement((uint32(acc&(1<<portD-1))*3329 + 1<<(portD-1)) >> portD)
		acc >>= portD
		have -= portD
	}
}

func portRun(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, group string, k, rings int, fill func(b []byte)) {
	t.Helper()
	b := golden.Place[byte](k, rings*portSize)
	fill(b)
	want := make([]ringElement, rings)
	for r := range want {
		var fast ringElement
		refDecode(&want[r], b[r*portSize:])
		refFast(&fast, b[r*portSize:])
		if want[r] != fast {
			t.Fatalf("%s: the references differ", group)
		}
	}
	dst := golden.Place[ringElement](k/2, rings)
	c := rec.Case(im.Name, group, b)
	im.Fn(dst, b)
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s %s k=%d rings=%d: %s", im.Name, group, k, rings, d)
	}
	c.Out(dst)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// put writes field i of the bit string.
		put := func(b []byte, i, y int) {
			for j := 0; j < portD; j++ {
				bit := i*portD + j
				b[bit/8] = b[bit/8]&^(1<<(bit%8)) | byte(y>>j&1)<<(bit%8)
			}
		}
		for k := 0; k < 48; k++ {
			portRun(t, im, rec, fmt.Sprint("random ", k/4), k, 1, func(b []byte) { golden.Fill(rng, b) })
		}
		// Every field value.
		for r := 0; r < max(1, 1<<portD/256); r++ {
			portRun(t, im, rec, "ascending", r, 1, func(b []byte) {
				for i := 0; i < 8*len(b)/portD; i++ {
					put(b, i, (256*r+i)%(1<<portD))
				}
			})
		}
		// One field with all bits set, or all bits set except in one field.
		for at := 0; at < 256; at++ {
			portRun(t, im, rec, fmt.Sprint("single ", at/16), at, 1, func(b []byte) {
				clear(b)
				put(b, at, -1)
			})
			portRun(t, im, rec, fmt.Sprint("hole ", at/16), at+1, 1, func(b []byte) {
				for i := range b {
					b[i] = 0xff
				}
				put(b, at, 0)
			})
		}
		// len(dst) decides; c may be longer.
		for rings := 0; rings <= 5; rings++ {
			for k := 0; k < 4; k++ {
				portRun(t, im, rec, fmt.Sprint("rings ", rings), k, rings, func(b []byte) { golden.Fill(rng, b) })
			}
		}
		b, dst := golden.Buf[byte](3*portSize+7), golden.Buf[ringElement](2)
		golden.Fill(rng, b)
		want := make([]ringElement, 2)
		refAll(want, b)
		c := rec.Case(im.Name, "long c", b)
		im.Fn(dst, b)
		if d := golden.Diff(dst, want); d != "" {
			t.Fatalf("%s long c: %s", im.Name, d)
		}
		c.Out(dst)
	})
}

// TestPortAll puts every field value into every position.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip("covered by samples in TestPort")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var b [portSize]byte
		var want ringElement
		got := make([]ringElement, 1)
		for y := 0; y < 1<<portD; y++ {
			clear(b[:])
			for i := 0; i < 256; i++ {
				v := (y + i) & (1<<portD - 1)
				for j := 0; j < portD; j++ {
					b[(i*portD+j)/8] |= byte(v>>j&1) << ((i*portD + j) % 8)
				}
			}
			refFast(&want, b[:])
			im.Fn(got, b[:])
			if got[0] != want {
				t.Fatalf("%s first value %d: %s", im.Name, y, golden.Diff(got[0][:], want[:]))
			}
		}
	})
}

var portOther portFn

func refAll(dst []ringElement, c []byte) {
	for r := range dst {
		refFast(&dst[r], c[r*portSize:])
	}
}

func BenchmarkPort(b *testing.B) {
	for _, rings := range []int{1, 3, 4} {
		in := make([]byte, rings*portSize)
		golden.Fill(golden.NewRand(1), in)
		out := make([]ringElement, rings)
		label := fmt.Sprint("rings=", rings)
		loop := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(out, in)
			}
		}
		golden.Bench(b, impls, label, 512*rings, loop)
		golden.Ref(b, "go", label, 512*rings, func(N int) { loop(refAll, N) })
		if portOther != nil {
			golden.Ref(b, "asm:other", label, 512*rings, func(N int) { loop(portOther, N) })
		}
	}
}
