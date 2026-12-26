package qsort

// distributeBackward64 partitions data[lo+1..hi] around pivot = data[0], going
// down: items >= pivot move up over the gaps, the others are stored from
// scratch[0] upwards. It stops after lo+1 or when scratch is full and returns
// the index before the last item kept in data, hi for an empty range.
//
// It needs 0 <= lo <= hi < len(data) and 1 <= limit <= len(scratch).
// scratch may be a part of data outside the scanned range.
//
//go:noescape
func distributeBackward64(data []uint64, scratch []uint64, limit int, lo int, hi int) int
