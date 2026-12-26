package mldsa

// polyInfinityNormSignedNEON returns the maximum absolute value of 256 integers.
// Like the AVX2 version it ignores math.MinInt32.
//
//go:noescape
func polyInfinityNormSignedNEON(a *int32) uint32
