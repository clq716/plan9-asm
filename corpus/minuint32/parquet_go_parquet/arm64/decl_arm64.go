package parquet

// minUint32 returns the smallest element of data, or 0 for an empty slice.
// It needs a CPU with SVE.
//
//go:noescape
func minUint32(data []uint32) uint32
