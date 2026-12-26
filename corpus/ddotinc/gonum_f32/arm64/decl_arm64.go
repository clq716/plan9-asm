package f32

// DdotInc returns the sum of x[ix+k*incX]*y[iy+k*incY] over k < n, computed
// in float64.
// Strides are in elements and may be negative (two's complement); the slice
// lengths are not checked. A count that is <= 0 as an int gives 0. The grouping
// of the sum is that of the amd64 original, so the results are equal bit for
// bit; only the payload of a NaN may differ.
//
//go:noescape
func DdotInc(x, y []float32, n, incX, incY, ix, iy uintptr) (sum float64)
