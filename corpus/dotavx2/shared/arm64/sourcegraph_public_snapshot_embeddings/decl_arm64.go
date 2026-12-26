package embeddings

// dotNEON returns the sum of a[i]*b[i] over signed bytes as a wrapping int32.
// The last len(a) mod 16 elements are ignored, as on amd64; the caller adds
// them itself. b must be at least as long as a. The CPU must have the dot
// product instructions (FEAT_DotProd).
//
//go:noescape
func dotNEON(a, b []int8) int32
