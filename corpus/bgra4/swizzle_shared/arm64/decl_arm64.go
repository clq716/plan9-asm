package swizzle

// bgra4 exchanges bytes 0 and 2 of every 4-byte pixel of p. It does nothing if len(p) is
// not a multiple of 4.
//
//go:noescape
func bgra4(p []byte)
