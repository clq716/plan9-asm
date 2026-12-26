package f64

// DivTo sets dst[i] = x[i] / y[i] for i < n, n = min(len(dst), len(x), len(y)),
// and returns dst[:n] with the capacity of dst.
// Elements of dst beyond n are not touched.
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// dst may overlap x and y if it starts at or before them or at least 8 elements
// behind them. Any other overlap may give wrong results.
// It has no go:noescape, because the result points into dst.
func DivTo(dst, x, y []float64) []float64

// divTo is the kernel behind DivTo, which only adds the slice header of the result.
//
//go:noescape
func divTo(dst, x, y []float64)
