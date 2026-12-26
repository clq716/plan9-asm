package parquet

type errno int

const portIndexOutOfBounds errno = 1

// dictionaryBoundsUint32 returns the smallest and the largest value among the
// entries of dict selected by indexes, two zeros if there are no indexes. If any
// index is negative or not less than len(dict), the result is 0, 0, 1. dict must
// not have more than 1<<31 entries, as many as an index can name: indexes are
// compared as uint32, and a negative one would be inside a longer dict.
func dictionaryBoundsUint32(dict []uint32, indexes []int32) (min, max uint32, err errno) {
	min, max = dictionaryMinMaxUint32(dict, indexes)
	if min > max {
		return 0, 0, portIndexOutOfBounds
	}
	return min, max, 0
}

// dictionaryMinMaxUint32 does the work. It reports a bad index with
// min = 1, max = 0; every other result has min <= max.
//
//go:noescape
func dictionaryMinMaxUint32(dict []uint32, indexes []int32) (min, max uint32)
