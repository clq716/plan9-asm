package mem

// Mask clears the bits of dst that are zero in src (dst[i] &= src[i]) for the first
// min(len(dst), len(src)) bytes and returns that number. Any length is valid, nothing
// outside the slices is accessed.
// dst may overlap src if it starts at or before it, on amd64 only at the same place
// or at least 62 bytes before. Any other overlap may give wrong results. Uses NEON.
//
//go:noescape
func Mask(dst []byte, src []byte) int
