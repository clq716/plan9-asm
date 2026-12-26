package f64

// AxpyIncTo sets dst[idst+k*incDst] = alpha*x[ix+k*incX] + y[iy+k*incY] for k < n.
// Strides are in elements and may be negative (two's complement); the slice lengths are
// not checked. A count that is <= 0 as an int does nothing. The product and the sum are
// rounded separately, so the results equal the amd64 original bit for bit; only the
// payload of a NaN may differ. An element of dst may be one of x or y only if start and
// stride are the same, or if the strides are positive, dst starts at or before the
// input and its stride is not larger; all may be columns of one matrix; blocks of four
// are loaded before they are stored.
//
//go:noescape
func AxpyIncTo(dst []float64, incDst, idst uintptr, alpha float64, x, y []float64, n, incX, incY, ix, iy uintptr)
