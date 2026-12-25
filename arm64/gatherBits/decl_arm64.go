package sparse

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}

type Uint8Array struct{ array }

// gatherBitsSVE sets bit b of dst[j] to bit 0 of the byte at src.ptr + (8*j+b)*src.off
// for j < src.len/8 and b < 8. The last src.len%8 elements are ignored. dst must hold
// src.len/8 bytes, which is not checked. It may overlap the source if it starts at or
// before it and the stride is positive. Any other overlap may give wrong results. Any
// length and any stride are valid; only the addressed bytes are read. It needs a CPU
// with SVE.
//
//go:noescape
func gatherBitsSVE(dst []byte, src Uint8Array)
