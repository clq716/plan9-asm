package parquet

// minUint64 returns the smallest element of data, or 0 for an empty slice.
// It needs a CPU with SVE.
//
//go:noescape
func minUint64(data []uint64) uint64
