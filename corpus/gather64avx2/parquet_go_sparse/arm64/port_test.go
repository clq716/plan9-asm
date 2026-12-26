//go:build arm64 || plan9_record

package sparse

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst []uint64, src Uint64Array)

// portArray describes n elements that are off bytes apart and start at b[0].
func portArray(b []byte, n, off int) Uint64Array {
	return Uint64Array{array{unsafe.Pointer(unsafe.SliceData(b)), n, uintptr(off)}}
}

// portSpan is the number of bytes from the first to the end of the last of n elements.
func portSpan(n, off int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*off + 8
}

// refGather is the definition: element i is the little-endian word at x[i*off].
func refGather(dst []uint64, x []byte, off int) {
	for i := range dst {
		dst[i] = binary.LittleEndian.Uint64(x[i*off:])
	}
}

var portStrides = []int{0, 1, 6, 5, 7, 8, 12, 16, 24, 40, 129, 4096}

func portCheck(t *testing.T, im golden.Impl[portFn], x []byte, k, n, off int, call func(dst []uint64, src Uint64Array)) {
	dst, want := golden.Place[uint64](k/2, n), make([]uint64, n)
	refGather(want, x, off)
	call(dst, portArray(x, n, off))
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s off=%d n=%d k=%d: %s", im.Name, off, n, k, d)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, off := range portStrides {
			for _, n := range []int{4, 8, 12, 16, 20, 32, 52} { // the original needs a multiple of 4, not 0
				for k := 0; k < 4; k++ {
					x := golden.Place[byte](k, portSpan(n, off))
					golden.Fill(rng, x)
					portCheck(t, im, x, k, n, off, func(dst []uint64, src Uint64Array) {
						c := rec.Case(im.Name, fmt.Sprint("off", off), x, n, off)
						im.Fn(dst, src)
						c.Out(dst)
					})
				}
			}
		}
	})
}

// goGather is the plain Go version.
func goGather(dst []uint64, src Uint64Array) {
	for i := range dst {
		dst[i] = *(*uint64)(unsafe.Add(src.ptr, uintptr(i)*src.off))
	}
}

func BenchmarkPort(b *testing.B) {
	for _, off := range []int{8, 24} {
		for _, n := range []int{8, 32, 1024, 16384} {
			dst, x := make([]uint64, n), make([]byte, portSpan(n, off))
			golden.Fill(golden.NewRand(1), x)
			src := portArray(x, n, off)
			label := fmt.Sprintf("off=%d/n=%d", off, n)
			golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					fn(dst, src)
				}
			})
			golden.Ref(b, "go", label, 8*n, func(N int) {
				for i := 0; i < N; i++ {
					goGather(dst, src)
				}
			})
		}
	}
}
