package f64

// ScalIncTo sets dst[k*incDst] = alpha*x[k*incX] for k < n. Strides are in elements and
// may be negative (two's complement): then the walk goes down from element 0. The slice
// lengths are not checked. A count that is <= 0 as an int does nothing. The results
// equal the amd64 original bit for bit; only the payload of a NaN may differ. An
// element of dst may be one of x only if start and stride are the same, or if both
// strides are positive, dst starts at or before x and its stride is not larger; both
// may be columns of one matrix; blocks of four are loaded before they are stored.
//
//go:noescape
func ScalIncTo(dst []float64, incDst uintptr, alpha float64, x []float64, n, incX uintptr)
