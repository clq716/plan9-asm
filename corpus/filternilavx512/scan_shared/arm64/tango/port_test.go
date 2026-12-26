//go:build arm64 || plan9_record

package scan

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(bufp *uintptr, n int32) int32

// refFilter keeps the order of the non-zero words. The branch-free form is the
// fastest plain Go loop when zeros are unpredictable.
func refFilter(buf []uint64) int32 {
	cnt := 0
	for _, x := range buf {
		buf[cnt] = x
		if x != 0 {
			cnt++
		}
	}
	return int32(cnt)
}

// refAppend is the obvious version.
func refAppend(buf []uint64) (out []uint64) {
	for _, x := range buf {
		if x != 0 {
			out = append(out, x)
		}
	}
	return out
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, buf []uint64, n int32) {
			t.Helper()
			want := refAppend(buf[:max(n, 0)])
			rest := append([]uint64(nil), buf[max(n, 0):]...) // the words after n stay as they are
			p := (*uintptr)(unsafe.Pointer(unsafe.SliceData(buf)))
			c := rec.Case(im.Name, group, buf, n)
			got := im.Fn(p, n)
			if int(got) != len(want) {
				t.Fatalf("%s %s n=%d: got %d values want %d", im.Name, group, n, got, len(want))
			}
			if d := golden.Diff(buf[:got], want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, n, d)
			}
			if d := golden.Diff(buf[max(n, 0):], rest); d != "" {
				t.Fatalf("%s %s n=%d wrote past n: %s", im.Name, group, n, d)
			}
			clear(buf[got:max(n, 0)]) // unspecified
			c.Out(got, buf)
		}
		for _, n := range golden.Lens(70, 127, 128, 129, 256, 500) {
			for k := 0; k < 8; k++ {
				extra := 0
				if k >= 6 { // n is smaller than the buffer
					extra = 1 + rng.IntN(20)
				}
				buf := golden.Place[uint64](k, n+extra)
				golden.Fill(rng, buf)
				for i := range buf[:n] {
					switch k {
					case 0: // no zero
						buf[i] |= 1 << (i % 64)
					case 1: // all zero
						buf[i] = 0
					case 2, 6: // half zero, small values in either half of the word
						buf[i] = uint64(rng.IntN(2)) << rng.IntN(64)
					case 3: // mostly zero
						if rng.IntN(8) != 0 {
							buf[i] = 0
						}
					default:
						if rng.IntN(8) == 0 {
							buf[i] = 0
						}
					}
				}
				check(fmt.Sprint("n", n), buf, int32(n))
			}
		}
		// Every pattern of eight words, at the start of a longer buffer.
		for set := 0; set < 256; set++ {
			buf := golden.Place[uint64](set, 8+set%5)
			golden.Fill(rng, buf)
			for i := range buf[:8] {
				if set>>i&1 == 0 {
					buf[i] = 0
				}
			}
			check("pattern", buf, int32(len(buf)))
		}
		for _, n := range []int32{-1, -7, -8, -1 << 31} { // nothing to do
			buf := golden.Place[uint64](1, 20)
			golden.Fill(rng, buf)
			check("negative", buf, n)
		}
	})
}

var portSink int32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{2, 8, 16, 64, 512, 4096} {
		rng := golden.NewRand(1)
		// Every call gets fresh data; the copy is part of all timings.
		src, buf := make([]uint64, 65536), make([]uint64, n)
		for i := range src {
			src[i] = rng.Uint64() * uint64(rng.IntN(2))
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				copy(buf, src[i*n%65536:])
				portSink += fn((*uintptr)(unsafe.Pointer(&buf[0])), int32(n))
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				copy(buf, src[i*n%65536:])
				portSink += refFilter(buf)
			}
		})
		golden.Ref(b, "copy", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				copy(buf, src[i*n%65536:])
			}
		})
	}
}
