//go:build arm64 || plan9_record

package parquet

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dict [][16]byte, indexes []int32) (min, max *[16]byte, err errno)

// refBounds returns positions in dict, -1 for nil.
func refBounds(dict [][16]byte, indexes []int32) (min, max int, err errno) {
	min, max = -1, -1
	for _, x := range indexes {
		if uint64(uint32(x)) >= uint64(len(dict)) {
			return min, max, 1
		}
		if min < 0 || bytes.Compare(dict[x][:], dict[min][:]) < 0 {
			min = int(x)
		}
		if max < 0 || bytes.Compare(dict[x][:], dict[max][:]) > 0 {
			max = int(x)
		}
	}
	return min, max, 0
}

// refGo is the plain Go version for the benchmark.
func refGo(dict [][16]byte, indexes []int32) (min, max *[16]byte, err errno) {
	if len(indexes) == 0 {
		return nil, nil, 0
	}
	if uint(uint32(indexes[0])) >= uint(len(dict)) {
		return nil, nil, 1
	}
	min = &dict[uint32(indexes[0])]
	max = min
	minHi, minLo := binary.BigEndian.Uint64(min[:8]), binary.BigEndian.Uint64(min[8:])
	maxHi, maxLo := minHi, minLo
	for _, x := range indexes[1:] {
		if uint(uint32(x)) >= uint(len(dict)) {
			return min, max, 1
		}
		v := &dict[uint32(x)]
		hi := binary.BigEndian.Uint64(v[:8])
		if hi <= minHi {
			if lo := binary.BigEndian.Uint64(v[8:]); hi < minHi || lo < minLo {
				min, minHi, minLo = v, hi, lo
			}
		}
		if hi >= maxHi {
			if lo := binary.BigEndian.Uint64(v[8:]); hi > maxHi || lo > maxLo {
				max, maxHi, maxLo = v, hi, lo
			}
		}
	}
	return min, max, 0
}

const portKinds = 6

func portFill(rng *rand.Rand, d [][16]byte, k int) {
	for i := range d {
		v := &d[i]
		binary.LittleEndian.PutUint64(v[:], rng.Uint64())
		binary.LittleEndian.PutUint64(v[8:], rng.Uint64())
		switch k {
		case 1: // two upper halves around the sign bit
			copy(v[:8], bytes.Repeat([]byte{0x7f + byte(rng.IntN(2))}, 8))
		case 2: // many equal values
			*v = [16]byte{7: byte(rng.IntN(2)), 15: byte(rng.IntN(2))}
		case 3: // equal upper halves
			clear(v[:12])
		case 4: // rising
			*v = [16]byte{0: 0x7f + byte(i>>7), 7: byte(i), 15: 1}
		case 5: // all ones except for single bytes
			copy(v[:], bytes.Repeat([]byte{0xff}, 16))
			v[rng.IntN(16)] -= byte(rng.IntN(2))
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, dict [][16]byte, x []int32) {
			t.Helper()
			wantMin, wantMax, wantErr := refBounds(dict, x)
			position := func(p *[16]byte) int { // -1 for nil, -2 for a pointer to elsewhere
				if p == nil {
					return -1
				}
				for i := range dict {
					if p == &dict[i] {
						return i
					}
				}
				return -2
			}
			c := rec.Case(im.Name, group, dict, x)
			min, max, err := im.Fn(dict, x)
			gotMin, gotMax := position(min), position(max)
			if gotMin != wantMin || gotMax != wantMax || err != wantErr {
				t.Fatalf("%s %s: got %d %d %d, want %d %d %d", im.Name, group, gotMin, gotMax, err, wantMin, wantMax, wantErr)
			}
			c.Out(gotMin, gotMax, int(err))
		}
		check("nil", golden.Buf[[16]byte](3), nil)
		for _, n := range golden.Lens(98, 127, 128, 129, 191, 200, 260)[1:] {
			for k := 0; k < portKinds; k++ {
				dict := golden.Place[[16]byte](k+n, []int{200, 1, 7, 64, 256, 33}[(k+n)%6])
				portFill(rng, dict, k)
				x := golden.Place[int32](k+n+1, n)
				for i := range x {
					if x[i] = int32(rng.IntN(len(dict))); k == 4 {
						x[i] = int32(i % len(dict))
						if n%2 == 0 { // falling
							x[i] = int32(len(dict)-1) - x[i]
						}
					}
				}
				group := fmt.Sprint("n", n)
				check(group, dict, x)
				// Stop at an invalid index: just past the end, negative or large.
				x[rng.IntN(n)] = []int32{int32(len(dict)), -1, -1 << 31, 1<<31 - 1}[rng.IntN(4)]
				check(group, dict, x)
			}
		}
		// An invalid index at every place of a block, and as the very first one.
		for at := 0; at < 135; at++ {
			dict, x := golden.Place[[16]byte](at, 9), golden.Place[int32](at, 135)
			portFill(rng, dict, at%portKinds)
			for i := range x {
				x[i] = int32(rng.IntN(len(dict)))
			}
			x[at] = int32(len(dict))
			check(fmt.Sprint("invalid", at/16), dict, x)
		}
	})
}

// TestPortPosition puts the bounds at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		dict := golden.Buf[[16]byte](7)
		// Differences in the lower and in the upper half; 3 is equal to 2.
		copy(dict, [][16]byte{{0: 5, 15: 4}, {0: 5, 15: 6}, {0: 5, 15: 5}, {0: 5, 15: 5}, {0: 4, 15: 5}, {0: 6, 15: 5}})
		for _, n := range []int{2, 5, 64, 71, 131} {
			x := golden.Buf[int32](n)
			for i := range x {
				x[i] = 2
			}
			for i := 1; i < n; i++ {
				for _, v := range [][3]int32{{0, 0, 2}, {1, 2, 1}, {3, 2, 2}, {4, 4, 2}, {5, 2, 5}} {
					x[i] = v[0]
					min, max, err := im.Fn(dict, x)
					if min != &dict[v[1]] || max != &dict[v[2]] || err != 0 {
						t.Fatalf("%s n=%d: entry %d at %d: got %v %v %v", im.Name, n, v[0], i, min, max, err)
					}
				}
				x[i] = 2
			}
			// The same between two bounds that are found first. The other values are
			// entry 4, whose upper half is 4: left in a register it would be a valid index.
			for i := range x {
				x[i] = 1
			}
			x[0] = 2
			dict := golden.Buf[[16]byte](7)
			copy(dict, [][16]byte{{7: 2, 15: 9}, {7: 6, 15: 5}, {7: 3, 15: 5}, {7: 3, 15: 4}, {7: 4, 15: 5}, {7: 8}, {7: 6, 15: 6}})
			for i := 2; i < n; i++ {
				for _, v := range [][3]int32{{0, 0, 1}, {3, 3, 1}, {5, 2, 5}, {6, 2, 6}} {
					for j := 2; j < n; j++ {
						x[j] = 4
					}
					x[i] = v[0]
					min, max, err := im.Fn(dict, x)
					if min != &dict[v[1]] || max != &dict[v[2]] || err != 0 {
						t.Fatalf("%s n=%d: bound %d at %d: got %v %v %v", im.Name, n, v[0], i, min, max, err)
					}
				}
			}
		}
	})
}

var portSink byte

func BenchmarkPort(b *testing.B) {
	for _, kind := range []string{"random", "decimal"} { // decimal: small numbers, all upper halves equal
		dict := make([][16]byte, 1000)
		rng := golden.NewRand(2)
		portFill(rng, dict, map[string]int{"random": 0, "decimal": 3}[kind])
		for _, n := range []int{2, 8, 64, 1024, 16384} {
			// Many different windows, so that branches are not learned by heart.
			x := make([]int32, 1<<15)
			for i := range x {
				x[i] = int32(rng.IntN(len(dict)))
			}
			label := fmt.Sprint(kind, "/n=", n)
			golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					min, max, _ := fn(dict, x[i*n%(len(x)-n):][:n])
					portSink += min[15] + max[15]
				}
			})
			golden.Ref(b, "go", label, 4*n, func(N int) {
				for i := 0; i < N; i++ {
					min, max, _ := refGo(dict, x[i*n%(len(x)-n):][:n])
					portSink += min[15] + max[15]
				}
			})
		}
	}
}
