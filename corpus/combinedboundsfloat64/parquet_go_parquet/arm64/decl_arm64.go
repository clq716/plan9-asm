package parquet

// combinedBoundsFloat64 returns the smallest and largest value of data, or two
// zeros for an empty slice. A NaN in data gives an unspecified result, as on
// amd64, and so does the sign of a zero result. It needs a CPU with SVE.
//
//go:noescape
func combinedBoundsFloat64(data []float64) (min, max float64)
