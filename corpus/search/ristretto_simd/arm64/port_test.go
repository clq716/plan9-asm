//go:build arm64 || plan9_record

package simd

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(xs []uint64, k uint64) int16

// refSearch is the documented loop: the words at even positions are the keys.
func refSearch(xs []uint64, k uint64) int16 {
	for i := 0; i < len(xs); i += 2 {
		if xs[i] >= k {
			return int16(i / 2)
		}
	}
	return int16(len(xs) / 2)
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, xs []uint64, k uint64) {
	t.Helper()
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, xs, k)
	}
	got := im.Fn(xs, k)
	if want := refSearch(xs, k); got != want {
		t.Fatalf("%s %s len=%d k=%#x: got %d want %d", im.Name, group, len(xs), k, got, want)
	}
	if c != nil {
		c.Out(got)
	}
}

// portKeys returns n words whose even ones are below k and whose odd ones, the
// values, are mostly not.
func portKeys(rng *rand.Rand, place, n int, k uint64) []uint64 {
	xs := golden.Place[uint64](place, n)
	for i := range xs {
		switch {
		case i%2 == 1:
			xs[i] = rng.Uint64() | 1<<63
		case i%6 == 0:
			xs[i] = k - 1
		default:
			xs[i] = rng.Uint64N(k)
		}
	}
	return xs
}

// Upstream always passes whole groups of four pairs.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 8; n <= 128; n += 8 {
			group := fmt.Sprint("n", n)
			limits := []uint64{1, 1 << 31, 1 << 63, 1<<63 + 1, math.MaxUint64, rng.Uint64() | 1<<40}
			for j, k := range limits {
				portCheck(t, rec, im, group, portKeys(rng, j, n, k), k) // no hit
			}
			for pos := 0; pos < n; pos += 2 { // the first hit at every position
				k := limits[rng.IntN(len(limits))]
				xs := portKeys(rng, pos/2, n, k)
				xs[pos] = k
				if pos%4 == 0 {
					xs[pos] = math.MaxUint64
				}
				for i := pos + 2; i < n; i += 2 { // later keys are unsorted
					xs[i] = rng.Uint64()
				}
				portCheck(t, rec, im, group, xs, k)
			}
			portCheck(t, rec, im, group, portKeys(rng, n, n, 5), 0) // everything matches
		}
		// Sorted keys, as in a node of the tree.
		for i := 0; i < 60; i++ {
			xs := golden.Place[uint64](i, 512)
			for j := range xs {
				xs[j] = uint64(j&^1) * 3
			}
			portCheck(t, rec, im, "sorted", xs, uint64(rng.IntN(1600)))
		}
	})
}

// TestPortInt16 has results beyond the range of int16, which are truncated.
func TestPortInt16(t *testing.T) {
	rec := golden.Open(t, "int16")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		xs := golden.Buf[uint64](1<<17 + 80)
		clear(xs)
		xs[1<<16+20] = 7
		xs[1<<17+20] = 9
		for k := uint64(7); k <= 11; k += 2 {
			portCheck(t, rec, im, "long", xs, k)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 32, 128, 512} {
		rng := golden.NewRand(1)
		xs, ks := make([]uint64, n), make([]uint64, 32768)
		for i := range xs {
			xs[i] = uint64(i&^1) * 5
		}
		for i := range ks {
			ks[i] = rng.Uint64N(uint64(n*5 + 4))
		}
		for _, hit := range []bool{true, false} {
			label := fmt.Sprintf("n=%d-hit=%v", n, hit)
			if !hit {
				for i := range ks {
					ks[i] = math.MaxUint64
				}
			}
			golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					portSink += fn(xs, ks[i&32767])
				}
			})
			golden.Ref(b, "go", label, 8*n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += refSearch(xs, ks[i&32767])
				}
			})
		}
	}
}

var portSink int16
