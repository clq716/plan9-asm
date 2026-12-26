package parquet

// minInt64 returns the smallest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func minInt64(data []int64) int64
