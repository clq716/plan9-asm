package parquet

// maxUint64 returns the largest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func maxUint64(data []uint64) uint64
