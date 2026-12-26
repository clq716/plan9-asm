package matfuncs

// MulConstSVE64 sets y[i] = x[i] * c for i < len(x).
// y must have at least len(x) elements, which is not checked; elements beyond
// that are not touched.
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// y may overlap x if it starts at or before it. Any other overlap may give wrong
// results. It needs a CPU with SVE.
//
//go:noescape
func MulConstSVE64(c float64, x []float64, y []float64)
