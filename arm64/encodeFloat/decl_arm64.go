package bytestreamsplit

// encodeFloat splits little-endian 32-bit values into byte planes:
// with n = len(src)/4 it sets dst[k*n+i] = src[4*i+k] for k < 4 and i < n.
// len(src) must be a multiple of 4 (0 is allowed) and dst at least as long; neither
// is checked. The slices must not overlap. No alignment is needed. It needs
// a CPU with SVE.
//
//go:noescape
func encodeFloat(dst, src []byte)
