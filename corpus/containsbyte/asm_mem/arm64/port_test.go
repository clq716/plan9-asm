//go:build arm64 || plan9_record

package mem

import (
	"bytes"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(haystack []byte, needle byte) bool

func refContainsByte(haystack []byte, needle byte) bool {
	for _, b := range haystack {
		if b == needle {
			return true
		}
	}
	return false
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte, needle byte) {
	c := rec.Case(im.Name, group, x, needle)
	got := im.Fn(x, needle)
	if want := refContainsByte(x, needle); got != want {
		t.Fatalf("%s %s needle=%#x: got %v want %v", im.Name, group, needle, got, want)
	}
	c.Out(got)
}

// portWithout fills x with bytes other than needle, a third of them one bit or one off.
func portWithout(x []byte, needle byte, next func() uint32) {
	for i := range x {
		r := next()
		switch b := byte(r); {
		case r>>8%6 == 0:
			x[i] = needle ^ 1<<(b&7)
		case r>>8%6 == 1:
			x[i] = needle + 1 - b&2
		case b == needle:
			x[i] = ^needle
		default:
			x[i] = b
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(270, 511, 512, 513, 1000, 4097) {
			for k := 0; k < 5; k++ {
				needle := byte(rng.Uint32())
				if k == 1 {
					needle = []byte{0, 0x7f, 0x80, 0xff}[n%4]
				}
				// the bytes around x hold the needle, they must not count
				buf := golden.Place[byte](k, n+4)
				for i := range buf {
					buf[i] = needle
				}
				x := buf[k&2 : n+k&2]
				if k == 3 {
					x = golden.Place[byte](n, n)
				}
				portWithout(x, needle, rng.Uint32)
				if n > 0 && k == 4 {
					for j := 0; j < 1+n/8; j++ {
						x[rng.IntN(n)] = needle
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x, needle)
			}
		}
	})
}

// TestPortPosition puts the only match at every position.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{1, 2, 3, 4, 7, 8, 13, 16, 27, 32, 57, 64, 100, 128, 200, 256, 300, 600} {
			x, needle := golden.Place[byte](n/4, n), byte(rng.Uint32())
			portWithout(x, needle, rng.Uint32)
			for pos := range x {
				old := x[pos]
				x[pos] = needle
				portCheck(t, rec, im, fmt.Sprint("n", n), x, needle)
				x[pos] = old
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 31, 100, 256, 1024, 65536} {
		x := make([]byte, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if fn(x, 1) {
					portSink++
				}
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				if refContainsByte(x, 1) {
					portSink++
				}
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				if bytes.IndexByte(x, 1) >= 0 {
					portSink++
				}
			}
		})
	}
}
