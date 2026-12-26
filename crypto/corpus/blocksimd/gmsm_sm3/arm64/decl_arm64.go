package sm3

type digest struct {
	h   [8]uint32
	x   [64]byte
	nx  int
	len uint64
}

// block runs the SM3 compression function over the whole 64-byte blocks of p
// and updates dig.h; nothing else in dig is read or written. A partial block at
// the end of p is ignored, and without a whole block nothing is written. The
// CPU must have the SM3 instructions; the function does not check this. p and
// dig need no particular alignment beyond that of their types.
//
//go:noescape
func block(dig *digest, p []byte)
