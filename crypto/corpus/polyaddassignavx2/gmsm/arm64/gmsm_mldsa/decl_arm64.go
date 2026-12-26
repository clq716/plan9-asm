package mldsa

type fieldElement uint32

// polyAddAssignNEON sets dst[i] = dst[i] + src[i] mod q for 256 coefficients,
// q = 8380417. The inputs must be in [0, q); so are the results. dst may equal src.
// Other coefficients are not detected; their results can differ from amd64.
//
//go:noescape
func polyAddAssignNEON(dst, src *fieldElement)
