package f64

// ScalInc sets x[k*incX] *= alpha for k < n. The stride is in elements and may
// be negative (two's complement): then the walk goes down from &x[0]. The
// length of x is not checked. A count that is <= 0 as an int does nothing. The
// results equal the amd64 original bit for bit; only the payload of a NaN may
// differ.
//
//go:noescape
func ScalInc(alpha float64, x []float64, n, incX uintptr)
