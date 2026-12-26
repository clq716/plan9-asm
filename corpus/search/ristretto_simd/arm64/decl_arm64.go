package simd

// Search returns the smallest i with xs[2*i] >= k (unsigned), or len(xs)/2 if there
// is none, truncated to int16. The even words of xs are the keys, the odd ones the
// values. The keys need not be sorted. Any length is valid; the amd64 version
// needs a positive multiple of 8. It needs a CPU with SVE.
//
//go:noescape
func Search(xs []uint64, k uint64) int16
