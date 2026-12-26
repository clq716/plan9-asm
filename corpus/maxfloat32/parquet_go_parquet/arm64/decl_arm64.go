package parquet

// maxFloat32 returns the largest element of data, or 0 for an empty slice. If any element
// is a NaN the result is a NaN, and -0 is less than +0, as in slices.Max; the
// amd64 result is unspecified in both cases. It needs a CPU with SVE.
//
//go:noescape
func maxFloat32(data []float32) float32
