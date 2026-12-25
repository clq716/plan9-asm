package f64

import "unsafe"

// CumProd stores the running product of s in dst and returns dst[:n] with
// n = min(len(dst), len(s)); elements of dst beyond n are not touched. Within
// blocks of four the operations are grouped as in the amd64 original, so the
// results equal it bit for bit (only the payload of a NaN may differ), but not
// always those of the one-by-one loop.
// dst may overlap s if it starts at or before it. Any other overlap may give wrong
// results.
func CumProd(dst, s []float64) []float64 {
	n := min(len(dst), len(s))
	if n > 0 {
		cumProd(unsafe.SliceData(dst), unsafe.SliceData(s), n)
	}
	return dst[:n]
}

// cumProd requires n > 0.
//
//go:noescape
func cumProd(dst, s *float64, n int)
