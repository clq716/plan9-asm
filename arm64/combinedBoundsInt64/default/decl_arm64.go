package parquet

// combinedBoundsInt64 returns the smallest and largest value of data, or two
// zeros for an empty slice. Every length is valid. It needs a CPU with SVE.
//
//go:noescape
func combinedBoundsInt64(data []int64) (min, max int64)
