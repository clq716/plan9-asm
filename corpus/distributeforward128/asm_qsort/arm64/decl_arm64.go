package qsort

// distributeForward128 partitions data[lo..hi] around pivot = data[0], going up:
// items < pivot move down over the gaps, the others are stored from
// scratch[limit-1] downwards. It stops after hi or when scratch is full and
// returns the index of the last item kept in data.
//
// It needs 1 <= lo <= hi < len(data) and 1 <= limit <= len(scratch).
// Items compare as unsigned numbers with the first field most significant.
// scratch may be a part of data outside the scanned range.
//
//go:noescape
func distributeForward128(data []struct {
	hi uint64
	lo uint64
}, scratch []struct {
	hi uint64
	lo uint64
}, limit int, lo int, hi int) int
