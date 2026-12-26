//go:build arm64 || plan9_record

package mem

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

const portW = 16 // bytes per item

type portFn = func([]byte) int

func refCountPair(b []byte) (n int) {
	for i := 0; i+2*portW <= len(b); i += portW {
		if bytes.Equal(b[i:i+portW], b[i+portW:i+2*portW]) {
			n++
		}
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) {
	c := rec.Case(im.Name, group, x)
	got := im.Fn(x)
	if want := refCountPair(x); got != want {
		t.Fatalf("%s %s n=%d: got %d want %d", im.Name, group, len(x), got, want)
	}
	c.Out(got)
}

// portChain derives every item from its predecessor: equal if equal(i) says so, else
// different in one bit that moves through the item, or in every byte.
func portChain(x []byte, dense bool, equal func(i int) bool) {
	for i := 1; i*portW < len(x); i++ {
		p, c := x[(i-1)*portW:i*portW], x[i*portW:(i+1)*portW]
		copy(c, p)
		if equal(i) {
			continue
		}
		if dense {
			for j := range c {
				c[j] += 0x55
			}
		} else {
			bit := i * 13 % (8 * portW)
			c[bit/8] ^= 1 << (bit % 8)
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// 16320 bytes are 255 blocks of 64 bytes, one round of the main loop
		for _, items := range golden.Lens(260/portW+4, 512/portW, 4096/portW+1, 16320/portW-1, 16320/portW, 16320/portW+1, 16384/portW, 40000/portW) {
			n := items * portW
			for k := 0; k < 6; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				switch k {
				case 1, 2: // about half of the pairs are equal
					portChain(x, k == 1, func(int) bool { return rng.IntN(2) == 0 })
				case 3: // every pair is equal
					portChain(x, false, func(int) bool { return true })
				case 4: // only the last pair is equal
					portChain(x, false, func(i int) bool { return i == items-1 })
				case 5: // equal neighbours, but one byte off the grid
					if n > 0 {
						portChain(x[:n-portW], false, func(int) bool { return true })
						copy(x[1:], x[:n-1])
						x[0]++
					}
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
		rng := golden.NewRand(2)
		for _, size := range []int{32, 64, 96, 128, 224} {
			items := size/portW + 2
			for pos := 1; pos < items; pos++ {
				for k := 0; k < 4; k++ {
					x := golden.Place[byte](pos+k, items*portW)
					golden.Fill(rng, x[:portW])
					portChain(x, k&1 == 1, func(i int) bool { return (i == pos) == (k < 2) })
					portCheck(t, rec, im, fmt.Sprint("n", len(x)), x)
				}
			}
		}
	})
}

var portSink int

// refCountPairWords is the reference with word loads, as a Go programmer would tune it.
func refCountPairWords(b []byte) (n int) {
	switch portW {
	case 2:
		for i := 0; i+4 <= len(b); i += 2 {
			if binary.LittleEndian.Uint16(b[i:]) == binary.LittleEndian.Uint16(b[i+2:]) {
				n++
			}
		}
	case 4:
		for i := 0; i+8 <= len(b); i += 4 {
			if binary.LittleEndian.Uint32(b[i:]) == binary.LittleEndian.Uint32(b[i+4:]) {
				n++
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
			n++
		}
	}
	return n
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{max(8, 2*portW), 96, 256, 1024, 65536} {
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
				portSink += refCountPairWords(x)
			}
		})
	}
}
