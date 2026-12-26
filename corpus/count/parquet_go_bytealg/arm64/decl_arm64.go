package bytealg

// Count returns the number of bytes in data equal to value. It needs a CPU
// with SVE.
//
//go:noescape
func Count(data []byte, value byte) int
