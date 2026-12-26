//go:build arm64 || plan9_record

package sparse

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src Uint8Array)

// portArray describes n elements that are off bytes apart and start at b[0].
func portArray(b []byte, n, off int) Uint8Array {
	return Uint8Array{array{unsafe.Pointer(unsafe.SliceData(b)), n, uintptr(off)}}
}

// portSpan is the number of bytes from the first to the end of the last of n elements.
func portSpan(n, off int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*off + 1
}

// refGather is the definition: bit 0 of element i becomes bit i%8 of dst[i/8].
func refGather(dst, x []byte, off int) {
	clear(dst)
	for i := 0; i < 8*len(dst); i++ {
		dst[i/8] |= x[i*off] & 1 << (i % 8)
	}
}

var portStrides = []int{0, 1, 2, 3, 4, 5, 7, 8, 16, 24, 40, 129, 4096}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64) // gatherBitsAVX2 loads four bytes per element
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, off := range portStrides {
			sizes := []int{1, 2, 3, 5}
			if off == 1 {
				sizes = golden.Lens(70)[1:] // the original does not accept fewer than eight elements
			}
			for _, m := range sizes {
				for k := 0; k < 6; k++ {
					n := 8*m + (k+m)%8 // the last n%8 elements are ignored
					x, dst := golden.Place[byte](k, portSpan(n, off)), golden.Place[byte](k/2, m)
					golden.Fill(rng, x)
					if k >= 4 { // upper bits that must not leak into the result
						for i := range x {
							x[i] = x[i]&1 | byte(k-5)&^1
						}
					}
					want := make([]byte, m)
					refGather(want, x, off)
					src := portArray(x, n, off)
					c := rec.Case(im.Name, fmt.Sprint("off", off), x, n, off)
					im.Fn(dst, src)
					if d := golden.Diff(dst, want); d != "" {
						t.Fatalf("%s off=%d m=%d k=%d: %s", im.Name, off, m, k, d)
					}
					c.Out(dst)
				}
			}
		}
	})
}

// goGather is the plain Go version.
func goGather(dst []byte, src Uint8Array) {
	p, off := src.ptr, src.off
	at := func(p unsafe.Pointer) byte { return *(*byte)(p) & 1 }
	for i := range dst[:src.len/8] {
		q := unsafe.Add(p, 4*off)
		dst[i] = at(p) | at(unsafe.Add(p, off))<<1 | at(unsafe.Add(p, 2*off))<<2 | at(unsafe.Add(p, 3*off))<<3 |
			at(q)<<4 | at(unsafe.Add(q, off))<<5 | at(unsafe.Add(q, 2*off))<<6 | at(unsafe.Add(q, 3*off))<<7
		p = unsafe.Add(p, 8*off)
	}
}

func BenchmarkPort(b *testing.B) {
	for _, off := range []int{1, 8, 24} {
		for _, n := range []int{8, 64, 1000, 16384} {
			dst, x := make([]byte, n/8), make([]byte, portSpan(n, off))
			golden.Fill(golden.NewRand(1), x)
			src := portArray(x, n, off)
			label := fmt.Sprintf("off=%d/n=%d", off, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					fn(dst, src)
				}
			})
			golden.Ref(b, "go", label, n, func(N int) {
				for i := 0; i < N; i++ {
					goGather(dst, src)
				}
			})
		}
	}
}
