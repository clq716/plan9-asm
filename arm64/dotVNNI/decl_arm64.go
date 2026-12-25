package embeddings

// dotNEON64 returns the sum of a[i]*b[i] over signed bytes as a wrapping int32.
// len(a) must be a multiple of 64 and may be 0; a remainder is ignored, where
// the amd64 original runs past the slices. b must be at least as long as a.
// The CPU must have the dot product instructions (FEAT_DotProd).
//
//go:noescape
func dotNEON64(a, b []int8) int32
