package bytestreamsplit

// decodeFloat rebuilds little-endian 32-bit values from their byte planes:
// with n = len(dst)/4 it sets dst[4*i+k] = src[k*n+i] for k < 4 and i < n.
// len(dst) must be a multiple of 4 (0 is allowed) and src at least as long; neither
// is checked. The slices must not overlap. No alignment is needed. It needs
// a CPU with SVE.
//
//go:noescape
func decodeFloat(dst, src []byte)
