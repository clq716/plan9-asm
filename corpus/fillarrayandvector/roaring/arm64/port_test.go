//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(container []uint16, bitmap1, bitmap2 []uint64) bool

// refFillArray appends the positions of the set bits word by word and stops at
// the first word whose values do not fit.
func refFillArray(container []uint16, bitmap1, bitmap2 []uint64) bool {
	pos := 0
	for i, w := range bitmap1 {
		w &= bitmap2[i]
		if pos+bits.OnesCount64(w) > len(container) {
			return false
		}
		for ; w != 0; w &= w - 1 {
			container[pos] = uint16(64*i + bits.TrailingZeros64(w))
			pos++
		}
	}
	return true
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
				a, b := golden.Place[uint64](k, n), golden.Place[uint64](k/2, n+k%3)
				portWords(rng, a, k)
				golden.Fill(rng, b)
				if k >= 10 { // b is all ones: a word that is not loaded would keep the zero of an empty group
					for i := range b {
						b[i] = ^uint64(0)
					}
					if n%2 == 0 { // the same with the pattern in b
						for i := range a {
							a[i], b[i] = b[i], a[i]
						}
					}
				} else if rng.IntN(4) != 0 { // the result has pattern k, otherwise it is left to chance
					for i, x := range a {
						a[i], b[i] = x|b[i], x|^b[i]
					}
				}
				total := 0
				for i, w := range a {
					total += bits.OnesCount64(w & b[i])
				}
				// Exactly as many values as needed, more, one less, any smaller number.
				for r, size := range []int{total, total + 1 + rng.IntN(20), total - 1, rng.IntN(total + 1)} {
					if size < 0 || n > 60 && r > 0 && r != 1+k%3 {
						continue
					}
					container := golden.Place[uint16](k+r, size)
					want := slices.Clone(container)
					ok := refFillArray(want, a, b)
					c := rec.Case(im.Name, fmt.Sprint("n", n), container, a, b)
					got := im.Fn(container, a, b)
					if b := *(*byte)(unsafe.Pointer(&got)); b > 1 {
						t.Fatalf("%s n=%d: the result is the byte %#x, not a bool", im.Name, n, b)
					}
					if got != ok {
						t.Fatalf("%s n=%d k=%d size=%d of %d: got %v want %v", im.Name, n, k, size, total, got, ok)
					}
					if d := golden.Diff(container, want); d != "" {
						t.Fatalf("%s n=%d k=%d size=%d of %d: %s", im.Name, n, k, size, total, d)
					}
					c.Out(got, container)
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
		{"n=1024/bits=5%", 1024, 0.05}, {"n=1024/bits=50%", 1024, 0.5},
	} {
		rng := golden.NewRand(1)
		var in [32]struct {
			x, y      []uint64
			container []uint16
		}
		values := make([]uint16, 64*c.n)
		for i := range in {
			x, y := make([]uint64, c.n), make([]uint64, c.n)
			portDensity(rng, x, c.p)
			golden.Fill(rng, y)
			in[i].container = values[:portCount(x)]
			for i := range x { // the result has the density c.p
				x[i], y[i] = x[i]|y[i], x[i]|^y[i]
			}
			in[i].x, in[i].y = x, y
		}
		golden.Bench(b, impls, c.label, 8*c.n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				p := &in[i%len(in)]
				fn(p.container, p.x, p.y)
			}
		})
		golden.Ref(b, "go", c.label, 8*c.n, func(N int) {
			for i := 0; i < N; i++ {
				p := &in[i%len(in)]
				refFillArray(p.container, p.x, p.y)
			}
		})
	}
}
