package ws

// cipherBlocksNEON xors key into every little-endian 32-bit word of p.
// len(p) must be a multiple of 16, 0 is allowed. Of other lengths the last
// len(p) % 16 bytes are left as they are, while the amd64 original runs past the
// end of p.
//
//go:noescape
func cipherBlocksNEON(p []byte, key uint32)
