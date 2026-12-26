package f64

// L2DistanceUnitary returns the Euclidean norm of x-y over min(len(x), len(y))
// elements without overflow or underflow of intermediate values: NaN if a
// difference is NaN, otherwise +Inf if one is infinite, 0 for no elements. The
// rounding differs from amd64 in the last bits. A norm that is below the largest
// float64 by no more than the rounding error may become +Inf here and not on amd64, or
// the other way round. It needs a CPU with SVE.
//
//go:noescape
func L2DistanceUnitary(x, y []float64) (norm float64)
