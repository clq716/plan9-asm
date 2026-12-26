//go:build arm64 || plan9_record

package mem

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

const portW = 2 // bytes per item

type portFn = func([]byte) int

func refIndexPair(b []byte) int {
	for i := 0; i+2*portW <= len(b); i += portW {
		if bytes.Equal(b[i:i+portW], b[i+portW:i+2*portW]) {
			return i
		}
	}
	return -1
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) {
	c := rec.Case(im.Name, group, x)
	got := im.Fn(x)
	if want := refIndexPair(x); got != want {
		t.Fatalf("%s %s n=%d: got %d want %d", im.Name, group, len(x), got, want)
	}
	c.Out(got)
}

// portDistinct fills x so that no item equals its successor, but every item differs
// from it in a single bit only. The bit moves through the item from pair to pair.
func portDistinct(x []byte, seed int) {
	for i := portW; i < len(x); i += portW {
		copy(x[i:i+portW], x[i-portW:i])
		bit := (i/portW*13 + seed) % (8 * portW)
		x[i+bit/8] ^= 1 << (bit % 8)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, items := range golden.Lens(300/portW+6, 512/portW, 513/portW+1, 1024/portW, 4096/portW+1) {
			n := items * portW
			for k := 0; k < 7; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				switch k {
				case 1, 2: // no pair, neighbours differ in one bit
					portDistinct(x, items)
				case 3: // only the last two items are equal
					portDistinct(x, items)
					if items > 1 {
						copy(x[n-portW:], x[n-2*portW:n-portW])
					}
				case 4: // equal neighbours, but one byte off the grid
					portDistinct(x, items)
					if items > 2 && portW > 1 {
						at := rng.IntN(items-2)*portW + 1
						copy(x[at+portW:at+2*portW], x[at:at+portW])
					}
				case 5: // several pairs, the first one counts
					portDistinct(x, items)
					for j := 0; j < 3 && items > 1; j++ {
						at := rng.IntN(items-1) * portW
						copy(x[at+portW:at+2*portW], x[at:at+portW])
					}
				case 6: // all items are equal, as in a cleared buffer
					for i := portW; i < n; i++ {
						x[i] = x[i-portW]
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x)
			}
		}
	})
}

// TestPortPosition puts the only pair at every position. Other neighbours differ in
// one bit, or in every byte.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, size := range []int{64, 128, 192, 320, 448} {
			items := size/portW + 1
			for pos := 0; pos+1 < items; pos++ {
				for k := 0; k < 2; k++ {
					x := golden.Place[byte](pos, items*portW)
					golden.Fill(rng, x[:portW])
					if k == 0 {
						portDistinct(x[:(pos+1)*portW], pos)
						copy(x[(pos+1)*portW:], x[pos*portW:(pos+1)*portW])
						portDistinct(x[(pos+1)*portW:], pos+1)
					} else {
						for i := portW; i < len(x); i++ {
							x[i] = x[i-portW]
							if i/portW != pos+1 {
								x[i] += 0x55
							}
						}
					}
					portCheck(t, rec, im, fmt.Sprint("n", items), x)
				}
			}
		}
	})
}

// TestPortStale makes two calls in a row. The first one finds nothing and leaves an
// empty predicate behind, with which the second one must not skip its only pair.
func TestPortStale(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{16, 128, 256, 1024} {
			for _, items := range []int{2, 3} {
				first, second := golden.Buf[byte](items*portW), golden.Buf[byte](n*portW)
				clear(first)
				clear(second)
				portDistinct(first, 1)
				portDistinct(second[portW:], 2)
				copy(second, second[portW:2*portW])
				a := im.Fn(first)
				b := im.Fn(second)
				if a != -1 || b != 0 {
					t.Fatalf("%s n=%d: got %d and %d want -1 and 0", im.Name, n, a, b)
				}
			}
		}
	})
}

var portSink int

// refIndexPairWords is the reference with word loads, as a Go programmer would tune it.
func refIndexPairWords(b []byte) int {
	switch portW {
	case 1:
		for i := 1; i < len(b); i++ {
			if b[i-1] == b[i] {
				return i - 1
			}
		}
	case 2:
		for i := 0; i+4 <= len(b); i += 2 {
			if binary.LittleEndian.Uint16(b[i:]) == binary.LittleEndian.Uint16(b[i+2:]) {
				return i
			}
		}
	case 4:
		for i := 0; i+8 <= len(b); i += 4 {
			if binary.LittleEndian.Uint32(b[i:]) == binary.LittleEndian.Uint32(b[i+4:]) {
				return i
			}
		}
	default:
	next:
		for i := 0; i+2*portW <= len(b); i += portW {
			for j := i; j < i+portW; j += 8 {
				if binary.LittleEndian.Uint64(b[j:]) != binary.LittleEndian.Uint64(b[j+portW:]) {
					continue next
				}
			}
			return i
		}
	}
	return -1
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{max(8, 2*portW), 96, 128, 256, 1024, 65536} {
		x := make([]byte, n)
		for i := range x {
			x[i] = byte(i / portW)
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refIndexPairWords(x)
			}
		})
	}
}
