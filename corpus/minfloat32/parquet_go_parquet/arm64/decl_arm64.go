package parquet

// minFloat32 returns the smallest element of data, or 0 for an empty slice. If any element
// is a NaN the result is a NaN, and -0 is less than +0, as in slices.Min; the
// amd64 result is unspecified in both cases. It needs a CPU with SVE.
//
//go:noescape
func minFloat32(data []float32) float32
