package delta

// decodeByteArrayOffsets stores offsets[0] = 0 and offsets[i+1] = offsets[i] +
// prefix[i] + suffix[i], wrapping around, for all i < len(suffix). The caller
// guarantees len(offsets) > len(suffix) and len(prefix) >= len(suffix). offsets may
// overlap prefix and suffix if it starts at least one item before them. With the same
// start the results are wrong, unlike those of the amd64 original. Any other overlap
// may give wrong results.
//
//go:noescape
func decodeByteArrayOffsets(offsets []uint32, prefix, suffix []int32)
