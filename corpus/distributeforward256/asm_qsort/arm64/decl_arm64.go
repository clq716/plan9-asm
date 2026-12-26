package qsort

// distributeForward256 partitions data[lo..hi] around pivot = data[0], going up:
// items < pivot move down over the gaps, the others are stored from
// scratch[limit-1] downwards. It stops after hi or when scratch is full and
// returns the index of the last item kept in data.
//
// It needs 1 <= lo <= hi < len(data) and 1 <= limit <= len(scratch).
// Items compare as unsigned numbers with the first field most significant.
// scratch may be a part of data outside the scanned range.
//
//go:noescape
func distributeForward256(data []struct {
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
