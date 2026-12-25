package f64

// L1NormInc returns the sum of the magnitudes of the n elements x[0], x[incX], ...
// and 0 for n <= 0. len(x) is not checked; a negative stride walks backwards from
// x[0]. Finite results are bit-identical to amd64. The result is +Inf if there are
// infinities and no NaN; the amd64 version may return NaN then.
//
//go:noescape
func L1NormInc(x []float64, n, incX int) (sum float64)
