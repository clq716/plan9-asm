//go:build arm64 || plan9_record

package simdjson

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(base *[indexSize]uint32, base_index *int, mask uint64, carried *int, position *uint64)

// refFlat looks at every bit position in turn.
func refFlat(base []uint32, index *int, mask uint64, carried *int, position *uint64) {
	for i := 0; i < 64; i++ {
		*carried++
		if mask>>i&1 == 1 {
			base[*index] = uint32(*carried)
			*index++
			*position += uint64(*carried)
			*carried = 0
		}
	}
}

// portMask returns a mask with exactly n random bits.
func portMask(intn func(int) int, n int) (m uint64) {
	for bits.OnesCount64(m) < n {
		m |= 1 << intn(64)
	}
	return m
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		check := func(group string, mask uint64, carried int, position uint64, atEnd bool) {
			k++
			n := bits.OnesCount64(mask)
			at := rng.IntN(200)
			if atEnd { // the last entry lies before an inaccessible page
				at, k = indexSize-n, k&^1
			}
			base := golden.New[[indexSize]uint32](k)
			index, carry, pos := golden.New[int](k), golden.New[int](k+1), golden.New[uint64](k)
			*index, *carry, *pos = at, carried, position
			lo, hi := max(at-3, 0), min(at+n+9, indexSize)
			want := append([]uint32(nil), base[lo:hi]...) // garbage that must survive around the entries
			wi, wc, wp := at-lo, carried, position
			refFlat(want, &wi, mask, &wc, &wp)
			c := rec.Case(im.Name, group, mask, index, carry, pos)
			im.Fn(base, index, mask, carry, pos)
			if d := golden.Diff(base[lo:hi], want); d != "" || *index != wi+lo || *carry != wc || *pos != wp {
				t.Fatalf("%s %s mask=%#x carried=%d: %s; index %d carried %d position %d, want %d %d %d",
					im.Name, group, mask, carried, d, *index, *carry, *pos, wi+lo, wc, wp)
			}
			c.Out(base[at:at+n], index, carry, pos)
		}
		check("empty", 0, 0, ^uint64(0), false)
		check("empty", 0, 1<<40, 5, true)
		for i := 0; i < 64; i++ {
			check("one", 1<<i, i%3*64, ^uint64(0), i%2 == 0)
			check("low ones", 1<<i<<1-1, 7, 100, i%2 == 0)
			check("high ones", ^uint64(0)<<i, 0, 100, i%2 == 1)
		}
		for n := 1; n <= 64; n++ {
			for j := 0; j < 12; j++ {
				carried := rng.IntN(200)
				if j == 0 {
					carried = int(rng.Uint64() >> 1) // only the low half is stored
				}
				check(fmt.Sprint("n", n), portMask(rng.IntN, n), carried, rng.Uint64(), j%3 == 0)
			}
		}
	})
}

// goFlat is the plain Go version.
func goFlat(base *[indexSize]uint32, base_index *int, mask uint64, carried *int, position *uint64) {
	if mask == 0 {
		*carried += 64
		return
	}
	i, last := *base_index, -1-*carried
	for ; mask != 0; mask &= mask - 1 {
		p := bits.TrailingZeros64(mask)
		base[i] = uint32(p - last)
		last = p
		i++
	}
	*position += uint64(last + 1 + *carried)
	*carried = 63 - last
	*base_index = i
}

func TestGo(t *testing.T) {
	rng := golden.NewRand(2)
	for n := 0; n <= 64; n++ {
		m := portMask(rng.IntN, n)
		var b1, b2 [indexSize]uint32
		i1, c1, p1 := 5, 77, uint64(9)
		i2, c2, p2 := i1, c1, p1
		refFlat(b1[:], &i1, m, &c1, &p1)
		goFlat(&b2, &i2, m, &c2, &p2)
		if b1 != b2 || i1 != i2 || c1 != c2 || p1 != p2 {
			t.Fatalf("%#x", m)
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	base := new([indexSize]uint32)
	// bits per mask, unpredictable in this range
	for _, r := range [][2]int{{0, 3}, {4, 12}, {8, 24}, {64, 64}} {
		masks := make([]uint64, 1<<15) // too many for the branch predictor
		for i := range masks {
			masks[i] = portMask(rng.IntN, r[0]+rng.IntN(r[1]-r[0]+1))
		}
		label := fmt.Sprintf("bits=%d-%d", r[0], r[1])
		run := func(fn portFn, N int) {
			index, carried, position := 0, 0, ^uint64(0)
			for i := 0; i < N; i++ {
				index = i & 15
				fn(base, &index, masks[i&(1<<15-1)], &carried, &position)
			}
		}
		golden.Bench(b, impls, label, 0, run)
		golden.Ref(b, "go", label, 0, func(N int) { run(goFlat, N) })
	}
}
