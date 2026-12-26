//go:build arm64 || plan9_record

package sparse

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst []uint32, src Uint32Array)

// portArray describes n elements that are off bytes apart and start at b[0].
func portArray(b []byte, n, off int) Uint32Array {
	return Uint32Array{array{unsafe.Pointer(unsafe.SliceData(b)), n, uintptr(off)}}
}

// portSpan is the number of bytes from the first to the end of the last of n elements.
func portSpan(n, off int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*off + 4
}

// refGather is the definition: element i is the little-endian word at x[i*off].
func refGather(dst []uint32, x []byte, off int) {
	for i := range dst {
		dst[i] = binary.LittleEndian.Uint32(x[i*off:])
	}
}

var portStrides = []int{0, 1, 4, 5, 7, 8, 12, 16, 24, 40, 129, 4096}

func portCheck(t *testing.T, im golden.Impl[portFn], x []byte, k, n, off int, call func(dst []uint32, src Uint32Array)) {
	dst, want := golden.Place[uint32](k/2, n), make([]uint32, n)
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
			for _, n := range []int{8, 16, 24, 32, 40, 64, 104} { // the original needs a multiple of 8, not 0
				for k := 0; k < 4; k++ {
					x := golden.Place[byte](k, portSpan(n, off))
					golden.Fill(rng, x)
					portCheck(t, im, x, k, n, off, func(dst []uint32, src Uint32Array) {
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
func goGather(dst []uint32, src Uint32Array) {
	for i := range dst {
		dst[i] = *(*uint32)(unsafe.Add(src.ptr, uintptr(i)*src.off))
	}
}

func BenchmarkPort(b *testing.B) {
	for _, off := range []int{4, 24} {
		for _, n := range []int{8, 32, 1024, 16384} {
			dst, x := make([]uint32, n), make([]byte, portSpan(n, off))
			golden.Fill(golden.NewRand(1), x)
			src := portArray(x, n, off)
			label := fmt.Sprintf("off=%d/n=%d", off, n)
			golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					fn(dst, src)
				}
			})
			golden.Ref(b, "go", label, 4*n, func(N int) {
				for i := 0; i < N; i++ {
					goGather(dst, src)
				}
			})
		}
	}
}
