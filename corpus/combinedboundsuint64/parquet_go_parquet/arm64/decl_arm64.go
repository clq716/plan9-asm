package parquet

// combinedBoundsUint64 returns the smallest and largest value of data, or two
// zeros for an empty slice. Every length is valid. It needs a CPU with SVE.
//
//go:noescape
func combinedBoundsUint64(data []uint64) (min, max uint64)
