package xxhash

// MultiSum64Uint16 stores in h[i] the XXH64 digest with seed 0 of the 2 little-endian
// bytes of v[i], for i < n = min(len(h), len(v)), and returns n. The rest of h is not
// touched. Any lengths are valid. h may overlap v if h[:n] ends at or before the end of
// v[:n]. Any other overlap may give wrong results. Needs SVE.
//
//go:noescape
func MultiSum64Uint16(h []uint64, v []uint16) int
