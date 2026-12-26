package parquet

// combinedBoundsUint32 returns the smallest and largest value of data, or two
// zeros for an empty slice. Every length is valid. It needs a CPU with SVE.
//
//go:noescape
func combinedBoundsUint32(data []uint32) (min, max uint32)
