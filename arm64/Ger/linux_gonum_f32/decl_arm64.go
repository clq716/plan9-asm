package f32

// Ger adds alpha*x*y' to the m×n matrix A with rows of lda elements; x has m and y
// has n elements. No element of A may be one of x or y, but they may be a
// row and a column beside A in one matrix. The products and the sum are rounded
// separately, so results have the bits of the amd64 version for positive strides.
// Negative strides follow the BLAS rule (element 0 is the last one in memory),
// whereas the amd64 version reads x and y at the wrong place. A stride of 0 is
// not allowed. If m or n is 0, A is not touched. It needs a CPU with SVE.
//
//go:noescape
func Ger(m, n uintptr, alpha float32, x []float32, incX uintptr, y []float32, incY uintptr, a []float32, lda uintptr)
