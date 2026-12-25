package f64

// Add sets dst[i] += s[i] for i < min(len(dst), len(s)).
// The rest of the longer slice is ignored.
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// dst may overlap s if it starts at or before it or at least 8 elements behind it.
// Any other overlap may give wrong results. It needs a CPU with SVE.
//
//go:noescape
func Add(dst, s []float64)
