package xxhash

// MultiSum64Uint128 stores in h[i] the XXH64 digest with seed 0 of the 16 bytes of
// v[i], for i < n = min(len(h), len(v)), and returns n. The rest of h is not touched.
// Any lengths are valid. h may overlap v if it starts at or before it. Any other
// overlap may give wrong results. Needs SVE.
//
//go:noescape
func MultiSum64Uint128(h []uint64, v [][16]byte) int
