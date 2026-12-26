package f64

import "unsafe"

// Div sets dst[i] /= s[i] for i < min(len(dst), len(s)).
// The rest of the longer slice is ignored.
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// dst may overlap s if it starts at or before it or at least 8 elements behind it.
// Any other overlap may give wrong results.
//
// Fewer than 8 elements are divided in Go, which takes less time than the call
// of an assembly function.
func Div(dst, s []float64) {
	n := min(len(dst), len(s))
	if n < 8 {
		dst, s = dst[:n], s[:n]
		for i, v := range s {
			dst[i] /= v
		}
		return
	}
	d := unsafe.SliceData(dst)
	divPtr(d, d, unsafe.SliceData(s), n)
}

// divPtr sets dst[i] = x[i] / y[i] for i < n. Every n is valid; the rule for
// overlap is that of Div.
//
//go:noescape
func divPtr(dst, x, y *float64, n int)
