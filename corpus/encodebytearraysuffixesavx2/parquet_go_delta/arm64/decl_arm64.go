package delta

import "unsafe"

// encodeByteArraySuffixesSVE copies suffixes: for k = 0, 1, ... it skips
// prefix[k] bytes of src and copies the next suffix[k] bytes to dst. It stops
// before the first suffix longer than 128 bytes, when fewer than 32 bytes of
// dst are left, or after len(suffix) entries, and does nothing if dst and src
// overlap. It returns the number of src bytes consumed, dst bytes written and
// entries done; the caller finishes the rest.
//
// The caller guarantees len(prefix) >= len(suffix), that the lengths are not
// negative, and that src and dst hold all the bytes. Only dst[:j] is written
// and src is not read beyond the last copied suffix. It needs a CPU with
// SVE.
func encodeByteArraySuffixesSVE(dst, src []byte, prefix, suffix []int32) (i, j, k int) {
	i, j = copySuffixesSVE(dst, src, unsafe.SliceData(prefix), suffix, &k)
	return i, j, k
}

// copySuffixesSVE does the work and stores the number of entries in *k,
// which it leaves alone when there is nothing to do.
//
//go:noescape
func copySuffixesSVE(dst, src []byte, prefix *int32, suffix []int32, k *int) (i, j int)
