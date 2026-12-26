package parquet

// maxUint32 returns the largest element of data, or 0 for an empty slice. It
// needs a CPU with SVE.
//
//go:noescape
func maxUint32(data []uint32) uint32
