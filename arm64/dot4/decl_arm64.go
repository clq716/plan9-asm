package guard

// dot4NEON sets out[j] to the sum of a[i]*b[j*k+i] for i < k as a wrapping
// int32: one row a against the four rows of b, which follow each other without
// a gap. k must be a multiple of 16 and may be 0, but not negative; a remainder is
// ignored, where the amd64 originals read past the rows. out must not
// overlap a or b. The CPU must have the dot product instructions
// (FEAT_DotProd).
//
//go:noescape
func dot4NEON(a, b *int8, k int, out *[4]int32)
