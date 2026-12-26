package f64

// GemvN computes y = alpha*A*x + beta*y for the m×n matrix A with rows of lda
// elements. The strides incX and incY may be negative, but not zero; element 0 of
// the vector is then the last one in memory. No element of y may be one of a
// or x, but they may be a row and a column beside a in one matrix. If beta
// is 0, the old values of y have no influence, not even NaN. If m or n is 0, y is
// not touched. The grouping of the sums differs from amd64 and products are
// fused: the difference to amd64 is small compared with the sum of the magnitudes
// of the terms, but not always with the result. A product that overflows alone may
// give a finite sum where amd64 returns an infinity; a partial sum may overflow here
// and not on amd64, or the other way round.
//
//go:noescape
func GemvN(m, n uintptr, alpha float64, a []float64, lda uintptr, x []float64, incX uintptr, beta float64, y []float64, incY uintptr)
