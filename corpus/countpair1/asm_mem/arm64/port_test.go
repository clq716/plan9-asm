//go:build arm64 || plan9_record

package mem

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func([]byte) int

func refCountPair1(b []byte) (n int) {
	for i := 1; i < len(b); i++ {
		if b[i-1] == b[i] {
			n++
		}
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) {
	c := rec.Case(im.Name, group, x)
	got := im.Fn(x)
	if want := refCountPair1(x); got != want {
		t.Fatalf("%s %s n=%d: got %d want %d", im.Name, group, len(x), got, want)
	}
	c.Out(got)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// 16321 all equal bytes fill 255 blocks of 64 pairs, the most a byte lane can count
		for _, n := range golden.Lens(200, 255, 256, 257, 258, 385, 513, 1000, 4097, 16320, 16321, 16322, 16385, 16386, 40000) {
			for k := 0; k < 6; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				switch k {
				case 1, 2: // a value and its complement, about half of the pairs are equal
					for i := range x {
						x[i] = 0x5a ^ -(x[i] & 1)
					}
				case 3, 4: // every pair is equal
					for i := range x {
						x[i] = 0xa5
					}
				case 5: // neighbours differ in one bit, except for the last pair
					for i := range x {
						x[i] = byte(i&1) << (n % 8)
					}
					if n > 1 {
						x[n-1] = x[n-2]
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x)
			}
		}
	})
}

// TestPortFirst runs through all values of the first byte, which has no neighbour before it.
func TestPortFirst(t *testing.T) {
	rec := golden.Open(t, "first")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for first := 0; first < 256; first++ {
			for _, n := range []int{20, 40, 70, 300} {
				x := golden.Place[byte](first, n)
				for i := range x {
					x[i] = byte(first + i)
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x)
			}
		}
	})
}

// TestPortPosition puts the only equal pair, and the only unequal one, at every position.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{18, 34, 66, 100, 130, 200, 259} {
			for pos := 1; pos < n; pos++ {
				one, other := golden.Place[byte](pos, n), golden.Place[byte](pos+1, n)
				for i := range one {
					one[i], other[i] = byte(i), 0
					if i >= pos {
						one[i], other[i] = byte(i-1), 1
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), one)
				portCheck(t, rec, im, fmt.Sprint("n", n), other)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 32, 100, 256, 1024, 65536} {
		x := make([]byte, n)
		for i := range x {
			x[i] = byte(i)
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refCountPair1(x)
			}
		})
	}
}
