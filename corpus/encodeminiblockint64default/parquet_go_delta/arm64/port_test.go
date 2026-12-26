//go:build arm64 || plan9_record

package delta

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst *byte, src *[miniBlockSize]int64, bitWidth uint)

// refPut writes the low w bits of v at bit position pos, one by one.
func refPut(dst []byte, pos, w int, v uint64) {
	for j := 0; j < w; j++ {
		dst[(pos+j)/8] = dst[(pos+j)/8]&^(1<<((pos+j)%8)) | byte(v>>j&1)<<((pos+j)%8)
	}
}

// portPack is the plain Go version for the benchmark: values below 1<<w are
// collected in a 64-bit word.
func portPack(dst []byte, src *[miniBlockSize]int64, w uint) {
	var x uint64
	k, mask := uint(0), uint64(1)<<(w&63)-1
	if w == 64 {
		mask = 1<<64 - 1
	}
	for _, v := range src {
		u := uint64(v) & mask
		x |= u << (k & 63)
		k += w
		if k >= 64 {
			binary.LittleEndian.PutUint64(dst, binary.LittleEndian.Uint64(dst)|x)
			dst = dst[8:]
			k -= 64
			x = u >> (w - k)
		}
	}
	if k > 0 {
		binary.LittleEndian.PutUint32(dst, binary.LittleEndian.Uint32(dst)|uint32(x))
	}
}

// portInput fills src with values below 1<<w and dst with zeros or, because the
// function ORs, with random bits. It returns the expected dst.
func portInput(rng *rand.Rand, k, w int, dst []byte, src *[miniBlockSize]int64) []byte {
	golden.Fill(rng, src[:])
	for j := range src {
		if k%4 == 1 { // fields with all bits set next to empty ones
			src[j] = -(src[j] & 1)
		}
		if w < 64 {
			src[j] &= 1<<w - 1
		}
	}
	golden.Fill(rng, dst)
	if k%4 < 2 {
		clear(dst)
	}
	want := make([]byte, len(dst))
	for j, v := range src {
		refPut(want, j*w, w, uint64(v))
	}
	for j := range want {
		want[j] |= dst[j]
	}
	return want
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for w := 0; w <= 64; w++ {
			for k := 0; k < 12; k++ {
				// the original also rewrites bytes behind the 4*w bytes of the result, unchanged
				dst, src := golden.Place[byte](k, 31*w/64*8+16), golden.New[[miniBlockSize]int64](k/2)
				want := portInput(rng, k, w, dst, src)
				fast := append(make([]byte, 0, len(dst)+8), dst...)
				portPack(fast[:len(dst)+8], src, uint(w))
				c := rec.Case(im.Name, fmt.Sprint("w", w), src, dst)
				im.Fn(&dst[0], src, uint(w))
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s w=%d k=%d: %s", im.Name, w, k, d)
				}
				if d := golden.Diff(fast, want); d != "" {
					t.Fatalf("portPack w=%d k=%d: %s", w, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	src, dst := new([miniBlockSize]int64), make([]byte, 4*64+16)
	for _, w := range []uint{2, 7, 13, 20, 40, 63} {
		for i := range src {
			src[i] = int64(i) & (1<<w - 1)
		}
		label := fmt.Sprint("w=", w)
		golden.Bench(b, impls, label, 64*4, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], src, w)
			}
		})
		golden.Ref(b, "go", label, 64*4, func(N int) {
			for i := 0; i < N; i++ {
				portPack(dst, src, w)
			}
		})
	}
}
