package parquet

// orderOfUint64 returns 1 if data is in ascending order, otherwise -1 if it is in
// descending order, otherwise 0. Equal neighbours fit both orders. The result is
// 0 for fewer than two elements. It needs a CPU with SVE.
//
//go:noescape
func orderOfUint64(data []uint64) int
