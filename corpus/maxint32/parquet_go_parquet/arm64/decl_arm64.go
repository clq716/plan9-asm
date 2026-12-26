package parquet

// maxInt32 returns the largest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func maxInt32(data []int32) int32
