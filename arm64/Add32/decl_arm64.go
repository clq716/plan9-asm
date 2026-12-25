package matfuncs

// AddSVE32 sets y[i] = x1[i] + x2[i] for i < len(x1).
// x2 and y must have at least len(x1) elements, which is not checked; elements
// of y beyond that are not touched.
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// y may overlap x1 and x2 if it starts at or before them. Any other overlap may give
// wrong results. It needs a CPU with SVE.
//
//go:noescape
func AddSVE32(x1 []float32, x2 []float32, y []float32)
