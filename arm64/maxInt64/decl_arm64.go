package parquet

// maxInt64 returns the largest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func maxInt64(data []int64) int64
