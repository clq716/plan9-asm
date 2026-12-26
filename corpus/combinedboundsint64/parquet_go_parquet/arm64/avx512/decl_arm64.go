package parquet

// combinedBoundsInt64SVE returns the smallest and largest value of data, or two
// zeros for an empty slice. Every length is valid. The amd64 original
// combinedBoundsInt64AVX512 needs at least 32 elements. It needs a CPU with
// SVE.
//
//go:noescape
func combinedBoundsInt64SVE(data []int64) (min, max int64)
