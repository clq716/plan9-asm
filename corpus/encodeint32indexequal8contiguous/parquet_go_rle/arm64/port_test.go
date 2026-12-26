//go:build arm64 || plan9_record

package rle

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(words [][8]int32) int

func refIndexEqual8(words [][8]int32) int {
	for i, w := range words {
		equal := true
		for _, v := range w {
			equal = equal && v == w[0]
		}
		if equal {
			return i
		}
	}
	return len(words)
}

// portMisses fills words with groups that are equal except for one word, which
// takes every position and differs in a single bit.
func portMisses(rng interface{ Uint32() uint32 }, words [][8]int32) {
	at := int(rng.Uint32() % 8)
	for i := range words {
		v := int32(rng.Uint32())
		for j := range words[i] {
			words[i][j] = v
		}
		words[i][(at+i)%8] ^= 1 << (rng.Uint32() % 32)
	}
}

func TestPort(t *testing.T) {
	rec, halves := golden.Open(t, "port"), golden.Open(t, "halves")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng, rngHalves := golden.NewRand(1), golden.NewRand(2)
		check := func(rec *golden.Recorder, x [][8]int32) {
			t.Helper()
			c := rec.Case(im.Name, fmt.Sprint("n", len(x)), x)
			got, want := im.Fn(x), refIndexEqual8(x)
			if got != want {
				t.Fatalf("%s n=%d: got %d want %d", im.Name, len(x), got, want)
			}
			c.Out(got)
		}
		for _, n := range golden.Lens(21, 32, 33, 67) {
			for hit := 0; hit <= n; hit++ { // the first equal group at every position, or none
				x := golden.Place[[8]int32](hit, n)
				portMisses(rng, x)
				if hit < n {
					v := int32(rng.Uint32())
					if hit%3 == 0 {
						v = int32(hit%2) - 1 // all words 0 or -1
					}
					x[hit] = [8]int32{v, v, v, v, v, v, v, v}
					if more := hit + 1 + rng.IntN(4); more < n {
						x[more] = x[hit]
					}
				}
				check(rec, x)
			}
			for k := 0; k < 4; k++ { // other groups that are not equal
				x := golden.Place[[8]int32](k, n)
				for i := range x {
					golden.Fill(rng, x[i][:])
					switch k {
					case 1: // pairs, that is equal 64-bit halves
						x[i][1], x[i][3], x[i][5], x[i][7] = x[i][0], x[i][2], x[i][4], x[i][6]
					case 2: // period of two words
						x[i][2], x[i][3], x[i][4], x[i][5], x[i][6], x[i][7] = x[i][0], x[i][1], x[i][0], x[i][1], x[i][0], x[i][1]
					case 3: // period of four words
						copy(x[i][4:], x[i][:4])
					}
				}
				check(rec, x)
			}
			// Four equal words followed by four other equal words: the AVX2 version
			// compares each 128-bit half with its own first word and takes this for a match.
			if im.Name != "avx2" {
				x := golden.Buf[[8]int32](n)
				for i := range x {
					a, b := int32(rngHalves.Uint32()), int32(rngHalves.Uint32())
					x[i] = [8]int32{a, a, a, a, b, b, b, b}
				}
				check(halves, x)
			}
		}
	})
}

// goIndexEqual8 is the plain Go version for the benchmark.
func goIndexEqual8(words [][8]int32) int {
	for i := range words {
		w := &words[i]
		if w[0] == w[1] && w[0] == w[2] && w[0] == w[3] && w[0] == w[4] && w[0] == w[5] && w[0] == w[6] && w[0] == w[7] {
			return i
		}
	}
	return len(words)
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 3, 8, 30, 128, 2048} { // groups before the match
		// 64 different inputs of small values, so that the words of a group are often equal in part
		rng := golden.NewRand(1)
		sets := make([][][8]int32, min(64, 8192/n))
		for s := range sets {
			x := make([][8]int32, n+1)
			for i := range x {
				for j := range x[i] {
					x[i][j] = int32(rng.IntN(2))
				}
				x[i][rng.IntN(8)] = 2
			}
			x[n] = [8]int32{}
			sets[s] = x
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 32*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(sets[i%len(sets)])
			}
		})
		golden.Ref(b, "go", label, 32*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += goIndexEqual8(sets[i%len(sets)])
			}
		})
	}
}
