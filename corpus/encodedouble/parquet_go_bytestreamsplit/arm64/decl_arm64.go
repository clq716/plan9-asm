package bytestreamsplit

// encodeDouble splits little-endian 64-bit values into byte planes:
// with n = len(src)/8 it sets dst[k*n+i] = src[8*i+k] for k < 8 and i < n.
// len(src) must be a multiple of 8 (0 is allowed) and dst at least as long; neither
// is checked. The slices must not overlap. No alignment is needed. It needs
// a CPU with SVE.
//
//go:noescape
func encodeDouble(dst, src []byte)
