package parquet

// minInt32 returns the smallest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func minInt32(data []int32) int32
