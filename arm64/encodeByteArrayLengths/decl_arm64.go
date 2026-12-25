package delta

// encodeByteArrayLengths stores lengths[i] = offsets[i+1] - offsets[i], wrapping
// around, for all i. The caller guarantees len(offsets) > len(lengths). lengths may
// overlap offsets if it starts at or before it. Any other overlap may give wrong
// results. Any length including 0 is valid. It needs a CPU with SVE.
//
//go:noescape
func encodeByteArrayLengths(lengths []int32, offsets []uint32)
