//go:build arm64 || plan9_record

// Origin: goOrder, goAscending and goDescending from parquet-go/parquet-go, order_purego.go (Apache-2.0).

package parquet

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portElem = float32

type portFn = func(data []portElem) int

// refOrder follows the definition pair by pair.
func refOrder(data []portElem) int {
	up, down := len(data) > 1, len(data) > 1
	for i := 1; i < len(data); i++ {
		if data[i-1] > data[i] {
			up = false
		}
		if !(data[i-1] >= data[i]) {
			down = false
		}
	}
	switch {
	case up:
		return 1
	case down:
		return -1
	}
	return 0
}

// portFill gives random values, zeros of both signs, infinities, subnormals and
// the largest finite values, but no NaN.
func portFill(rng *rand.Rand, d []portElem) {
	golden.FillF32(rng, d, true)
	for i := range d {
		if d[i] != d[i] {
			d[i] = 1.5
		}
	}
}

// portSteps returns pairs of different values, close together and far apart.
func portSteps() [][2]portElem {
	inf, tiny := portElem(math.Inf(1)), portElem(math.SmallestNonzeroFloat32)
	return [][2]portElem{{-inf, inf}, {4, 5}, {-tiny, 0}, {0, tiny}, {math.MaxFloat32, inf}}
}

// portOverread is the block length of the AVX-512 code: if len(data) is a
// multiple of it, that code also compares the element behind the slice.
const portOverread = 240

func TestPort(t *testing.T) {
	rec, recScalar := golden.Open(t, "port"), golden.Open(t, "overread")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(100, 129, 255, 256, 257, 511, portOverread, 2*portOverread) {
			rng := golden.NewRand(uint64(n))
			r := rec
			if n > 0 && n%portOverread == 0 {
				if im.Name == "avx512" {
					continue
				}
				r = recScalar
			}
			for k := 0; k < 14; k++ {
				d := golden.Place[portElem](k, n)
				portFill(rng, d)
				// Pairs of equal neighbours are frequent in k = 2, 3, 10, 11.
				if k%4 >= 2 {
					for i := range d {
						d[i] = portElem(rng.IntN(8)) - 4
					}
				}
				slices.Sort(d)
				at := 0
				if n > 0 {
					at = rng.IntN(n)
				}
				switch {
				case k >= 12: // unsorted
					portFill(rng, d)
				case k >= 8: // constant, then one step at a random place
					for i := range d {
						d[i] = d[at]
					}
					if k >= 10 && n > 0 {
						d[at]++
					}
				case k >= 4 && n > 0: // one value out of order
					d[at] = d[rng.IntN(n)]
				}
				if k%8 == 1 || k%8 == 2 || k%8 == 4 || k%8 == 7 {
					slices.Reverse(d)
				}
				want := refOrder(d)
				c := r.Case(im.Name, fmt.Sprint("n", n), d)
				got := im.Fn(d)
				if got != want {
					t.Fatalf("%s n=%d k=%d: got %d want %d", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortPosition has one step at every single pair in turn, up and down, and
// then a second one at the end that goes back.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{2, 3, 4, 5, 6, 8, 9, 10, 17, 32, 33, 34, 41} {
			d := golden.Buf[portElem](n)
			for at := 1; at < n; at++ {
				for _, v := range portSteps() {
					for k := 0; k < 4; k++ {
						for i := range d {
							d[i] = v[k%2]
							if i >= at {
								d[i] = v[1-k%2]
							}
						}
						if k >= 2 {
							d[n-1] = v[k%2]
						}
						if got, want := im.Fn(d), refOrder(d); got != want {
							t.Fatalf("%s n=%d step at %d of %v k=%d: got %d want %d", im.Name, n, at, v, k, got, want)
						}
					}
				}
			}
		}
	})
}

// TestPortJoin has exactly one pair in the wrong order, at every place, for all
// alignments of a slice that is just long enough for the unrolled loop.
func TestPortJoin(t *testing.T) {
	w := 32 / int(unsafe.Sizeof(portElem(0)))
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for n := 6 * w; n < 7*w+3; n++ {
			d := golden.Buf[portElem](n)
			for at := 1; at < n; at++ {
				for down := 0; down < 2; down++ {
					for i := range d {
						d[i] = portElem(2 * i)
					}
					d[at-1], d[at] = d[at], d[at-1]
					if down == 1 {
						slices.Reverse(d)
					}
					if got := im.Fn(d); got != 0 {
						t.Fatalf("%s n=%d at=%d down=%d: got %d want 0", im.Name, n, at, down, got)
					}
				}
			}
		}
	})
}

// TestPortNaN has one or more NaN in sorted data. The AVX-512 code treats them
// differently, therefore only the scalar path of the original is recorded.
func TestPortNaN(t *testing.T) {
	rec := golden.Open(t, "nan")
	nan := portElem(math.NaN())
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		if im.Name == "avx512" {
			return
		}
		rng := golden.NewRand(3)
		for _, n := range golden.Lens(20, 39, 40, 41, 60, 75, 90) {
			for at := 0; at < n; at++ {
				for k := 0; k < 4; k++ {
					d := golden.Place[portElem](at, n)
					for i := range d {
						d[i] = portElem(i / 2)
					}
					if k%2 == 1 {
						slices.Reverse(d)
					}
					d[at] = nan
					if k >= 2 { // more of them, and one value that breaks the order
						d[rng.IntN(n)] = nan
						d[rng.IntN(n)]++
					}
					want := refOrder(d)
					c := rec.Case(im.Name, fmt.Sprint("n", n), d)
					got := im.Fn(d)
					if got != want {
						t.Fatalf("%s n=%d NaN at %d k=%d: got %d want %d", im.Name, n, at, k, got, want)
					}
					c.Out(got)
				}
			}
		}
	})
}

var portSink int

// goOrder is the plain Go version of the original project.
func goOrder(data []portElem) int {
	if len(data) > 1 {
		if goAscending(data) {
			return +1
		}
		if goDescending(data) {
			return -1
		}
	}
	return 0
}

func goAscending(data []portElem) bool {
	for i := len(data) - 1; i > 0; i-- {
		if data[i-1] > data[i] {
			return false
		}
	}
	return true
}

func goDescending(data []portElem) bool {
	for i := len(data) - 1; i > 0; i-- {
		if data[i-1] < data[i] {
			return false
		}
	}
	return true
}

func BenchmarkPort(b *testing.B) {
	for _, kind := range []string{"up", "down", "random"} {
		for _, n := range []int{4, 15, 64, 1024, 65536} {
			if kind != "up" && n != 15 && n != 1024 {
				continue
			}
			// Several inputs, so that random data does not always end at the same pair.
			var ds [64][]portElem
			rng := golden.NewRand(2)
			for j := range ds {
				if j > 0 && n > 1024 {
					ds[j] = ds[0]
					continue
				}
				d := make([]portElem, n)
				portFill(rng, d)
				if kind != "random" {
					slices.Sort(d)
				}
				if kind == "down" {
					slices.Reverse(d)
				}
				ds[j] = d
			}
			if kind != "random" {
				for j := range ds {
					ds[j] = ds[0]
				}
			}
			label, bytes := fmt.Sprintf("%s/n=%d", kind, n), n*int(unsafe.Sizeof(ds[0][0]))
			golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					portSink += fn(ds[i%64])
				}
			})
			golden.Ref(b, "go", label, bytes, func(N int) {
				for i := 0; i < N; i++ {
					portSink += goOrder(ds[i%64])
				}
			})
		}
	}
}
