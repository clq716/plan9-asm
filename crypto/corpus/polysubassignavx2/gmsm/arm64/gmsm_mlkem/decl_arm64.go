package mlkem

const n = 256 // coefficients per polynomial

type fieldElement uint16

type ringElement [n]fieldElement

// polySubAssignNEON sets dst[i] = (dst[i] - src[i]) mod 3329 for all 256
// coefficients. The coefficients of both operands must be in [0, 3329); so are
// the results. dst and src may be the same polynomial, but must not overlap
// partially. Other coefficients are not detected; their results can differ from amd64.
//
//go:noescape
func polySubAssignNEON(dst, src *ringElement)
