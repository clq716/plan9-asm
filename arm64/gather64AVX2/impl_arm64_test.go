package sparse

import (
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon+sve", Need: "sve", Fn: gather64},
}

// TestPortLengths covers what the original does not accept: lengths that are not multiples of its step.
func TestPortLengths(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for _, off := range []int{0, 8, 7, 24} {
		for n := 0; n < 36; n++ {
			for k := 0; k < 4; k++ {
				x := golden.Place[byte](k, portSpan(n, off))
				golden.Fill(rng, x)
				portCheck(t, impls[0], x, k, n, off, impls[0].Fn)
			}
		}
	}
}

// TestPortWideStrides uses strides whose offsets do not fit in 32 bits, and negative
// ones. The original keeps only 32 bits of an offset and reads other addresses for the
// wide and the negative ones.
func TestPortWideStrides(t *testing.T) {
	const n, wide = 12, 1<<29 + 24
	mem, err := syscall.Mmap(-1, 0, n*wide, syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_NORESERVE)
	if err != nil {
		t.Skip(err)
	}
	defer syscall.Munmap(mem)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, off := range []int{wide, -wide, 24, -24, -8, -7} {
			first := 0
			if off < 0 {
				first = -(n - 1) * off
			}
			for i := range n {
				*(*uint64)(unsafe.Pointer(&mem[first+i*off])) = uint64(i + 1)
			}
			dst := golden.Buf[uint64](n)
			im.Fn(dst, Uint64Array{array{unsafe.Pointer(&mem[first]), n, uintptr(off)}})
			for i, v := range dst {
				if want := *(*uint64)(unsafe.Pointer(&mem[first+i*off])); v != want {
					t.Fatalf("%s off=%d: element %d: got %#x want %#x", im.Name, off, i, v, want)
				}
			}
		}
	})
}
