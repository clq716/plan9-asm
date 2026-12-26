//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portElem = float64

type portFn = func(dict []portElem, indexes []int32) (min, max portElem, err errno)

// refBounds follows the definition. NaN values are skipped; if there is nothing
// else, the first one is the result. The bounds are zero if an index is invalid.
func refBounds(dict []portElem, indexes []int32) (min, max portElem, err errno) {
	for _, p := range indexes {
		if p < 0 || int(p) >= len(dict) {
			return 0, 0, 1
		}
	}
	found := false
	for i, p := range indexes {
		v := dict[p]
		if i == 0 {
			min, max = v, v
		}
		if v != v {
			continue
		}
		if !found {
			min, max, found = v, v, true
		}
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, 0
}

// portFill fills the dictionary. Kind 0 is random; 1 and 2 have only large and
// only small values, 3 and 4 one single value, the largest and the smallest; 5
// and 6 contain special values and NaN, also signalling ones, and 7 is all NaN.
func portFill(rng *rand.Rand, d []portElem, kind int) {
	golden.FillF64(rng, d, kind >= 5)
	for i := range d {
		nan := math.Float64frombits(0x7ff0000000000001 | uint64(rng.IntN(2))<<51)
		switch kind {
		case 1:
			d[i] = math.MaxFloat64 / portElem(1+rng.IntN(100))
		case 2:
			d[i] = -math.MaxFloat64 / portElem(1+rng.IntN(100))
		case 3:
			d[i] = portElem(math.Inf(1))
		case 4:
			d[i] = portElem(math.Inf(-1))
		case 5, 6:
			if rng.IntN(3) == 0 {
				d[i] = nan
			}
		case 7:
			d[i] = nan
		}
	}
}

// portCall hides what is unspecified: the bounds after an error and the sign of
// a zero result.
func portCall(fn portFn, dict []portElem, indexes []int32) (min, max portElem, err errno) {
	min, max, err = fn(dict, indexes)
	if err != 0 || min == 0 {
		min = 0
	}
	if err != 0 || max == 0 {
		max = 0
	}
	return min, max, err
}

// portSame also accepts two NaN.
func portSame(a, b portElem) bool { return a == b || a != a && b != b }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(70, 95, 96, 97, 128, 300) {
			for k := 0; k < 8+4; k++ {
				size := 1 + rng.IntN(80)
				dict, indexes := golden.Place[portElem](k, size), golden.Place[int32](k/2, n)
				portFill(rng, dict, k)
				for i := range indexes {
					indexes[i] = int32(rng.IntN(size))
				}
				if n > 0 && k >= 8 { // one bad index
					indexes[rng.IntN(n)] = []int32{int32(size), int32(size) + 1, -1, -1 << 31}[k-8]
				}
				wantMin, wantMax, wantErr := refBounds(dict, indexes)
				c := rec.Case(im.Name, fmt.Sprint("n", n), dict, indexes)
				min, max, err := portCall(im.Fn, dict, indexes)
				if err != wantErr || !portSame(min, wantMin) || !portSame(max, wantMax) {
					t.Fatalf("%s n=%d k=%d: got %v %v %d want %v %v %d", im.Name, n, k, min, max, err, wantMin, wantMax, wantErr)
				}
				c.Out(min, max, int(err))
			}
		}
	})
}

// TestPortPosition has the extremes, and then a bad index, at every place in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		dict := golden.Buf[portElem](3)
		dict[0], dict[1], dict[2] = 5, 4, 6
		for n := 1; n < 40; n++ {
			indexes := golden.Buf[int32](n)
			clear(indexes)
			for at := range indexes {
				for _, p := range []int32{1, 2, 3, -1} {
					indexes[at] = p
					wantMin, wantMax, wantErr := refBounds(dict, indexes)
					min, max, err := portCall(im.Fn, dict, indexes)
					if min != wantMin || max != wantMax || err != wantErr {
						t.Fatalf("%s n=%d index %d at %d: got %v %v %d want %v %v %d", im.Name, n, p, at, min, max, err, wantMin, wantMax, wantErr)
					}
				}
				indexes[at] = 0
			}
		}
	})
}

// TestPortOrder has every order of three values in up to five places.
func TestPortOrder(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		dict := golden.Buf[portElem](3)
		dict[0], dict[1], dict[2] = 5, 4, 6
		for n, count := 1, 3; n <= 5; n, count = n+1, 3*count {
			indexes := golden.Buf[int32](n)
			for code := 0; code < count; code++ {
				for i, c := 0, code; i < n; i, c = i+1, c/3 {
					indexes[i] = int32(c % 3)
				}
				wantMin, wantMax, _ := refBounds(dict, indexes)
				if min, max, err := im.Fn(dict, indexes); min != wantMin || max != wantMax || err != 0 {
					t.Fatalf("%s %v: got %v %v %d want %v %v 0", im.Name, indexes, min, max, err, wantMin, wantMax)
				}
			}
		}
	})
}

// TestPortNoDict has indexes for an empty dictionary.
func TestPortNoDict(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for n := 0; n < 40; n++ {
			_, _, err := im.Fn(golden.Buf[portElem](0), golden.Buf[int32](n))
			if want := n > 0; want != (err == 1) {
				t.Fatalf("%s n=%d: err=%d", im.Name, n, err)
			}
		}
	})
}

// TestPortNaN has one number among NaN values, at every place.
func TestPortNaN(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		dict := golden.Buf[portElem](4)
		dict[0], dict[1] = math.Float64frombits(0x7ff0000000000001), portElem(math.NaN())
		dict[2], dict[3] = portElem(math.Inf(1)), -7
		for n := 1; n < 40; n++ {
			indexes := golden.Buf[int32](n)
			for at := range indexes {
				for k := int32(0); k < 4; k++ {
					for i := range indexes {
						indexes[i] = k % 2
					}
					indexes[at] = 2 + k/2
					want := dict[2+k/2]
					if min, max, err := im.Fn(dict, indexes); min != want || max != want || err != 0 {
						t.Fatalf("%s n=%d number at %d: got %v %v %d want %v", im.Name, n, at, min, max, err, want)
					}
				}
			}
		}
	})
}

var portSink portElem

func BenchmarkPort(b *testing.B) {
	for _, s := range [][2]int{{100, 3}, {100, 15}, {100, 64}, {1024, 1024}, {1024, 65536}, {65536, 65536}} {
		size, n := s[0], s[1]
		rng := golden.NewRand(2)
		dict := make([]portElem, size)
		portFill(rng, dict, 0)
		// Several inputs, against learned branches.
		many := 1 + 4096/n
		indexes := make([]int32, many*n)
		for i := range indexes {
			indexes[i] = int32(rng.IntN(size))
		}
		label := fmt.Sprintf("dict=%d/n=%d", size, n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i, at := 0, 0; i < N; i++ {
				lo, hi, _ := fn(dict, indexes[at:at+n])
				portSink += lo + hi
				if at += n; at == len(indexes) {
					at = 0
				}
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i, at := 0, 0; i < N; i++ {
				lo, hi, _ := goBounds(dict, indexes[at:at+n])
				portSink += lo + hi
				if at += n; at == len(indexes) {
					at = 0
				}
			}
		})
	}
}

// goBounds is a plain loop with the check of every index.
func goBounds(dict []portElem, indexes []int32) (min, max portElem, err errno) {
	if len(indexes) == 0 {
		return 0, 0, 0
	}
	if uint(uint32(indexes[0])) >= uint(len(dict)) {
		return 0, 0, 1
	}
	min = dict[uint32(indexes[0])]
	max = min
	for _, p := range indexes[1:] {
		if uint(uint32(p)) >= uint(len(dict)) {
			return min, max, 1
		}
		v := dict[uint32(p)]
		if min != min {
			min, max = v, v
		}
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, 0
}
