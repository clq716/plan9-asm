//go:build arm64 || plan9_record

package mlkem

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(out []byte, f *ringElement)

const (
	portD    = 11
	portSize = 256 * portD / 8
)

// refEncode is ByteEncode_d(Compress_d(f)) from FIPS 203: round(2^d*x/3329) mod
// 2^d with ties rounded up, written as a little-endian bit string.
func refEncode(out []byte, f *ringElement) {
	clear(out[:portSize])
	for i, x := range f {
		c := (2*(int(x)<<portD) + 3329) / (2 * 3329)
		for j := 0; j < portD; j++ {
			bit := i*portD + j
			out[bit/8] |= byte(c>>j&1) << (bit % 8)
		}
	}
}

// refFast is the usual scalar code: exact division by multiplication and a 64-bit
// accumulator.
func refFast(out []byte, f *ringElement) {
	_ = out[portSize-1]
	var acc uint64
	var have uint
	at := 0
	for _, x := range f {
		c := uint64(uint32(x)<<portD+1664) * 1290168 >> 32
		acc |= c & (1<<portD - 1) << have
		have += portD
		for have >= 8 {
			out[at] = byte(acc)
			at++
			acc >>= 8
			have -= 8
		}
	}
}

func portRun(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, group string, k int, fill func(i int) int) {
	t.Helper()
	f := golden.New[ringElement](k)
	for i := range f {
		f[i] = fieldElement(fill(i))
	}
	var want, fast [portSize]byte
	refEncode(want[:], f)
	refFast(fast[:], f)
	if want != fast {
		t.Fatalf("%s: the references differ", group)
	}
	out := golden.Place[byte](k/2, portSize)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, f)
	}
	im.Fn(out, f)
	if d := golden.Diff(out, want[:]); d != "" {
		t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
	}
	if rec != nil {
		c.Out(out)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Every value of [0,q) occurs in some lane.
		for r := 0; r < 14; r++ {
			portRun(t, im, rec, fmt.Sprint("ascending ", r), r, func(i int) int { return (256*r + i) % 3329 })
		}
		for k := 0; k < 32; k++ {
			portRun(t, im, rec, fmt.Sprint("random ", k/4), k, func(int) int { return rng.IntN(3329) })
		}
		// The two values around every rounding threshold, mixed.
		for k := 0; k < 32; k++ {
			portRun(t, im, rec, fmt.Sprint("threshold ", k/4), k, func(int) int {
				c := rng.IntN(1<<portD) + 1
				return min(((2*c-1)*3329>>(portD+1))+rng.IntN(2), 3328)
			})
		}
		edges := [...]int{0, 1, 3327, 3328}
		for k := 0; k < 16; k++ {
			portRun(t, im, rec, fmt.Sprint("edge ", k/4), k, func(int) int { return edges[rng.IntN(4)] })
		}
		for k, v := range edges {
			portRun(t, im, rec, "constant", k, func(int) int { return v })
		}
		// One coefficient with all output bits set (3328 would round to 0), others 0.
		ones := (1<<portD - 1) * 3329 >> portD
		for at := 0; at < 256; at++ {
			portRun(t, im, rec, fmt.Sprint("single ", at/16), at, func(i int) int {
				if i == at {
					return ones
				}
				return 0
			})
		}
	})
}

// TestPortAll puts every value of [0,q) into every position.
func TestPortAll(t *testing.T) {
	if testing.Short() {
		t.Skip("covered by samples in TestPort")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var f ringElement
		var want, got [portSize]byte
		for x := 0; x < 3329; x++ {
			for i := range f {
				f[i] = fieldElement((x + i) % 3329)
			}
			refFast(want[:], &f)
			im.Fn(got[:], &f)
			if got != want {
				t.Fatalf("%s first value %d: %s", im.Name, x, golden.Diff(got[:], want[:]))
			}
		}
	})
}

var portOther func(out []byte, f *ringElement)

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(1)
	in := make([]ringElement, 4)
	for r := range in {
		for i := range in[r] {
			in[r][i] = fieldElement(rng.IntN(3329))
		}
	}
	out := make([]byte, 4*portSize)
	loop := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			at := i & 3
			fn(out[at*portSize:(at+1)*portSize], &in[at])
		}
	}
	golden.Bench(b, impls, "ring", 512, loop)
	golden.Ref(b, "go", "ring", 512, func(N int) { loop(refFast, N) })
	if portOther != nil {
		golden.Ref(b, "asm:other", "ring", 512, func(N int) { loop(portOther, N) })
	}
}
