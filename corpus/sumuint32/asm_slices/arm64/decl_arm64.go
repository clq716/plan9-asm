package slices

// sumUint32 adds y to x element by element, modulo 2^32: x[i] += y[i] for i <
// min(len(x), len(y)). It is not a reduction. Any lengths are valid. x may overlap y if
// it starts at or before it. Any other overlap may give wrong results. The main loop is
// NEON, the tail needs SVE.
//
//go:noescape
func sumUint32(x []uint32, y []uint32)
