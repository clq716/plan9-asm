package highwayhash

// finalizeNEON runs the 4, 6 or 10 final HighwayHash rounds for a digest of
// len(out) = 8, 16 or 32 bytes, stores the advanced state back and writes the
// digest. No other length is allowed: as in the amd64 original it would be
// treated like 32. out must not overlap state.
//
//go:noescape
func finalizeNEON(out []byte, state *[16]uint64)
