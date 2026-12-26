package swizzle

// bgra16 exchanges bytes 0 and 2 of every 4-byte pixel of p. It does nothing if len(p) is
// not a multiple of 16.
//
//go:noescape
func bgra16(p []byte)
