//go:build arm64 || plan9_record

package delta

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst *byte, src *[miniBlockSize]int64)

const portWidth = 64

var portHigh = uint(portWidth - 1)

// refPut writes the low w bits of v at bit position pos, one by one.
func refPut(dst []byte, pos, w int, v uint64) {
	for j := 0; j < w; j++ {
		dst[(pos+j)/8] = dst[(pos+j)/8]&^(1<<((pos+j)%8)) | byte(v>>j&1)<<((pos+j)%8)
	}
}

// portPack is the plain Go version for the benchmark.
func portPack(dst *[portWidth * 4]byte, src *[miniBlockSize]int64) {
	for i, v := range src {
		binary.LittleEndian.PutUint64(dst[64/8*i:], uint64(v))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 240; i++ {
			dst, src := golden.New[[portWidth * 4]byte](i), golden.New[[miniBlockSize]int64](i/2)
			switch {
			case i < 100: // bits above the width must be ignored
				golden.Fill(rng, src[:])
			case i < 132: // one value has all bits set
				clear(src[:])
				src[i-100] = -1
			case i < 164: // one value has only the bits of the field
				clear(src[:])
				src[i-132] = 1<<portHigh | 1
			case i < 196: // one value has only the bits above the field
				for j := range src {
					src[j] = -1
				}
				src[i-164] = -1 << portHigh << 1
			default:
				golden.FillEdge(rng, src[:])
			}
			want := make([]byte, len(dst))
			for j, v := range src {
				refPut(want, j*portWidth, portWidth, uint64(v))
			}
			var fast [portWidth * 4]byte
			portPack(&fast, src)
			c := rec.Case(im.Name, fmt.Sprint("i", i/4), src)
			im.Fn(&dst[0], src)
			if d := golden.Diff(dst[:], want); d != "" {
				t.Fatalf("%s i=%d: %s", im.Name, i, d)
			}
			if d := golden.Diff(fast[:], want); d != "" {
				t.Fatalf("portPack i=%d: %s", i, d)
			}
			c.Out(dst)
		}
	})
}

// All loads precede the stores, so the two blocks may overlap.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		const size = portWidth * 4
		for shift := -size; shift <= size; shift += 8 {
			buf := golden.Buf[int64](3 * miniBlockSize)
			golden.Fill(rng, buf)
			src := (*[miniBlockSize]int64)(buf[miniBlockSize:])
			bytes := (*[3 * size]byte)(unsafe.Pointer(&buf[0]))
			want := *bytes
			for j, v := range src {
				refPut(want[size+shift:], j*portWidth, portWidth, uint64(v))
			}
			c := rec.Case(im.Name, fmt.Sprint("shift", shift), buf)
			im.Fn(&bytes[size+shift], src)
			if d := golden.Diff(bytes[:], want[:]); d != "" {
				t.Fatalf("%s shift=%d: %s", im.Name, shift, d)
			}
			c.Out(buf)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	src, dst := new([miniBlockSize]int64), new([portWidth * 4]byte)
	for i := range src {
		src[i] = int64(i)
	}
	golden.Bench(b, impls, "call", 64*4, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&dst[0], src)
		}
	})
	golden.Ref(b, "go", "call", 64*4, func(N int) {
		for i := 0; i < N; i++ {
			portPack(dst, src)
		}
	})
}
