//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s []uint64) uint64

func refPopcnt(s []uint64) (n uint64) {
	for _, x := range s {
		n += uint64(bits.OnesCount64(x))
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, s []uint64) {
	c := rec.Case(im.Name, group, s)
	got := im.Fn(s)
	if want := refPopcnt(s); got != want {
		t.Fatalf("%s %s: got %d want %d", im.Name, group, got, want)
	}
	c.Out(got)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// up to 10000 words of ones, enough to overflow byte and halfword counters
		for _, n := range golden.Lens(70, 127, 128, 129, 239, 240, 241, 255, 256, 257, 495, 496, 1000, 1024, 4097, 8209, 10000) {
			for k := 0; k < 4; k++ {
				s := golden.Place[uint64](k, n)
				golden.Fill(rng, s)
				switch k {
				case 2: // every bit is set
					for i := range s {
						s[i] = ^uint64(0)
					}
				case 3: // sparse
					for i := range s {
						s[i] = 1 << (s[i] & 63)
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), s)
			}
		}
	})
}

// TestPortBit sets one bit at a time while all other bits are clear.
func TestPortBit(t *testing.T) {
	rec := golden.Open(t, "bit")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 5, 16, 23, 48} {
			for bit := 0; bit < 64*n; bit += 13 {
				s := golden.Place[uint64](bit, n)
				for i := range s {
					s[i] = 0
				}
				s[bit/64] = 1 << (bit % 64)
				portCheck(t, rec, im, fmt.Sprint("n", n), s)
			}
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 4, 15, 64, 1024, 8192} {
		s := make([]uint64, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, s)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(s)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refPopcnt(s)
			}
		})
	}
}
