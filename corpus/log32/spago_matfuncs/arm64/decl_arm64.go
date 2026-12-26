package matfuncs

// LogNEON32 stores the natural logarithm of x[0:8] in y[0:8], with the polynomial and
// the rounding of the amd64 original. It always reads and writes eight floats whatever
// the lengths of the slices are, so both must hold at least eight; y may overlap x in
// any way.
//
// As in the original, all x <= 0 including zeros give the NaN 0xffffffff, not
// -Inf; positive subnormals and NaN count as 2^-126 and give -87.33655; +Inf
// gives 88.72284.
//
//go:noescape
func LogNEON32(x []float32, y []float32)
