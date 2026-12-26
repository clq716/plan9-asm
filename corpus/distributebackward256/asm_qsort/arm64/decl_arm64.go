package qsort

// distributeBackward256 partitions data[lo+1..hi] around pivot = data[0], going
// down: items >= pivot move up over the gaps, the others are stored from
// scratch[0] upwards. It stops after lo+1 or when scratch is full and returns
// the index before the last item kept in data, hi for an empty range.
//
// It needs 0 <= lo <= hi < len(data) and 1 <= limit <= len(scratch).
// Items compare as unsigned numbers with the first field most significant.
// scratch may be a part of data outside the scanned range.
//
//go:noescape
func distributeBackward256(data []struct {
	a uint64
	b uint64
	c uint64
	d uint64
}, scratch []struct {
	a uint64
	b uint64
	c uint64
	d uint64
}, limit int, lo int, hi int) int
