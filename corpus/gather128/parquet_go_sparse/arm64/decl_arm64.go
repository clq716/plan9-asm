package sparse

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}

type Uint128Array struct{ array }

// gather128 copies n = min(len(dst), src.len) elements of 16 bytes from src.ptr +
// i*src.off to dst[i] and returns n. Any stride and any alignment are valid. dst may
// overlap the source if it starts at or before it and the stride is at least 16. Any
// other overlap may give wrong results.
//
//go:noescape
func gather128(dst [][16]byte, src Uint128Array) int
