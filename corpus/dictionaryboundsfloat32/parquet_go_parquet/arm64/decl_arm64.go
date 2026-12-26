package parquet

type errno int

const portIndexOutOfBounds errno = 1

// dictionaryBoundsFloat32 returns the smallest and the largest value among the
// entries of dict selected by indexes, two zeros if there are no indexes. If any
// index is negative or not less than len(dict), the result is 0, 0, 1. dict must
// not have more than 1<<31 entries, as many as an index can name: indexes are
// compared as uint32, and a negative one would be inside a longer dict.
// NaN values are skipped; if all selected values are NaN, both bounds are the
// first of them. The sign of a zero result is unspecified.
func dictionaryBoundsFloat32(dict []float32, indexes []int32) (min, max float32, err errno) {
	min, max = dictionaryMinMaxFloat32(dict, indexes)
	if min > max {
		return 0, 0, portIndexOutOfBounds
	}
	return min, max, 0
}

// dictionaryMinMaxFloat32 does the work. It reports a bad index with
// min = 1, max = 0; every other result has min <= max or two NaN.
//
//go:noescape
func dictionaryMinMaxFloat32(dict []float32, indexes []int32) (min, max float32)
