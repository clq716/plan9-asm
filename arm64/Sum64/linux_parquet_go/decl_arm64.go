package xxhash

// Sum64 returns the 64-bit XXH64 digest of b with seed 0.
//
// Every length is valid, including 0, and no alignment is required. Nothing
// outside b is read.
//
//go:noescape
func Sum64(b []byte) uint64
