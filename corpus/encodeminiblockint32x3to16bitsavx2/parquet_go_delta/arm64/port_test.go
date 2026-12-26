//go:build arm64 || plan9_record

package delta

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst *byte, src *[miniBlockSize]int32, bitWidth uint)

// refPut writes the low w bits of v at bit position pos, one by one.
func refPut(dst []byte, pos, w int, v uint64) {
	for j := 0; j < w; j++ {
		dst[(pos+j)/8] = dst[(pos+j)/8]&^(1<<((pos+j)%8)) | byte(v>>j&1)<<((pos+j)%8)
	}
}

// portPack is the plain Go version for the benchmark: values below 1<<w are
// collected in a 64-bit word.
func portPack(dst []byte, src *[miniBlockSize]int32, w uint) {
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
			binary.LittleEndian.PutUint64(dst, x)
			dst = dst[8:]
			k -= 64
			x = u >> (w - k)
		}
	}
	if k > 0 {
		binary.LittleEndian.PutUint32(dst, uint32(x))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for w := 3; w <= 16; w++ {
			for i := 0; i < 24; i++ {
				// the last group of w bytes is written as 16 bytes, filled up with zeros
				dst, src := golden.Place[byte](i, 3*w+16), golden.New[[miniBlockSize]int32](i/2)
				golden.Fill(rng, src[:]) // bits above the width must be ignored
				switch {
				case i < 8:
				case i < 12:
					golden.FillEdge(rng, src[:])
				case i < 16: // fields with all bits set next to empty ones
					for j := range src {
						src[j] = -(src[j] & 1)
					}
				default: // valid input
					for j := range src {
						src[j] &= 1<<w - 1
					}
				}
				want := make([]byte, 3*w+16)
				for j, v := range src {
					refPut(want, j*w, w, uint64(v))
				}
				fast := make([]byte, 4*w)
				portPack(fast, src, uint(w))
				c := rec.Case(im.Name, fmt.Sprint("w", w), src)
				im.Fn(&dst[0], src, uint(w))
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s w=%d i=%d: %s", im.Name, w, i, d)
				}
				if d := golden.Diff(fast, want[:4*w]); d != "" {
					t.Fatalf("portPack w=%d i=%d: %s", w, i, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	src, dst := new([miniBlockSize]int32), make([]byte, 4*64+16)
	for _, w := range []uint{3, 8, 11, 16} {
		for i := range src {
			src[i] = int32(i) & (1<<w - 1)
		}
		label := fmt.Sprint("w=", w)
		golden.Bench(b, impls, label, 32*4, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], src, w)
			}
		})
		golden.Ref(b, "go", label, 32*4, func(N int) {
			for i := 0; i < N; i++ {
				portPack(dst, src, w)
			}
		})
	}
}
