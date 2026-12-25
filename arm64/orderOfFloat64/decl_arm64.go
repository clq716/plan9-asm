package parquet

// orderOfFloat64 returns 1 if data is in ascending order, otherwise -1 if it is in
// descending order, otherwise 0. Equal neighbours fit both orders. The result is
// 0 for fewer than two elements.
//
// A NaN next to any value fits the ascending but not the descending order, as in
// the scalar code for amd64. It needs a CPU with SVE.
//
//go:noescape
func orderOfFloat64(data []float64) int
