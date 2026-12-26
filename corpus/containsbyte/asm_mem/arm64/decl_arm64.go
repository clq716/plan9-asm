package mem

// ContainsByte reports whether needle occurs in haystack. Any length is valid, an
// empty haystack gives false. Nothing outside haystack is read. Needs SVE.
//
//go:noescape
func ContainsByte(haystack []byte, needle byte) bool
