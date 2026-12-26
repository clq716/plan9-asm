package f64

// AxpyInc sets y[iy+k*incY] += alpha*x[ix+k*incX] for k < n. Strides are in elements
// and may be negative (two's complement); the slice lengths are not checked. A count
// that is <= 0 as an int does nothing. The product and the sum are rounded separately,
// so the results equal the amd64 original bit for bit; only the payload of a NaN may
// differ. Elements of x and y must be different ones, for example two columns of a
// matrix, or start and stride must be the same, or both strides positive, with y
// starting at or before x and its stride not larger; blocks of four are loaded before
// they are stored, also with a stride of zero.
//
//go:noescape
func AxpyInc(alpha float64, x, y []float64, n, incX, incY, ix, iy uintptr)
