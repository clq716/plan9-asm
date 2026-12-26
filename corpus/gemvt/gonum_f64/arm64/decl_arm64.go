package f64

// GemvT computes y = alpha*A'*x + beta*y for the m×n matrix A with rows of lda
// elements; x has m and y has n elements. The strides incX and incY may be
// negative, but not zero; element 0 of the vector is then the last one in memory.
// No element of y may be one of a or x, but they may be a row and a column beside a in
// one matrix. If beta is 0, the old values of y have no influence,
// not even NaN. If m or n is 0, y is not touched. The rows are added in their
// order without fused operations, so all results have the bits of the amd64
// version. Only a NaN beta differs: here y becomes NaN, amd64 treats it like
// 1. It needs a CPU with SVE.
//
//go:noescape
func GemvT(m, n uintptr, alpha float64, a []float64, lda uintptr, x []float64, incX uintptr, beta float64, y []float64, incY uintptr)
