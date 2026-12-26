package f64

// L2NormInc returns the Euclidean norm of the n elements x[0], x[incX], ...
// without overflow or underflow of intermediate values: NaN if an element is NaN,
// otherwise +Inf if one is infinite, 0 for no elements. The rounding differs from
// amd64 in the last bits. A norm that is below the largest float64 by no more than the
// rounding error may become +Inf here and not on amd64, or the other way round.
// len(x) is not checked; a negative stride, passed modulo 2^64, walks backwards
// from x[0].
//
//go:noescape
func L2NormInc(x []float64, n, incX uintptr) (norm float64)
