package siphash

// Hash128 returns the 128-bit SipHash-2-4 of b under the key (k0, k1), the low word first.
//
// Every length is valid, including 0, and no alignment is required. Nothing
// outside b is read.
//
//go:noescape
func Hash128(k0, k1 uint64, b []byte) (uint64, uint64)
