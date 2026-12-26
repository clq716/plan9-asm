package sparse

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}

type Uint64Array struct{ array }

// gather64 sets dst[i] to the 64-bit word at src.ptr + i*src.off for i < len(dst). Any
// length (0 included), any stride and any alignment are valid. src.len is not read: the
// caller guarantees len(dst) elements. dst may overlap the source if it starts at or
// before it and the stride is at least 8. Any other overlap may give wrong results. It
// needs a CPU with SVE.
//
//go:noescape
func gather64(dst []uint64, src Uint64Array)
