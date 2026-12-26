//go:build arm64 || plan9_record

package sparse

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst [][16]byte, src Uint128Array) int

// portArray describes n elements that are off bytes apart and start at b[0].
func portArray(b []byte, n, off int) Uint128Array {
	return Uint128Array{array{unsafe.Pointer(unsafe.SliceData(b)), n, uintptr(off)}}
}

// portSpan is the number of bytes from the first to the end of the last of n elements.
func portSpan(n, off int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*off + 16
}

// refGather is the definition: it copies the bytes of one element after the other.
func refGather(dst [][16]byte, x []byte, n, off int) int {
	n = min(n, len(dst))
	for i := 0; i < n; i++ {
		copy(dst[i][:], x[i*off:][:16])
	}
	return n
}

var portStrides = []int{0, 1, 8, 13, 15, 16, 17, 24, 32, 40, 129, 4096}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, off := range portStrides {
			for n := 0; n <= 18; n++ {
				for k, more := range [][2]int{{0, 0}, {0, 0}, {3, 0}, {0, 2}} { // the longer side has to be ignored
					x, dst := golden.Place[byte](k, portSpan(n+more[0], off)), golden.Place[[16]byte](k, n+more[1])
					golden.Fill(rng, x)
					want := append([][16]byte(nil), dst...)
					wantN := refGather(want, x, n+more[0], off)
					src := portArray(x, n+more[0], off)
					c := rec.Case(im.Name, fmt.Sprint("off", off), x, n, more, off)
					got := im.Fn(dst, src)
					if d := golden.Diff(dst, want); d != "" || got != wantN {
						t.Fatalf("%s off=%d n=%d k=%d: returned %d want %d: %s", im.Name, off, n, k, got, wantN, d)
					}
					c.Out(dst, got)
				}
			}
		}
	})
}

// goGather is the plain Go version.
func goGather(dst [][16]byte, src Uint128Array) int {
	n := min(len(dst), src.len)
	for i := range dst[:n] {
		dst[i] = *(*[16]byte)(unsafe.Add(src.ptr, uintptr(i)*src.off))
	}
	return n
}

func BenchmarkPort(b *testing.B) {
	for _, off := range []int{16, 40} {
		for _, n := range []int{3, 16, 1024} {
			dst, x := make([][16]byte, n), make([]byte, portSpan(n, off))
			golden.Fill(golden.NewRand(1), x)
			src := portArray(x, n, off)
			label := fmt.Sprintf("off=%d/n=%d", off, n)
			golden.Bench(b, impls, label, 16*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					fn(dst, src)
				}
			})
			golden.Ref(b, "go", label, 16*n, func(N int) {
				for i := 0; i < N; i++ {
					goGather(dst, src)
				}
			})
		}
	}
}
