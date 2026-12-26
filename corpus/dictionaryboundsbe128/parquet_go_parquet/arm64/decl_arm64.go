package parquet

type errno int

const portIndexOutOfBounds errno = 1

// dictionaryBoundsBE128 returns pointers to the smallest and largest value, in
// big-endian (bytewise) order, among the entries of dict selected by indexes.
// The first of several equal values is returned. It stops with err = 1 at the
// first index outside dict and returns the bounds found before it, nil if there
// are none. For an empty index slice the result is nil, nil, 0. dict must not have
// more than 1<<31 entries, as many as an index can name: indexes are compared as
// uint32, and a negative one would be inside a longer dict.
func dictionaryBoundsBE128(dict [][16]byte, indexes []int32) (min, max *[16]byte, err errno) {
	if len(indexes) == 0 {
		return nil, nil, 0
	}
	if uint64(uint32(indexes[0])) >= uint64(len(dict)) {
		return nil, nil, portIndexOutOfBounds
	}
	positions, state := dictionaryBoundsIndexesBE128(dict, indexes)
	return &dict[uint32(positions)], &dict[positions>>32], errno(state)
}

// dictionaryBoundsIndexesBE128 returns the dictionary positions of the smallest
// value (low half) and the largest one (high half). state is 1 if an index was
// out of range. indexes must not be empty and its first entry must be valid.
//
//go:noescape
func dictionaryBoundsIndexesBE128(dict [][16]byte, indexes []int32) (positions, state uint64)
