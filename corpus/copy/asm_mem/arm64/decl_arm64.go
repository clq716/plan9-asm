package mem

// Copy copies src to dst for the first min(len(dst), len(src)) bytes and returns that
// number. Any length is valid, nothing outside the slices is accessed. dst may overlap
// src if it starts at or before it, on amd64 only at the same place or at least 63
// bytes before. Any other overlap may give wrong results. Uses NEON.
//
//go:noescape
func Copy(dst []byte, src []byte) int
