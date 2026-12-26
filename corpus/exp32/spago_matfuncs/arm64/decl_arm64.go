package matfuncs

// ExpNEON32 stores the exponential of x[0:8] in y[0:8], with the polynomial and the
// rounding of the amd64 original (two units in the last place). It always reads and
// writes eight floats whatever the lengths of the slices are, so both must hold at
// least eight; y may overlap x in any way.
//
// x is limited to ±88.376: larger values, +Inf and NaN give 2.406e38, and
// values below about -87.7 give 0.
//
//go:noescape
func ExpNEON32(x []float32, y []float32)
