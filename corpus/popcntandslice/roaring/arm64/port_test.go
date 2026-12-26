//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s, m []uint64) uint64

func refPopcntAnd(s, m []uint64) (n uint64) {
	m = m[:len(s)]
	for i, x := range s {
		n += uint64(bits.OnesCount64(x & m[i]))
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, s, m []uint64) {
	c := rec.Case(im.Name, group, s, m)
	got := im.Fn(s, m)
	if want := refPopcntAnd(s, m); got != want {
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
			for k := 0; k < 6; k++ {
				s, m := golden.Place[uint64](k, n), golden.Place[uint64](k+k/2, n)
				golden.Fill(rng, s)
				golden.Fill(rng, m)
				switch k {
				case 2: // every bit is set
					for i := range s {
						s[i], m[i] = ^uint64(0), ^uint64(0)
					}
				case 3: // sparse
					for i := range s {
						s[i] = 1 << (s[i] & 63)
					}
				case 4: // no common bit
					for i := range s {
						m[i] &^= s[i]
					}
				case 5: // the same slice twice
					m = s
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), s, m)
			}
		}
	})
}

// TestPortBit sets one common bit in every word position while all other
// positions have bits in only one of the operands.
func TestPortBit(t *testing.T) {
	rec := golden.Open(t, "bit")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 5, 16, 23, 48} {
			for bit := 0; bit < 64*n; bit += 13 {
				s, m := golden.Place[uint64](bit, n), golden.Place[uint64](bit/2, n)
				for i := range s {
					s[i], m[i] = 0x5555555555555555, 0xaaaaaaaaaaaaaaaa
				}
				s[bit/64] |= 1 << (bit % 64)
				m[bit/64] |= 1 << (bit % 64)
				portCheck(t, rec, im, fmt.Sprint("n", n), s, m)
			}
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 4, 15, 64, 1024, 8192} {
		s, m := make([]uint64, n), make([]uint64, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, s)
		golden.Fill(rng, m)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(s, m)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refPopcntAnd(s, m)
			}
		})
	}
}
