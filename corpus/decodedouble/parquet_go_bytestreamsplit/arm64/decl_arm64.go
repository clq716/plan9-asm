package bytestreamsplit

// decodeDouble rebuilds little-endian 64-bit values from their byte planes:
// with n = len(dst)/8 it sets dst[8*i+k] = src[k*n+i] for k < 8 and i < n.
// len(dst) must be a multiple of 8 (0 is allowed) and src at least as long; neither
// is checked. The slices must not overlap. No alignment is needed. It needs
// a CPU with SVE.
//
//go:noescape
func decodeDouble(dst, src []byte)
