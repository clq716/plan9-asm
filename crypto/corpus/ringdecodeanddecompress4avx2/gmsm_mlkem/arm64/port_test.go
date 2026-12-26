//go:build arm64 || plan9_record

package mlkem

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(b *[portSize]byte, f *ringElement)

const (
	portD    = 4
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

func portRun(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, group string, k int, fill func(b []byte)) {
	t.Helper()
	b := golden.New[[portSize]byte](k)
	fill(b[:])
	var want, fast ringElement
	refDecode(&want, b[:])
	refFast(&fast, b[:])
	if want != fast {
		t.Fatalf("%s: the references differ", group)
	}
	f := golden.New[ringElement](k / 2)
	c := rec.Case(im.Name, group, b)
	im.Fn(b, f)
	if d := golden.Diff(f[:], want[:]); d != "" {
		t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
	}
	c.Out(f)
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
			portRun(t, im, rec, fmt.Sprint("random ", k/4), k, func(b []byte) { golden.Fill(rng, b) })
		}
		// Every field value.
		for r := 0; r < max(1, 1<<portD/256); r++ {
			portRun(t, im, rec, "ascending", r, func(b []byte) {
				for i := 0; i < 8*len(b)/portD; i++ {
					put(b, i, (256*r+i)%(1<<portD))
				}
			})
		}
		// One field with all bits set, or all bits set except in one field.
		for at := 0; at < 256; at++ {
			portRun(t, im, rec, fmt.Sprint("single ", at/16), at, func(b []byte) {
				clear(b)
				put(b, at, -1)
			})
			portRun(t, im, rec, fmt.Sprint("hole ", at/16), at+1, func(b []byte) {
				for i := range b {
					b[i] = 0xff
				}
				put(b, at, 0)
			})
		}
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
			im.Fn(&b, &got[0])
			if got[0] != want {
				t.Fatalf("%s first value %d: %s", im.Name, y, golden.Diff(got[0][:], want[:]))
			}
		}
	})
}

var portOther portFn

func BenchmarkPort(b *testing.B) {
	in := make([][portSize]byte, 4)
	out := make([]ringElement, 4)
	for r := range in {
		golden.Fill(golden.NewRand(uint64(r)), in[r][:])
	}
	loop := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&in[i&3], &out[i&3])
		}
	}
	golden.Bench(b, impls, "ring", 512, loop)
	golden.Ref(b, "go", "ring", 512, func(N int) {
		loop(func(b *[portSize]byte, f *ringElement) { refFast(f, b[:]) }, N)
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", "ring", 512, func(N int) { loop(portOther, N) })
	}
}
