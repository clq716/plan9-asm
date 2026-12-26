//go:build arm64 || plan9_record

// Origin: refDedupe from segmentio/asm, sortedset/dedupe.go (MIT-0).

package sortedset

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src []byte) int

const portWidth = 4

type portItem = uint32

// refDedupe is dedupeGeneric of segmentio/asm (sortedset/dedupe.go).
func refDedupe(dst, src []byte, size int) int {
	if len(src) == 0 {
		return 0
	}
	i := size
	j := size
	copy(dst, src[:size])
	for i < len(src) {
		if !bytes.Equal(src[i-size:i], src[i:i+size]) {
			copy(dst[j:], src[i:i+size])
			j += size
		}
		i += size
	}
	return j
}

// refItems is the fastest plain Go version found: no branch on the data.
func refItems(dst, src []portItem) int {
	if len(src) == 0 {
		return 0
	}
	k, prev := 0, src[0]
	dst = dst[:len(src)]
	for _, v := range src {
		if v != prev {
			k++
		}
		dst[k] = v
		prev = v
	}
	return (k + 1) * portWidth
}

// portRuns fills s with items; each differs from its predecessor with
// probability p/64. With oneBit, it differs in a single bit.
func portRuns(rng interface{ Uint64() uint64 }, s []byte, p uint64, oneBit bool) {
	var item [portWidth]byte
	next := func() {
		if oneBit {
			b := rng.Uint64() % (8 * portWidth)
			item[b/8] ^= 1 << (b % 8)
			return
		}
		old := item
		for old == item {
			for i := range item {
				item[i] = byte(rng.Uint64() >> 32)
			}
		}
	}
	next()
	for i := 0; i < len(s); i += portWidth {
		if i > 0 && rng.Uint64()>>20%64 < p {
			next()
		}
		copy(s[i:], item[:])
	}
}

var portModes = []struct {
	p      uint64
	oneBit bool
}{{32, false}, {64, true}, {32, true}, {3, true}, {0, false}, {60, false}}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(70, 127, 128, 129, 500) {
			for k, mode := range portModes {
				src := golden.Place[byte](k, n*portWidth)
				portRuns(rng, src, mode.p, mode.oneBit)
				want := make([]byte, len(src))
				want = want[:refDedupe(want, src, portWidth)]
				check := func(name string, dst []byte, got int) {
					if got != len(want) || golden.Diff(dst[:got], want) != "" {
						t.Fatalf("%s %s n=%d k=%d: got %d want %d", im.Name, name, n, k, got, len(want))
					}
				}
				dst := golden.Place[byte](k/2, len(src))
				c := rec.Case(im.Name, fmt.Sprint("n", n), src)
				got := im.Fn(dst, src)
				check("copy", dst, got)
				c.Out(got, dst[:got])

			}
		}
	})
}

// TestPortFirst starts src with the values that golden's scrub leaves in the
// registers, with their complements and with the length. A kernel that does not
// set up the predecessor of the first item then loses that item.
func TestPortFirst(t *testing.T) {
	rec := golden.Open(t, "first")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		const first, step = 0x5bd1e995a7c3f16d, 0x9e3779b97f4a7c15
		values, reg := []uint64{}, uint64(first)
		for i := 0; i < 32; i++ {
			reg += step
		}
		for i := uint64(1); i <= 8; i++ {
			values = append(values, reg-(32-i)*step)
		}
		for i := uint64(0); i < 28; i++ {
			values = append(values, reg+8*i+1)
		}
		for _, n := range []int{3, 40} {
			values := append(values, uint64(n), uint64(n)<<32, uint64(n)<<16, uint64(n)<<48)
			for _, v := range values {
				for k := 0; k < 24; k++ { // the junk alternates irregularly between two forms
					var item [8]byte
					binary.LittleEndian.PutUint64(item[:], v^-uint64(k&1))
					src := golden.Place[byte](k, n*portWidth)
					portRuns(rng, src, 32, true)
					copy(src, item[k/2%2*(8-portWidth):][:portWidth])
					want := make([]byte, len(src))
					want = want[:refDedupe(want, src, portWidth)]
					dst := golden.Place[byte](k/2, len(src))
					c := rec.Case(im.Name, fmt.Sprint("n", n), src)
					got := im.Fn(dst, src)
					if got != len(want) || golden.Diff(dst[:got], want) != "" {
						t.Fatalf("%s n=%d first=%x: got %d want %d", im.Name, n, item, got, len(want))
					}
					c.Out(got, dst[:got])
				}
			}
		}
	})
}

func portItems(b []byte) []portItem {
	return unsafe.Slice((*portItem)(unsafe.Pointer(unsafe.SliceData(b))), len(b)/portWidth)
}

func BenchmarkPort(b *testing.B) {
	const pool = 1 << 16
	dst := golden.Off[byte](0, pool)
	for _, mode := range []struct {
		name string
		p    uint64
	}{{"half", 32}, {"runs", 4}} {
		src := golden.Off[byte](0, pool)
		portRuns(golden.NewRand(1), src, mode.p, false)
		for _, n := range []int{32, 128, 4096, 65536} {
			if mode.p != 32 && n < 4096 {
				continue
			}
			label := fmt.Sprintf("keep=%s/n=%d", mode.name, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i, at := 0, 0; i < N; i++ {
					fn(dst[at:at+n], src[at:at+n])
					at = (at + n) & (pool - 1)
				}
			})
			golden.Ref(b, "go", label, n, func(N int) {
				d, s, n := portItems(dst), portItems(src), n/portWidth
				for i, at := 0, 0; i < N; i++ {
					refItems(d[at:at+n], s[at:at+n])
					at = (at + n) & (pool/portWidth - 1)
				}
			})
		}
	}
}
