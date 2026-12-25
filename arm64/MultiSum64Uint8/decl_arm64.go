package xxhash

// MultiSum64Uint8 stores in h[i] the XXH64 digest with seed 0 of the byte v[i], for i <
// n = min(len(h), len(v)), and returns n. The rest of h is not touched. Any lengths are
// valid. h may overlap v if h[:n] ends at or before the end of v[:n]. Any other overlap
// may give wrong results. The digests come from a table of 256 entries.
//
//go:noescape
func MultiSum64Uint8(h []uint64, v []uint8) int
