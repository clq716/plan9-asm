package siphash

// Hash returns the 64-bit SipHash-2-4 of b under the key (k0, k1).
//
// Every length is valid, including 0, and no alignment is required. Nothing
// outside b is read.
//
//go:noescape
func Hash(k0, k1 uint64, b []byte) uint64
