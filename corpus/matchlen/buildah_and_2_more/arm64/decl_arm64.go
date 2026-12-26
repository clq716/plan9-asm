package zstd

import (
	"math/bits"
	"unsafe"
)

// matchLen returns how many leading bytes of a and b are equal, at most len(a).
// len(b) must be at least len(a), it is not checked; a may be empty. Nothing
// outside a[:len(a)] and b[:len(a)] is read.
//
// Most matches of a compressor are a few bytes long and end where the branch
// predictor expects it, so the first 64 bytes are compared word by word in Go,
// without an assembly call. matchLenSVE does the rest.
func matchLen(a, b []byte) int {
	pa, pb := unsafe.Pointer(unsafe.SliceData(a)), unsafe.Pointer(unsafe.SliceData(b))
	n := 0
	for n+8 <= len(a) {
		if d := *(*uint64)(unsafe.Add(pa, n)) ^ *(*uint64)(unsafe.Add(pb, n)); d != 0 {
			return n + bits.TrailingZeros64(d)>>3
		}
		n += 8
		if n == 64 && len(a) > 64 {
			return n + matchLenSVE(a[n:], unsafe.Slice((*byte)(unsafe.Add(pb, n)), len(a)-n))
		}
	}
	for ; n < len(a); n++ {
		if *(*byte)(unsafe.Add(pa, n)) != *(*byte)(unsafe.Add(pb, n)) {
			break
		}
	}
	return n
}

// matchLenSVE has the contract of matchLen and works with every SVE vector
// length. Called directly it is faster than matchLen if match lengths are
// unpredictable and mostly between 16 and 64 bytes.
//
//go:noescape
func matchLenSVE(a, b []byte) int
