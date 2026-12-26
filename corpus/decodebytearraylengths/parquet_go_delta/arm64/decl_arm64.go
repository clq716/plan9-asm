package delta

// decodeByteArrayLengths stores offsets[0] = 0 and offsets[i+1] = offsets[i] +
// lengths[i], wrapping around, and returns the last offset. invalidLength is not zero
// if a length is negative: -1 for one among the first len&^3 lengths, or else the last
// negative one of the remaining up to 3, which takes precedence. large reports whether
// any offset reached 2^31. The caller guarantees len(offsets) > len(lengths). offsets
// may overlap lengths if it starts at least one item before it. Any other overlap may
// give wrong results.
func decodeByteArrayLengths(offsets []uint32, lengths []int32) (lastOffset uint32, invalidLength int32, large bool) {
	packed, over := decodeLengthsNEON(offsets, lengths)
	return uint32(packed), int32(packed >> 32), over != 0
}

// decodeLengthsNEON returns invalidLength<<32 | lastOffset and large.
//
//go:noescape
func decodeLengthsNEON(offsets []uint32, lengths []int32) (packed, large uint64)
