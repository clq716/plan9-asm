package parquet

// combinedBoundsInt32 returns the smallest and largest value of data, or two
// zeros for an empty slice. Every length is valid. It needs a CPU with SVE.
//
//go:noescape
func combinedBoundsInt32(data []int32) (min, max int32)
