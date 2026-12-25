package decoder

import "unsafe"

// indexStringSpecialSVE returns the offset of the first of the n bytes at p that
// is a quote, a backslash or a control character (0x1f or less), or n if there is
// none. high is not zero if a byte before index is 0x80 or more; only this is
// guaranteed, its value (0 or 1 here) differs from the amd64 original. It reads
// only the n bytes and accepts every n >= 0; the original needs n >= 32. It
// needs a CPU with SVE.
//
//go:noescape
func indexStringSpecialSVE(p unsafe.Pointer, n int) (index int, high uint64)
