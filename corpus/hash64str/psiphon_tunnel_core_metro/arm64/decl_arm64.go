package metro

// Hash64Str returns the 64-bit MetroHash (version 1 with 32-bit multipliers) of
// buffer under seed. Every length is valid; nothing outside buffer is read.
//
//go:noescape
func Hash64Str(buffer string, seed uint64) uint64
