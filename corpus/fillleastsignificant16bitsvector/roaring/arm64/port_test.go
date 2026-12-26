//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(bitmap []uint64, x []uint32, pos int, mask uint32) int

// refFill stores mask + 64*i + bit from x[pos] on for every set bit and stops at
// the first word whose values do not fit.
func refFill(bitmap []uint64, x []uint32, pos int, mask uint32) int {
	for i, w := range bitmap {
		if w != 0 && pos+bits.OnesCount64(w) > len(x) {
			return -1
		}
		for ; w != 0; w &= w - 1 {
			x[pos] = mask + uint32(64*i+bits.TrailingZeros64(w))
			pos++
		}
	}
	return pos
}

// portWords fills s with one of several patterns: k 0 to 6 are random words
// with fewer and fewer bits, 7 is all zero, 8 is all ones, 9 mixes everything.
// 10 to 13 leave one or two words that are not zero, with one bit or about 16.
func portWords(rng *rand.Rand, s []uint64, k int) {
	if k >= 10 {
		clear(s)
		for j := 0; j <= k&1 && len(s) > 0; j++ {
			w := uint64(1) << rng.IntN(64)
			if k >= 12 {
				w = rng.Uint64() & rng.Uint64()
			}
			s[rng.IntN(len(s))] = w
		}
		return
	}
	for i := range s {
		p := k
		if k == 9 {
			p = rng.IntN(9)
		}
		w, ands := rng.Uint64(), 0
		switch p {
		case 0: // 32 bits
		case 1: // 4 bits
			ands = 3
		case 2: // 2 bits
			ands = 4
		case 3: // 1 bit
			ands = 5
		case 4: // 0.5 bits
			ands = 6
		case 5, 6: // 0.25 and 0.03 bits
			w = 1 << (w & 63)
			if rng.IntN(p*32-156) != 0 {
				w = 0
			}
		case 7:
			w = 0
		case 8:
			w = ^uint64(0)
		}
		for ; ands > 0; ands-- {
			w &= rng.Uint64()
		}
		s[i] = w
	}
}

func portCount(s []uint64) (n int) {
	for _, w := range s {
		n += bits.OnesCount64(w)
	}
	return n
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(34, 47, 64, 100, 300, 1024, 1030) {
			for k := 0; k < 14; k++ {
				a := golden.Place[uint64](k, n)
				portWords(rng, a, k)
				total := portCount(a)
				// Exactly as many values as needed, more, one less, any smaller number,
				// and a position beyond the end of x.
				for r, room := range []int{total, total + 1 + rng.IntN(20), total - 1, rng.IntN(total + 1), -1 - rng.IntN(9)} {
					if room < 0 && r < 4 || n > 60 && r > 0 && r != 1+k%4 {
						continue
					}
					pos := max(rng.IntN(5), -room)
					x := golden.Place[uint32](k+r, pos+room)
					mask := rng.Uint32()
					if k%2 == 0 { // the values wrap around
						mask = -uint32(rng.IntN(64*n + 1))
					}
					want := slices.Clone(x)
					end := refFill(a, want, pos, mask)
					c := rec.Case(im.Name, fmt.Sprint("n", n), a, x, pos, mask)
					got := im.Fn(a, x, pos, mask)
					if got != end {
						t.Fatalf("%s n=%d k=%d pos=%d room=%d for %d: got %v want %v", im.Name, n, k, pos, room, total, got, end)
					}
					if d := golden.Diff(x, want); d != "" {
						t.Fatalf("%s n=%d k=%d pos=%d room=%d for %d: %s", im.Name, n, k, pos, room, total, d)
					}
					c.Out(got, x)
				}
			}
		}
	})
}

func portDensity(rng *rand.Rand, s []uint64, p float64) {
	for i := range s {
		s[i] = 0
		for j := 0; j < 64; j++ {
			if rng.Float64() < p {
				s[i] |= 1 << j
			}
		}
	}
}

// The inputs change from call to call, otherwise the branch predictor learns
// the positions of the bits.
func BenchmarkPort(b *testing.B) {
	for _, c := range []struct {
		label string
		n     int
		p     float64
	}{
		{"n=1/bits=50%", 1, 0.5}, {"n=8/bits=50%", 8, 0.5}, {"n=1024/bits=0.2%", 1024, 0.002}, {"n=1024/bits=0.8%", 1024, 0.008}, {"n=1024/bits=2%", 1024, 0.02},
		{"n=1024/bits=5%", 1024, 0.05}, {"n=1024/bits=14%", 1024, 0.14}, {"n=1024/bits=50%", 1024, 0.5},
	} {
		rng := golden.NewRand(1)
		var in [32][]uint64
		values := make([]uint32, 64*c.n)
		for i := range in {
			in[i] = make([]uint64, c.n)
			portDensity(rng, in[i], c.p)
		}
		golden.Bench(b, impls, c.label, 8*c.n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				p := &in[i%len(in)]
				fn(*p, values, 0, 1<<16)
			}
		})
		golden.Ref(b, "go", c.label, 8*c.n, func(N int) {
			for i := 0; i < N; i++ {
				p := &in[i%len(in)]
				refFill(*p, values, 0, 1<<16)
			}
		})
	}
}
