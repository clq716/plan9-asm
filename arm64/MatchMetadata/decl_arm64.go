package simd

// MatchMetadata returns a mask whose bit i is set when metadata[i] == hash. It
// reads exactly 16 bytes; metadata needs no alignment.
//
//go:noescape
func MatchMetadata(metadata *[16]int8, hash int8) uint16
