//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portElem = uint32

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
// only small values, 3 and 4 one single value, the largest and the smallest; in
// the others the extremes of the type are frequent.
func portFill(rng *rand.Rand, d []portElem, kind int) {
	var zero portElem
	one := zero + 1
	lowest, highest := zero, zero-1
	if highest < 0 { // signed
		lowest = one << (8*unsafe.Sizeof(zero) - 1)
		highest = ^lowest
	}
	golden.Fill(rng, d)
	for i := range d {
		switch kind {
		case 1:
			d[i] = highest - portElem(rng.IntN(100))
		case 2:
			d[i] = lowest + portElem(rng.IntN(100))
		case 3:
			d[i] = highest
		case 4:
			d[i] = lowest
		}
	}
	if kind > 4 {
		golden.FillEdge(rng, d)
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
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, 0
}
